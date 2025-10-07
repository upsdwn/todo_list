package utils

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const DateLayout = "20060102"

// nextDate возвращает следующую дату в формате 20060102 и ошибку
// now — время, от которого ищется ближайшая дата;
// dstart — исходное время в формате 20060102, от которого начинается отсчёт повторений;
// repeat — правило повторения в описанном выше формате.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if strings.TrimSpace(repeat) == "" {
		return "", errors.New("repeat must be is not empty")
	}

	parsedStart, err := time.Parse(DateLayout, dstart)
	if err != nil {
		return "", fmt.Errorf("failed parse start date: %w", err)
	}

	switch {
	case strings.HasPrefix(repeat, "d "):
		return nextDay(now, parsedStart, strings.TrimPrefix(repeat, "d "))
	case strings.HasPrefix(repeat, "w "):
		return nextWeekday(now, strings.TrimPrefix(repeat, "w "))
	case strings.HasPrefix(repeat, "m "):
		return nextMonthDay(now, strings.TrimPrefix(repeat, "m "))
	case repeat == "y":
		return nextYear(now, parsedStart)
	default:
		return "", fmt.Errorf("unknown repeat format: %s", repeat)
	}
}

func nextDay(now, start time.Time, param string) (string, error) {
	days, err := strconv.Atoi(param)
	if err != nil || days <= 0 || days > 400 {
		return "", fmt.Errorf("invalid day interval: %s", param)
	}

	next := start.AddDate(0, 0, days)
	for {
		if next.After(now) {
			break
		}
		next = next.AddDate(0, 0, days)
	}

	return next.Format(DateLayout), nil
}

func nextWeekday(now time.Time, rule string) (string, error) {
	parts := strings.Split(rule, ",")
	days := make(map[time.Weekday]bool)

	for _, part := range parts {
		dayNumber, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return "", fmt.Errorf("bad day of the week: %s", part)
		}
		if dayNumber < 1 || dayNumber > 7 {
			return "", fmt.Errorf("day of the week must be 1-7: %d", dayNumber)
		}

		var weekday time.Weekday
		if dayNumber == 7 {
			weekday = time.Sunday
		} else {
			weekday = time.Weekday(dayNumber)
		}
		days[weekday] = true
	}

	// Ищем ближайший день, который есть в списке
	// проверяем ближайшие 14 дней на всякий случай
	for i := 1; i <= 14; i++ {
		candidate := now.AddDate(0, 0, i)
		if days[candidate.Weekday()] {
			return candidate.Format(DateLayout), nil
		}
	}

	return "", fmt.Errorf("no matching week day found")
}

func nextMonthDay(now time.Time, rule string) (string, error) {
	parts := strings.FieldsFunc(rule, func(r rune) bool { return r == ',' || r == ' ' })

	var (
		days       []int
		hasLast    bool
		hasPreLast bool
	)

	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n == 0 || n < -2 || n > 31 {
			return "", fmt.Errorf("invalid month day: %s", p)
		}
		switch n {
		case -1:
			hasLast = true
		case -2:
			hasPreLast = true
		default:
			days = append(days, n)
		}
	}

	for i := range 12 {
		monthDate := now.AddDate(0, i, 0)
		year, month := monthDate.Year(), monthDate.Month()
		daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, now.Location()).Day()

		// Проверка обычных чисел
		for _, d := range days {
			if d <= daysInMonth {
				candidate := time.Date(year, month, d, 0, 0, 0, 0, now.Location())
				if candidate.After(now) {
					return candidate.Format(DateLayout), nil
				}
			}
		}

		// Проверка -1 (последний день)
		if hasLast {
			lastDay := time.Date(year, month, daysInMonth, 0, 0, 0, 0, now.Location())
			if lastDay.After(now) {
				return lastDay.Format(DateLayout), nil
			}
		}

		// Проверка -2 (предпоследний день)
		if hasPreLast && daysInMonth > 1 {
			preLastDay := time.Date(year, month, daysInMonth-1, 0, 0, 0, 0, now.Location())
			if preLastDay.After(now) {
				return preLastDay.Format(DateLayout), nil
			}
		}
	}

	return "", fmt.Errorf("no matching month day found")
}

func nextYear(now, start time.Time) (string, error) {
	next := start.AddDate(1, 0, 0)
	for {
		if next.After(now) {
			break
		}
		next = next.AddDate(1, 0, 0)
	}
	return next.Format(DateLayout), nil
}
