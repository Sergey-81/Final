package api

import (
    "errors"
    "strconv"
    "strings"
    "time"
)

func NextDate(now time.Time, dateStr string, repeat string) (string, error) {
    if repeat == "" {
        return "", errors.New("пустое правило")
    }

    parts := strings.Fields(repeat)
    if len(parts) < 1 {
        return "", errors.New("неверный формат правила")
    }

    ruleType := parts[0]

    switch ruleType {
    case "d":
        return nextDateByDays(now, dateStr, parts)
    case "y":
        return nextDateByYear(now, dateStr)
    default:
        return "", errors.New("неподдерживаемое правило")
    }
}

func nextDateByDays(now time.Time, dateStr string, parts []string) (string, error) {
    if len(parts) != 2 {
        return "", errors.New("неверный формат для правила d")
    }

    days, err := strconv.Atoi(parts[1])
    if err != nil {
        return "", errors.New("неверное число дней")
    }

    if days <= 0 || days > 400 {
        return "", errors.New("интервал должен быть от 1 до 400 дней")
    }

    date, err := time.Parse("20060102", dateStr)
    if err != nil {
        return "", errors.New("неверный формат даты")
    }

    for {
        date = date.AddDate(0, 0, days)
        if date.After(now) {
            return date.Format("20060102"), nil
        }
    }
}

func nextDateByYear(now time.Time, dateStr string) (string, error) {
    date, err := time.Parse("20060102", dateStr)
    if err != nil {
        return "", errors.New("неверный формат даты")
    }

    for {
        date = date.AddDate(1, 0, 0)
        if date.After(now) {
            return date.Format("20060102"), nil
        }
    }
}