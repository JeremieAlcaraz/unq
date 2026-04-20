package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"unq/internal/catalog"
	"unq/internal/ui"
	"unq/internal/unq"
)

const (
	exitUsage             = 2
	exitPathNotFound      = 3
	exitInvalidTargetPath = 4
	exitOperationFailed   = 5
	exitCanceled          = 6
)

type options struct {
	interactive bool
	dryRun      bool
	verbose     bool
	gum         bool
	noGum       bool
}

func main() {
	code := run(os.Args[1:])
	os.Exit(code)
}

func run(args []string) int {
	opts, rest, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ %v\n", err)
		printUsage()
		return exitUsage
	}

	gum := chooseGum(opts)
	if gum != nil && isInteractiveTerminal() {
		fmt.Println()
		gum.Header()
		fmt.Println()
	}

	var target string
	if len(rest) > 0 {
		target = rest[0]
	}

	if target == "" && !opts.interactive {
		if !isInteractiveTerminal() {
			printUsage()
			return exitUsage
		}
		opts.interactive = true
	}

	if opts.interactive {
		picked, err := pickTarget(opts.verbose, gum)
		if err != nil {
			reportError(gum, err.Error())
			if errors.Is(err, errCanceled) {
				return exitCanceled
			}
			return exitOperationFailed
		}
		target = picked
	}

	if target == "" {
		printUsage()
		return exitUsage
	}

	kind, err := unq.ValidateTargetPath(target)
	if err != nil {
		reportError(gum, err.Error())
		if errors.Is(err, os.ErrNotExist) {
			return exitPathNotFound
		}
		if errors.Is(err, unq.ErrInvalidTargetPath) {
			return exitInvalidTargetPath
		}
		return exitUsage
	}

	if gum != nil && !opts.dryRun {
		gum.InfoBox(
			fmt.Sprintf("  Cible : %s", target),
			fmt.Sprintf("  Type  : %s", kind),
			fmt.Sprintf("  Cmd   : xattr %s -d com.apple.quarantine", recursiveFor(kind)),
		)
		ok, err := gum.Confirm("  Supprimer la quarantaine ?")
		if err != nil {
			reportError(gum, err.Error())
			return exitOperationFailed
		}
		if !ok {
			reportError(gum, "annulé")
			return exitCanceled
		}
	}

	if err := unq.RemoveQuarantine(target, kind, opts.dryRun); err != nil {
		reportError(gum, fmt.Sprintf("impossible de supprimer la quarantaine: %v", err))
		return exitOperationFailed
	}

	if opts.dryRun {
		reportSuccess(gum, fmt.Sprintf("✓ dry-run OK: %s", target))
	} else {
		reportSuccess(gum, fmt.Sprintf("✓ quarantaine supprimée: %s", target))
	}
	return 0
}

func chooseGum(opts options) *ui.Gum {
	if opts.noGum {
		return nil
	}
	if !isInteractiveTerminal() {
		return nil
	}
	g := ui.Detect()
	if opts.gum {
		return g
	}
	return g
}

func parseArgs(args []string) (options, []string, error) {
	fs := flag.NewFlagSet("unq", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var opts options
	fs.BoolVar(&opts.interactive, "interactive", false, "ouvrir le picker")
	fs.BoolVar(&opts.interactive, "i", false, "ouvrir le picker")
	fs.BoolVar(&opts.dryRun, "dry-run", false, "afficher ce qui serait fait")
	fs.BoolVar(&opts.verbose, "verbose", false, "logs détaillés")
	fs.BoolVar(&opts.gum, "gum", false, "forcer l'UI gum si disponible")
	fs.BoolVar(&opts.noGum, "no-gum", false, "désactiver l'UI gum")

	if err := fs.Parse(args); err != nil {
		return options{}, nil, err
	}
	rest := fs.Args()
	if len(rest) > 1 {
		return options{}, nil, fmt.Errorf("trop d'arguments")
	}
	return opts, rest, nil
}

var errCanceled = errors.New("annulé")

func pickTarget(verbose bool, gum *ui.Gum) (string, error) {
	cfg, cfgPath, err := catalog.LoadOrCreateConfig(verbose)
	if err != nil {
		return "", err
	}
	if verbose {
		fmt.Printf("• config: %s\n", cfgPath)
	}

	scanner := catalog.Scanner{Verbose: verbose}
	items, err := scanner.Build(cfg)
	if err != nil {
		return "", err
	}
	if len(items) == 0 {
		return "", fmt.Errorf("aucune app ou binaire trouvé dans les scan_paths")
	}

	if gum != nil {
		gum.Hint("★ = récents    ↑↓ naviguer    tape pour filtrer")
		return pickWithGum(items, gum)
	}

	fmt.Printf("\n🔎 %d éléments trouvés (triés par date d'ajout)\n", len(items))
	picked, err := catalog.Pick(items, cfg.MaxDisplay)
	if err != nil {
		if err.Error() == "annulé" {
			return "", errCanceled
		}
		return "", err
	}
	return picked.Path, nil
}

func pickWithGum(items []catalog.Item, gum *ui.Gum) (string, error) {
	labels := make([]string, 0, len(items))
	lookup := map[string]string{}
	for i, it := range items {
		prefix := "  "
		if i < 5 {
			prefix = "★ "
		}
		label := fmt.Sprintf("%s%-38s (%s) [%s]", prefix, it.Name, catalog.RelativeTime(it.Added), it.Path)
		labels = append(labels, label)
		lookup[label] = it.Path
	}

	selected, err := gum.Filter(labels, fmt.Sprintf("Rechercher parmi %d éléments...", len(items)))
	if err != nil {
		if err.Error() == "annulé" {
			return "", errCanceled
		}
		return "", err
	}
	path, ok := lookup[selected]
	if !ok {
		return "", fmt.Errorf("élément introuvable")
	}
	return path, nil
}

func isInteractiveTerminal() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func recursiveFor(kind unq.TargetKind) string {
	if kind == unq.TargetApp {
		return "-r"
	}
	return ""
}

func reportError(g *ui.Gum, msg string) {
	if g != nil {
		g.Error("  ✗  " + msg)
		return
	}
	fmt.Fprintf(os.Stderr, "✗ %s\n", msg)
}

func reportSuccess(g *ui.Gum, msg string) {
	if g != nil {
		g.Success("  " + msg)
		return
	}
	fmt.Println(msg)
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  unq /path/to/App.app")
	fmt.Fprintln(os.Stderr, "  unq /path/to/binary")
	fmt.Fprintln(os.Stderr, "  unq                 # picker par défaut")
	fmt.Fprintln(os.Stderr, "  unq --interactive   # forcer le picker")
	fmt.Fprintln(os.Stderr, "  unq --no-gum        # UI texte seulement")
}
