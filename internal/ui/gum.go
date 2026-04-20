package ui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Gum struct {
	Path string
}

func Detect() *Gum {
	p, err := exec.LookPath("gum")
	if err != nil {
		return nil
	}
	return &Gum{Path: p}
}

func (g *Gum) Header() {
	_ = g.runInteractive("style",
		"--foreground", "212",
		"--border", "rounded",
		"--border-foreground", "135",
		"--padding", "0 3",
		"--margin", "0 1",
		"🔓  Unquarantine App",
		"   Supprime le flag quarantaine macOS",
	)
}

func (g *Gum) Hint(text string) {
	_ = g.runInteractive("style", "--foreground", "241", "--margin", "0 2", text)
}

func (g *Gum) InfoBox(lines ...string) {
	args := []string{"style", "--border", "normal", "--border-foreground", "135", "--padding", "0 2", "--margin", "0 1"}
	args = append(args, lines...)
	_ = g.runInteractive(args...)
}

func (g *Gum) Success(msg string) {
	_ = g.runInteractive("style",
		"--foreground", "76",
		"--border", "rounded",
		"--border-foreground", "76",
		"--padding", "0 2",
		"--margin", "0 1",
		msg,
	)
}

func (g *Gum) Canceled(msg string) {
	_ = g.runInteractive("style", "--foreground", "241", msg)
}

func (g *Gum) Error(msg string) {
	_ = g.runInteractive("style",
		"--foreground", "196",
		"--border", "rounded",
		"--border-foreground", "196",
		"--padding", "0 2",
		"--margin", "0 1",
		msg,
	)
}

func (g *Gum) Confirm(prompt string) (bool, error) {
	cmd := exec.Command(g.Path, "confirm",
		"--prompt.foreground", "135",
		"--selected.background", "212",
		"--unselected.foreground", "241",
		prompt,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (g *Gum) Spin(title string, command string, args ...string) (string, error) {
	cmdArgs := []string{
		"spin",
		"--spinner", "dot",
		"--spinner.foreground", "212",
		"--title", title,
		"--",
		command,
	}
	cmdArgs = append(cmdArgs, args...)
	cmd := exec.Command(g.Path, cmdArgs...)
	cmd.Stdin = os.Stdin
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (g *Gum) Filter(lines []string, placeholder string) (string, error) {
	cmd := exec.Command(g.Path, "filter",
		"--placeholder", placeholder,
		"--prompt", "  ❯ ",
		"--indicator", "→",
		"--indicator.foreground", "212",
		"--match.foreground", "212",
		"--prompt.foreground", "135",
		"--height", "12",
		"--no-limit",
	)
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n") + "\n")
	// gum dessine l'UI sur stderr: il faut le relier au terminal,
	// sinon on a l'impression que ça "bloque".
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "", fmt.Errorf("annulé")
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (g *Gum) runInteractive(args ...string) error {
	if len(args) == 0 {
		return nil
	}
	cmd := exec.Command(g.Path, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}
