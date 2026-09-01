package api

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if dstart == "" {
		return "", errors.New("пустая дата dstart")
	}
	if repeat == "" {
		return "", errors.New("правило поторения задачи не указано")
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Split(strings.TrimSpace(repeat), " ")
	if len(parts) == 0 {
		return "", errors.New("некорректный формат правила повторения")
	}

	rule := parts[0]

	switch rule {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("формат d <число> нарушен: не указано количество дней")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", errors.New("формат d <число> нарушен: интервал не является числом")
		}
		if days <= 0 || days > 400 {
			return "", errors.New("интервал дней должен быть от 1 до 400")
		}
		return nextDateByDays(date, now, days)

	case "y":
		if len(parts) != 1 {
			return "", errors.New("формат y нарушен: лишние аргументы")
		}
		return nextDateByYear(date, now)

	default:
		return "", errors.New("неподдерживаемый формат правила повторения: " + rule)
	}
}

func nextDateByDays(start time.Time, now time.Time, days int) (string, error) {
	date := start

	if !date.Before(now) {
		date = date.AddDate(0, 0, days)
	}

	for date.Before(now) {
		date = date.AddDate(0, 0, days)
	}

	return date.Format(DateFormat), nil
}

func nextDateByYear(start time.Time, now time.Time) (string, error) {
	date := start
	for {
		date = date.AddDate(1, 0, 0)
		if date.After(now) {
			break
		}
	}
	return date.Format(DateFormat), nil
}
