package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	pink   = lipgloss.Color("212")
	purple = lipgloss.Color("135")
	gray   = lipgloss.Color("241")
	green  = lipgloss.Color("76")
	red    = lipgloss.Color("196")
)

func Header() {
	box := lipgloss.NewStyle().
		Foreground(pink).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(purple).
		Padding(0, 3).
		Margin(0, 1)

	fmt.Println()
	fmt.Println(box.Render("🔓  Unquarantine App\n   Supprime le flag quarantaine macOS"))
	fmt.Println()
}

func Hint(text string) {
	fmt.Println(lipgloss.NewStyle().Foreground(gray).Margin(0, 2).Render(text))
}

func InfoBox(lines ...string) {
	fmt.Println(lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(purple).
		Padding(0, 2).
		Margin(0, 1).
		Render(strings.Join(lines, "\n")))
}

func Success(text string) {
	fmt.Println()
	fmt.Println(lipgloss.NewStyle().
		Foreground(green).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(green).
		Padding(0, 2).
		Margin(0, 1).
		Render(text))
	fmt.Println()
}

func Canceled(text string) {
	fmt.Println(lipgloss.NewStyle().Foreground(gray).Render(text))
}

func Error(text string) {
	fmt.Println()
	fmt.Println(lipgloss.NewStyle().
		Foreground(red).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(red).
		Padding(0, 2).
		Margin(0, 1).
		Render(text))
	fmt.Println()
}

func Confirm(prompt string) (bool, error) {
	reader := bufio.NewReader(os.Stdin)
	line := lipgloss.NewStyle().Foreground(purple).Render(prompt + " [y/N]: ")
	fmt.Print(line)
	answer, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	a := strings.ToLower(strings.TrimSpace(answer))
	return a == "y" || a == "yes" || a == "o" || a == "oui", nil
}
