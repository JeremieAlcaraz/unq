package catalog

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Pick(items []Item, max int) (Item, error) {
	if len(items) == 0 {
		return Item{}, fmt.Errorf("aucun élément trouvable")
	}
	if max <= 0 {
		max = 25
	}

	reader := bufio.NewReader(os.Stdin)
	filtered := items

	for {
		fmt.Print("\nFiltre (Entrée = tout, q = quitter): ")
		f, err := reader.ReadString('\n')
		if err != nil {
			return Item{}, err
		}
		f = strings.TrimSpace(f)
		if strings.EqualFold(f, "q") {
			return Item{}, fmt.Errorf("annulé")
		}

		if f == "" {
			filtered = items
		} else {
			filtered = filterItems(items, f)
		}

		if len(filtered) == 0 {
			fmt.Println("Aucun résultat, réessaie.")
			continue
		}

		display := filtered
		if len(display) > max {
			display = display[:max]
		}

		fmt.Println()
		for i, it := range display {
			fmt.Printf("%2d) %-48s %s\n", i+1, it.Name, RelativeTime(it.Added))
		}
		if len(filtered) > len(display) {
			fmt.Printf("... %d autres résultats (raffine le filtre)\n", len(filtered)-len(display))
		}

		fmt.Print("Choix numéro (Entrée = refiltrer, q = quitter): ")
		choice, err := reader.ReadString('\n')
		if err != nil {
			return Item{}, err
		}
		choice = strings.TrimSpace(choice)
		if choice == "" {
			continue
		}
		if strings.EqualFold(choice, "q") {
			return Item{}, fmt.Errorf("annulé")
		}

		n, err := strconv.Atoi(choice)
		if err != nil || n < 1 || n > len(display) {
			fmt.Println("Choix invalide.")
			continue
		}
		return display[n-1], nil
	}
}

func filterItems(items []Item, needle string) []Item {
	needle = strings.ToLower(needle)
	out := make([]Item, 0, len(items))
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.Name), needle) || strings.Contains(strings.ToLower(it.Path), needle) {
			out = append(out, it)
		}
	}
	return out
}
