package utils

import (
	"fmt"
	"time"
)

func FormatRuDate(t time.Time) string {
	months := map[time.Month]string{
		time.January:   "января",
		time.February:  "февраля",
		time.March:     "марта",
		time.April:     "апреля",
		time.May:       "мая",
		time.June:      "июня",
		time.July:      "июля",
		time.August:    "августа",
		time.September: "сентября",
		time.October:   "октября",
		time.November:  "ноября",
		time.December:  "декабря",
	}

	return fmt.Sprintf(
		"%d %s %02d:%02d",
		t.Day(),
		months[t.Month()],
		t.Hour(),
		t.Minute(),
	)
}
