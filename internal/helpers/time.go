package helpers

import (
	"fmt"
	"time"
)

func HumanAge(t time.Time) string {
	d := time.Since(t)

	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}

// just returning time since a particular period
func CutoffFromSince(since string) (time.Time, error) {
	duration, err := time.ParseDuration(since)
	if err != nil {
		return time.Time{}, err
	}

	return time.Now().Add(-duration), nil
}
