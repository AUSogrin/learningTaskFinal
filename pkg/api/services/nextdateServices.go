package services

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	if repeat == "" {
		return "", errors.New("empty line")
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", errors.New("incorrect date format")
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("incorrect format")
	}

	switch parts[0] {
	case "d":
		return handleDaily(now, date, parts)
	case "y":
		return handleYearly(now, date)
	case "w":
		return handleWeekly(now, date, parts)
	case "m":
		return handleMonthly(now, date, parts)
	default:
		return "", errors.New("unsupported repeat format")
	}
}
func handleDaily(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("incorrect date format")
	}
	days, err := parseDays(parts[1])
	if err != nil {
		return "", err
	}
	for {
		date = date.AddDate(0, 0, days)
		if date.After(now) {
			return date.Format(dateFormat), nil
		}
	}
}

func handleYearly(now, date time.Time) (string, error) {

	for {
		date = date.AddDate(1, 0, 0)
		if date.After(now) {
			return date.Format(dateFormat), nil
		}
	}
}

func handleWeekly(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("incorrect format of the days of the week")
	}

	var weekDays [8]bool

	days := strings.Split(parts[1], ",")
	for _, dstart := range days {
		day, err := strconv.Atoi(dstart)
		if err != nil || day < 1 || day > 7 {
			return "", errors.New("wrong day of the week")
		}
		weekDays[day] = true
	}

	for i := 0; i < 365*3; i++ {
		date = date.AddDate(0, 0, 1)
		weekDay := int(date.Weekday())
		if weekDay == 0 {
			weekDay = 7
		}
		if weekDays[weekDay] && date.After(now) {
			return date.Format(dateFormat), nil
		}
	}

	return "", errors.New("couldn't find the next date")

}

func handleMonthly(now, date time.Time, parts []string) (string, error) {

	var (
		days   [32]bool
		months [13]bool
	)

	dayParts := strings.Split(parts[1], ",")
	for _, dstart := range dayParts {
		day, err := parseDay(dstart)
		if err != nil {
			return "", err
		}
		if day == -1 {
			days[31] = true
		} else if day == -2 {
			days[30] = true
		} else if day >= 1 && day <= 31 {
			days[day] = true
		}
	}
	if len(parts) > 2 {
		monthParts := strings.Split(parts[2], ",")
		for _, mstart := range monthParts {
			month, err := strconv.Atoi(mstart)
			if err != nil || month < 1 || month > 12 {
				return "", errors.New("wrong month")
			}
			months[month] = true
		}
	} else {
		for i := 1; i <= 12; i++ {
			months[i] = true
		}
	}

	if len(dayParts) == 1 && dayParts[0] == "31" {
		for i := 0; i < 12; i++ {
			date = date.AddDate(0, 1, 0)
			lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
			if lastDay >= 31 && months[int(date.Month())] {
				newDate := time.Date(date.Year(), date.Month(), 31, 0, 0, 0, 0, time.UTC)
				if newDate.After(now) {
					return newDate.Format(dateFormat), nil
				}
			}
		}
		return "", errors.New("couldn't find the next date with day 31")
	}

	for i := 0; i < 366*3; i++ {
		date = date.AddDate(0, 0, 1)
		currentMonth := int(date.Month())
		currentDay := date.Day()
		lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()

		if !months[currentMonth] {
			continue
		}

		if days[31] && currentDay == lastDay && date.After(now) {
			return date.Format(dateFormat), nil
		}
		if days[30] && currentDay == lastDay-1 && date.After(now) {
			return date.Format(dateFormat), nil
		}

		if currentDay <= 31 && days[currentDay] && date.After(now) {
			if currentDay == 31 && lastDay < 31 {
				continue
			}
			return date.Format(dateFormat), nil
		}
	}

	return "", errors.New("couldn't find the next date")

}

func parseDay(dstart string) (int, error) {
	if dstart == "-1" || dstart == "-2" {
		day, err := strconv.Atoi(dstart)
		if err != nil {
			return 0, errors.New("invalid day format")
		}
		return day, nil
	}

	day, err := strconv.Atoi(dstart)
	if err != nil || day < 1 || day > 31 {
		return 0, errors.New("day must be between 1-31 or -1/-2")
	}
	return day, nil
}

func parseDays(s string) (int, error) {
	days, err := strconv.Atoi(s)
	if err != nil {
		return 0, errors.New("incorrect number of days")
	}
	if days <= 0 || days > 400 {
		return 0, errors.New("the interval of days should be 1-400")
	}
	return days, nil
}
