package ui

import (
	"fmt"
	"strings"

	"unq/internal/catalog"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type pickerItem struct {
	item catalog.Item
}

func (p pickerItem) FilterValue() string {
	return p.item.Name + " " + p.item.Path + " " + p.item.SourceDir
}
func (p pickerItem) Title() string { return p.item.Name }
func (p pickerItem) Description() string {
	return fmt.Sprintf("%s • %s • %s", catalog.RelativeTime(p.item.Added), catalog.DisplayPath(p.item.SourceDir), catalog.DisplayPath(p.item.Path))
}

type pickerModel struct {
	list      list.Model
	choice    *catalog.Item
	cancelled bool
}

func (m pickerModel) Init() tea.Cmd { return nil }

func (m pickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			if it, ok := m.list.SelectedItem().(pickerItem); ok {
				picked := it.item
				m.choice = &picked
				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m pickerModel) View() string {
	header := lipgloss.NewStyle().Foreground(gray).MarginLeft(2).Render("★ = récents    ↑↓ naviguer    / pour filtrer")
	return "\n" + header + "\n\n" + m.list.View()
}

func PickItem(items []catalog.Item, maxDisplay int) (catalog.Item, error) {
	if len(items) == 0 {
		return catalog.Item{}, fmt.Errorf("aucun élément trouvable")
	}

	listItems := make([]list.Item, 0, len(items))
	for i, it := range items {
		display := it
		if i < 5 {
			display.Name = "★ " + it.Name
		}
		listItems = append(listItems, pickerItem{item: display})
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(pink).BorderForeground(pink)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(pink)
	delegate.Styles.NormalTitle = delegate.Styles.NormalTitle.Foreground(lipgloss.Color("252"))
	delegate.Styles.DimmedTitle = delegate.Styles.DimmedTitle.Foreground(gray)

	height := 14
	if maxDisplay > 0 && maxDisplay < height {
		height = maxDisplay
	}

	l := list.New(listItems, delegate, 120, height)
	l.Title = fmt.Sprintf("Choisir une cible parmi %d éléments", len(items))
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(true)
	l.Styles.Title = l.Styles.Title.Foreground(purple).Bold(true)
	l.Styles.PaginationStyle = l.Styles.PaginationStyle.Foreground(gray)
	l.Styles.HelpStyle = l.Styles.HelpStyle.Foreground(gray)

	m := pickerModel{list: l}
	final, err := tea.NewProgram(m).Run()
	if err != nil {
		return catalog.Item{}, err
	}

	pm, ok := final.(pickerModel)
	if !ok {
		return catalog.Item{}, fmt.Errorf("erreur interne picker")
	}
	if pm.cancelled {
		return catalog.Item{}, fmt.Errorf("annulé")
	}
	if pm.choice == nil {
		return catalog.Item{}, fmt.Errorf("aucune sélection")
	}

	out := *pm.choice
	out.Name = strings.TrimPrefix(out.Name, "★ ")
	return out, nil
}
