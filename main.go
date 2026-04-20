package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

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
	noGum       bool
	showVersion bool
}

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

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

	if opts.showVersion {
		fmt.Printf("unq %s (commit=%s, date=%s)\n", version, commit, date)
		return 0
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
			if errors.Is(err, errCanceled) {
				reportCanceled(gum)
				return exitCanceled
			}
			reportError(gum, err.Error())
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
		cmdLine := "xattr -d com.apple.quarantine"
		if kind == unq.TargetApp {
			cmdLine = "xattr -r -d com.apple.quarantine"
		}
		displayName := filepath.Base(target)

		if gum != nil {
			gum.InfoBox(
				"  App  : "+displayName,
				"  Path : "+target,
				"  Cmd  : "+cmdLine,
			)
			ok, err := gum.Confirm("  Supprimer la quarantaine ?")
			if err != nil {
				reportError(gum, err.Error())
				return exitOperationFailed
			}
			if !ok {
				reportCanceled(gum)
				return exitCanceled
			}
		} else {
			ui.InfoBox(
				"  App  : "+displayName,
				"  Path : "+target,
				"  Cmd  : "+cmdLine,
			)
			ok, err := ui.Confirm("  Supprimer la quarantaine ?")
			if err != nil {
				reportError(gum, err.Error())
				return exitOperationFailed
			}
			if !ok {
				reportCanceled(gum)
				return exitCanceled
			}
		}
	}

	if opts.dryRun {
		if err := unq.RemoveQuarantine(target, kind, true); err != nil {
			reportOperationFailed(gum, opts.verbose, err)
			return exitOperationFailed
		}
		reportSuccess(gum, "✓ dry-run OK: "+target)
		return 0
	}

	err = ui.RunSpinner("  Suppression du flag quarantaine...", 650*time.Millisecond, func() error {
		return unq.RemoveQuarantine(target, kind, false)
	})
	if err != nil {
		reportOperationFailed(gum, opts.verbose, err)
		return exitOperationFailed
	}

	targetName := filepath.Base(target)
	reportSuccess(gum, fmt.Sprintf("✓  %s est maintenant débloquée !", targetName))
	return 0
}

func chooseGum(opts options, interactive bool) *ui.Gum {
	if !interactive || opts.noGum {
		return nil
	}
	g := ui.Detect()
	if g == nil {
		return nil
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
	fs.BoolVar(&opts.noGum, "no-gum", false, "désactiver gum et forcer l'UI native")
	fs.BoolVar(&opts.showVersion, "version", false, "afficher la version")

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
	var items []catalog.Item
	if verbose {
		items, err = scanner.Build(cfg)
	} else {
		err = ui.RunSpinner("  Chargement des apps/binaires...", 450*time.Millisecond, func() error {
			var scanErr error
			items, scanErr = scanner.Build(cfg)
			return scanErr
		})
	}
	if err != nil {
		return "", err
	}
	if len(items) == 0 {
		return "", fmt.Errorf("aucune app ou binaire trouvé dans les scan_paths")
	}

	if gum != nil {
		gum.Hint("★ = récentes    ↑↓ naviguer    tape pour filtrer toutes les apps/binaires")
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
		source := catalog.DisplayPath(it.SourceDir)
		label := fmt.Sprintf("%s%-34s (%s)  %s", prefix, it.Name, catalog.RelativeTime(it.Added), source)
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

func reportCanceled(g *ui.Gum) {
	if g != nil {
		g.Canceled("  Annulé.")
		return
	}
	ui.Canceled("Annulé.")
}

func reportOperationFailed(g *ui.Gum, verbose bool, err error) {
	if verbose {
		reportError(g, fmt.Sprintf("Échec — %v", err))
		return
	}
	if g != nil {
		g.Error("  ✗  Échec — vérifiez les permissions sudo.")
		return
	}
	ui.Error("  ✗  Échec — vérifiez les permissions sudo.")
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
	fmt.Fprintln(os.Stderr, "  unq                 # picker par défaut")
	fmt.Fprintln(os.Stderr, "  unq --interactive   # forcer le picker")
	fmt.Fprintln(os.Stderr, "  unq --no-gum        # forcer UI native")
}
