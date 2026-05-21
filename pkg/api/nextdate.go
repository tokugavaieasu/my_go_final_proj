package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)


const DateFormat = "20060102"


func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("правило повторения не указано")
	}
	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("некорректная исходная дата: %s", dstart)
	}
	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("пустое правило повторения")
	}
	rule := parts[0]
	switch rule {
	case "d":
		return nextDateDays(now, date, parts)
	case "y":
		return nextDateYear(now, date)
	case "w":
		return nextDateWeek(now, date, parts)
	case "m":
		return nextDateMonth(now, date, parts)
	default:
		return "", fmt.Errorf("неподдерживаемый формат правила: %s", rule)
	}
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")
	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "некорректная дата now"})
			return
		}
	}
	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(next))
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func nextDateDays(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", fmt.Errorf("неверный формат правила d")
	}
	days, err := strconv.Atoi(parts[1])
	if err != nil || days < 1 || days > 400 {
		return "", fmt.Errorf("недопустимый интервал дней: %s", parts[1])
	}
	for {
		date = date.AddDate(0, 0, days)
		if afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

func nextDateYear(now time.Time, date time.Time) (string, error) {
	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

func nextDateWeek(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", fmt.Errorf("неверный формат правила w")
	}
	var weekdays [7]bool
	daysStr := strings.Split(parts[1], ",")
	for _, s := range daysStr {
		d, err := strconv.Atoi(s)
		if err != nil || d < 1 || d > 7 {
			return "", fmt.Errorf("недопустимый день недели: %s", s)
		}
		if d == 7 {
			weekdays[0] = true
		} else {
			weekdays[d] = true
		}
	}
	date = date.AddDate(0, 0, 1)
	for {
		if afterNow(date, now) && weekdays[date.Weekday()] {
			return date.Format(DateFormat), nil
		}
		date = date.AddDate(0, 0, 1)
	}
}

func nextDateMonth(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 || len(parts) > 3 {
		return "", fmt.Errorf("неверный формат правила m")
	}
	daysMap := make(map[int]bool)
	lastDay := false
	penultimateDay := false
	daysStr := strings.Split(parts[1], ",")
	for _, s := range daysStr {
		if s == "-1" {
			lastDay = true
		} else if s == "-2" {
			penultimateDay = true
		} else {
			d, err := strconv.Atoi(s)
			if err != nil || d < 1 || d > 31 {
				return "", fmt.Errorf("недопустимый день месяца: %s", s)
			}
			daysMap[d] = true
		}
	}
	monthsMap := make(map[time.Month]bool)
	allMonths := true
	if len(parts) == 3 {
		allMonths = false
		monthsStr := strings.Split(parts[2], ",")
		for _, s := range monthsStr {
			m, err := strconv.Atoi(s)
			if err != nil || m < 1 || m > 12 {
				return "", fmt.Errorf("недопустимый месяц: %s", s)
			}
			monthsMap[time.Month(m)] = true
		}
	}
	getLastDay := func(year int, month time.Month) int {
		firstOfNextMonth := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
		return firstOfNextMonth.AddDate(0, 0, -1).Day()
	}
	dateMatches := func(d time.Time) bool {
		if !allMonths && !monthsMap[d.Month()] {
			return false
		}
		day := d.Day()
		last := getLastDay(d.Year(), d.Month())
		if daysMap[day] {
			return true
		}
		if lastDay && day == last {
			return true
		}
		if penultimateDay && day == last-1 {
			return true
		}
		return false
	}
	date = date.AddDate(0, 0, 1)
	maxIterations := 365 * 10
	for i := 0; i < maxIterations; i++ {
		if afterNow(date, now) && dateMatches(date) {
			return date.Format(DateFormat), nil
		}
		date = date.AddDate(0, 0, 1)
	}
	return "", fmt.Errorf("не удалось найти следующую дату в  интервале")
}