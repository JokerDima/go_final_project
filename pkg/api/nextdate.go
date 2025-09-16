package api

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

func NextDate(now time.Time, date string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("пустое правило повторения")
	}

	dstart, err := time.Parse(DateFormat, date)
	if err != nil {
		return "", errors.New("неверный формат исходной даты")
	}
	dstart = time.Date(dstart.Year(), dstart.Month(), dstart.Day(), 0, 0, 0, 0, time.UTC)
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("неверный формат правила повторения")
	}

	switch parts[0] {
	case "d":
		return handleDailyRule(now, dstart, parts)
	case "y":
		return handleYearlyRule(now, dstart)
	case "w":
		return handleWeeklyRule(now, dstart, parts)
	case "m":
		return handleMonthlyRule(now, dstart, parts)
	default:
		return "", errors.New("неподдерживаемый формат правила")
	}
}

func handleDailyRule(now, dstart time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("неверный формат для правила 'd'")
	}

	days, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", errors.New("неверное число дней")
	}

	if days <= 0 || days > 400 {
		return "", errors.New("интервал дней должен быть от 1 до 400")
	}

	next := dstart.AddDate(0, 0, days)
	for !afterNow(next, now) {
		next = next.AddDate(0, 0, days)
	}

	return next.Format(DateFormat), nil
}

func handleYearlyRule(now, dstart time.Time) (string, error) {
	next := dstart.AddDate(1, 0, 0)

	if dstart.Day() == 29 && dstart.Month() == time.February {
		if !isLeap(next.Year()) {
			next = time.Date(next.Year(), time.March, 1, 0, 0, 0, 0, time.UTC)
		}
	}

	for !afterNow(next, now) {
		next = next.AddDate(1, 0, 0)
		if dstart.Day() == 29 && dstart.Month() == time.February {
			if !isLeap(next.Year()) {
				next = time.Date(next.Year(), time.March, 1, 0, 0, 0, 0, time.UTC)
			}
		}
	}

	return next.Format(DateFormat), nil
}

func handleWeeklyRule(now, dstart time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("неверный формат для правила 'w'")
	}

	daysStr := strings.Split(parts[1], ",")
	days := make(map[int]bool)
	for _, dayStr := range daysStr {
		day, err := strconv.Atoi(dayStr)
		if err != nil || day < 1 || day > 7 {
			return "", errors.New("недопустимое значение дня недели")
		}
		days[day] = true
	}

	next := dstart
	for {
		weekday := int(next.Weekday())
		if weekday == 0 {
			weekday = 7
		}

		if days[weekday] && afterNow(next, now) {
			break
		}

		next = next.AddDate(0, 0, 1)
	}

	return next.Format(DateFormat), nil
}

func handleMonthlyRule(now, dstart time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", errors.New("неверный формат для правила 'm'")
	}

	daysStr := strings.Split(parts[1], ",")
	days := make([]int, 0)
	for _, dayStr := range daysStr {
		day, err := strconv.Atoi(dayStr)
		if err != nil || day < -2 || day > 31 || day == 0 {
			return "", errors.New("недопустимое значение дня месяца")
		}
		days = append(days, day)
	}

	months := make(map[int]bool)
	if len(parts) > 2 {
		monthsStr := strings.Split(parts[2], ",")
		for _, monthStr := range monthsStr {
			month, err := strconv.Atoi(monthStr)
			if err != nil || month < 1 || month > 12 {
				return "", errors.New("недопустимое значение месяца")
			}
			months[month] = true
		}
	}

	next := dstart
	for {
		if afterNow(next, now) {

			dayOK := false
			for _, d := range days {
				if d > 0 {
					if next.Day() == d {
						dayOK = true
						break
					}
				} else if d == -1 {
					lastDay := lastDayOfMonth(next)
					if next.Day() == lastDay {
						dayOK = true
						break
					}
				} else if d == -2 {
					lastDay := lastDayOfMonth(next)
					if next.Day() == lastDay-1 {
						dayOK = true
						break
					}
				}
			}
			monthOK := true
			if len(months) > 0 {
				monthOK = months[int(next.Month())]
			}

			if dayOK && monthOK {
				break
			}
		}

		next = next.AddDate(0, 0, 1)
	}

	return next.Format(DateFormat), nil
}

func lastDayOfMonth(t time.Time) int {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func isLeap(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}
