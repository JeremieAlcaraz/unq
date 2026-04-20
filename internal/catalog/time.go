package catalog

import (
	"fmt"
	"time"
)

func RelativeTime(t time.Time) string {
	if t.IsZero() {
		return "date inconnue"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "à l'instant"
	case d < time.Hour:
		return fmt.Sprintf("il y a %d min", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("il y a %d h", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("il y a %d j", int(d.Hours()/24))
	default:
		return fmt.Sprintf("il y a %d sem", int(d.Hours()/(24*7)))
	}
}
