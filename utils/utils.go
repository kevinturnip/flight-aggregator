package utils

import (
	"fmt"
	"strings"
	"time"
)

func ParseTimeOrZero(value string) time.Time {
	if value == "" {
		return time.Time{}
	}

	// Replace +0700 with +07:00 to match RFC3339
	if len(value) > 5 {
		last5 := value[len(value)-5:]
		if (last5[0] == '+' || last5[0] == '-') && last5[3] != ':' {
			value = value[:len(value)-5] + last5[:3] + ":" + last5[3:]
		}
	}

	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}
	}
	return t
}

func Citycode(s string) (r string) {
	switch s {
	case "CGK":
		r = "Jakarta"
		return
	case "DPS":
		r = "Bali"
	case "SUB":
		r = "Surabaya"
	}
	return
}

func FormatDuration(minutes int) string {
	h := minutes / 60
	m := minutes % 60
	return strings.TrimSpace(strings.Join([]string{
		func() string {
			if h > 0 {
				return fmt.Sprintf("%dh", h)
			} else {
				return ""
			}
		}(),
		fmt.Sprintf("%dm", m),
	}, " "))
}

// Helper: convert int to string
func IntToString(i int) string {
	return fmt.Sprintf("%d", i)
}

func ParseHHMM(s string) (int, int) {
	t, _ := time.Parse("15:04", s)
	return t.Hour(), t.Minute()
}

func ParseTravelTime(travel string) int {
	var hours, minutes int
	fmt.Sscanf(travel, "%dh %dm", &hours, &minutes)
	return hours*60 + minutes
}
