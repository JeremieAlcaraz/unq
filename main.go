package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"unq/internal/catalog"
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
		picked, err := pickTarget(opts.verbose)
		if err != nil {
			fmt.Fprintf(os.Stderr, "✗ %v\n", err)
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
		fmt.Fprintf(os.Stderr, "✗ %v\n", err)
		if errors.Is(err, os.ErrNotExist) {
			return exitPathNotFound
		}
		if errors.Is(err, unq.ErrInvalidTargetPath) {
			return exitInvalidTargetPath
		}
		return exitUsage
	}

	if err := unq.RemoveQuarantine(target, kind, opts.dryRun); err != nil {
		fmt.Fprintf(os.Stderr, "✗ impossible de supprimer la quarantaine: %v\n", err)
		return exitOperationFailed
	}

	if opts.dryRun {
		fmt.Printf("✓ dry-run OK: %s\n", target)
	} else {
		fmt.Printf("✓ quarantaine supprimée: %s\n", target)
	}
	return 0
}

func parseArgs(args []string) (options, []string, error) {
	fs := flag.NewFlagSet("unq", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var opts options
	fs.BoolVar(&opts.interactive, "interactive", false, "ouvrir le picker")
	fs.BoolVar(&opts.interactive, "i", false, "ouvrir le picker")
	fs.BoolVar(&opts.dryRun, "dry-run", false, "afficher ce qui serait fait")
	fs.BoolVar(&opts.verbose, "verbose", false, "logs détaillés")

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

func pickTarget(verbose bool) (string, error) {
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

func isInteractiveTerminal() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  unq /path/to/App.app")
	fmt.Fprintln(os.Stderr, "  unq /path/to/binary")
	fmt.Fprintln(os.Stderr, "  unq                 # picker par défaut")
	fmt.Fprintln(os.Stderr, "  unq --interactive   # forcer le picker")
}
