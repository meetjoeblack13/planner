package api

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func afterNow(date, now time.Time) bool {
	return date.Format("20060102") > now.Format("20060102")
}

// функция для поиска нужного дня месяца в m
func whatDate(date time.Time, day int) (int, error) {
	switch {
	case day > 0 && day <= 31:
		return day, nil
	case day == -1:
		lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		return lastDay, nil
	case day == -2:
		lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		return lastDay - 1, nil
	default:
		return 0, fmt.Errorf("неверный день месяца: %d", day)
	}
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", fmt.Errorf("неверный формат даты: %w", err)
	}

	if repeat == "" {
		return "", fmt.Errorf("пустая строка правила")
	}

	rule := strings.Split(repeat, " ")

	switch rule[0] {
	case "d":
		if len(rule) < 2 {
			return "", fmt.Errorf("не указан интервал")
		}
		interval, err := strconv.Atoi(rule[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", fmt.Errorf("неверный интервал: %w", err)
		}
		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format("20060102"), nil

	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format("20060102"), nil

	case "w":
		if len(rule) < 2 {
			return "", fmt.Errorf("не указаны дни недели")
		}
		days := strings.Split(rule[1], ",")

		// собираем список дней недели
		var weekdays []int
		for _, d := range days {
			day, err := strconv.Atoi(d)
			if err != nil || day < 1 || day > 7 {
				return "", fmt.Errorf("неверный день недели: %w", err)
			}
			weekdays = append(weekdays, day)
		}

		// сдвигаем date на один день вперёд и проверяем
		for {
			date = date.AddDate(0, 0, 1)
			weekday := int(date.Weekday())
			for _, wd := range weekdays {
				if weekday == wd && afterNow(date, now) {
					return date.Format("20060102"), nil
				}
			}
		}

	case "m":
		if len(rule) < 2 {
			return "", fmt.Errorf("не указаны дни месяца")
		}
		days := strings.Split(rule[1], ",")

		// собираем список дней месяца
		var calendar []int
		for _, d := range days {
			day, err := strconv.Atoi(d)
			if err != nil {
				return "", fmt.Errorf("ошибка парсинга: %w", err)
			}
			result, err := whatDate(date, day)
			if err != nil {
				return "", err
			}
			calendar = append(calendar, result)
		}

		// опциональные месяцы
		var months []int
		if len(rule) == 3 {
			for _, m := range strings.Split(rule[2], ",") {
				month, err := strconv.Atoi(m)
				if err != nil || month < 1 || month > 12 {
					return "", fmt.Errorf("неверный месяц: %s", m)
				}
				months = append(months, month)
			}
		}

		// сдвигаем date на один день вперёд и проверяем
		for {
			date = date.AddDate(0, 0, 1)
			for _, md := range calendar {
				if date.Day() == md && afterNow(date, now) {
					if len(months) == 0 {
						return date.Format("20060102"), nil
					}
					for _, mn := range months {
						if int(date.Month()) == mn {
							return date.Format("20060102"), nil
						}
					}
				}
			}
		}
	default:
		return "", fmt.Errorf("неизвестное правило")
	}
}
