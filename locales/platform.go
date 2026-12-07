package locales

import (
	"fmt"
	"runtime"
	"time"
)

// RevealInFileManager returns the platform-native label for revealing a file
// or folder in the system file manager.
func RevealInFileManager() string {
	return revealInFileManager(runtime.GOOS)
}

func revealInFileManager(goos string) string {
	switch goos {
	case "darwin":
		return ShowInFinder()
	case "windows":
		return ShowInExplorer()
	default:
		return ShowInFileManager()
	}
}

// RelativeUnit selects the unit formatted by FormatRelativeAgo.
type RelativeUnit uint8

const (
	RelativeMinute RelativeUnit = iota
	RelativeHour
	RelativeDay
	RelativeMonth
	RelativeYear
)

// FormatDate formats at using one of Incipit's locale-safe date skeletons.
func FormatDate(at time.Time, skeleton string) string {
	switch skeleton {
	case "Hm":
		return at.Format("15:04")
	case "EEEE":
		return at.Format("Monday")
	case "MMMd":
		return at.Format("Jan 2")
	case "yMMMEdHm":
		return at.Format("Mon, Jan 2, 2006, 15:04")
	case "yMMMd":
		fallthrough
	default:
		return at.Format("Jan 2, 2006")
	}
}

// FormatRelativeAgo formats an elapsed duration n units in the past.
func FormatRelativeAgo(n int, unit RelativeUnit) string {
	if n < 0 {
		n = -n
	}
	if n == 1 && unit == RelativeDay {
		y := Yesterday()
		if y == "Yesterday" {
			return "yesterday"
		}
		return y
	}
	var singular, plural string
	switch unit {
	case RelativeMinute:
		singular, plural = "minute", "minutes"
	case RelativeHour:
		singular, plural = "hour", "hours"
	case RelativeDay:
		singular, plural = "day", "days"
	case RelativeMonth:
		singular, plural = "month", "months"
	case RelativeYear:
		singular, plural = "year", "years"
	default:
		return InfoUnknown()
	}
	label := plural
	if n == 1 {
		label = singular
	}
	return fmt.Sprintf("%d %s ago", n, label)
}
