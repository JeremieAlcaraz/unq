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
}

var errCanceled = errors.New("annulé")

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	opts, rest, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ %v\n", err)
		printUsage()
		return exitUsage
	}

	interactive := isInteractiveTerminal()
	gum := chooseGum(opts, interactive)

	if interactive {
		if gum != nil {
			gum.Header()
		} else {
			ui.Header()
		}
	}

	var target string
	if len(rest) > 0 {
		target = rest[0]
	}

	if target == "" && !opts.interactive {
		if !interactive {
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

	if interactive && !opts.dryRun {
		cmd := "xattr -d com.apple.quarantine"
		if kind == unq.TargetApp {
			cmd = "xattr -r -d com.apple.quarantine"
		}

		if gum != nil {
			gum.InfoBox(
				"  Cible : "+target,
				"  Type  : "+string(kind),
				"  Cmd   : "+cmd,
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
		} else {
			ui.InfoBox(
				"  Cible : "+target,
				"  Type  : "+string(kind),
				"  Cmd   : "+cmd,
			)
			ok, err := ui.Confirm("  Supprimer la quarantaine ?")
			if err != nil {
				reportError(gum, err.Error())
				return exitOperationFailed
			}
			if !ok {
				reportError(gum, "annulé")
				return exitCanceled
			}
		}
	}

	if err := unq.RemoveQuarantine(target, kind, opts.dryRun); err != nil {
		reportError(gum, fmt.Sprintf("impossible de supprimer la quarantaine: %v", err))
		return exitOperationFailed
	}

	if opts.dryRun {
		reportSuccess(gum, "✓ dry-run OK: "+target)
	} else {
		reportSuccess(gum, "✓ quarantaine supprimée: "+target)
	}
	return 0
}

func chooseGum(opts options, interactive bool) *ui.Gum {
	if !interactive || !opts.gum {
		return nil
	}
	return ui.Detect()
}

func parseArgs(args []string) (options, []string, error) {
	fs := flag.NewFlagSet("unq", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var opts options
	fs.BoolVar(&opts.interactive, "interactive", false, "ouvrir le picker")
	fs.BoolVar(&opts.interactive, "i", false, "ouvrir le picker")
	fs.BoolVar(&opts.dryRun, "dry-run", false, "afficher ce qui serait fait")
	fs.BoolVar(&opts.verbose, "verbose", false, "logs détaillés")
	fs.BoolVar(&opts.gum, "gum", false, "utiliser gum (optionnel)")

	if err := fs.Parse(args); err != nil {
		return options{}, nil, err
	}
	rest := fs.Args()
	if len(rest) > 1 {
		return options{}, nil, fmt.Errorf("trop d'arguments")
	}
	return opts, rest, nil
}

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
		gum.Hint("★ = récentes    ↑↓ naviguer    tape pour filtrer")
		return pickWithGum(items, gum)
	}

	picked, err := ui.PickItem(items, cfg.MaxDisplay)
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
		label := fmt.Sprintf("%s%-38s (%s)", prefix, it.Name, catalog.RelativeTime(it.Added))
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

func reportError(g *ui.Gum, msg string) {
	if g != nil {
		g.Error("  ✗  " + msg)
		return
	}
	ui.Error("  ✗  " + msg)
}

func reportSuccess(g *ui.Gum, msg string) {
	if g != nil {
		g.Success("  " + msg)
		return
	}
	ui.Success("  " + msg)
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  unq /path/to/App.app")
	fmt.Fprintln(os.Stderr, "  unq /path/to/binary")
	fmt.Fprintln(os.Stderr, "  unq                 # picker natif par défaut")
	fmt.Fprintln(os.Stderr, "  unq --interactive   # forcer le picker")
	fmt.Fprintln(os.Stderr, "  unq --gum           # utiliser gum si installé")
}
