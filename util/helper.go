package util

import (
	"database/sql"
	"regexp"
	"strconv"
	"strings"
)

func ReplaceQueryParams(namedQuery string, params map[string]interface{}) (string, []interface{}) {
	var (
		i    int = 1
		args []interface{}
	)

	for k, v := range params {
		if k != "" {
			namedQuery = strings.ReplaceAll(namedQuery, ":"+k, "$"+strconv.Itoa(i))

			args = append(args, v)
			i++
		}
	}

	return namedQuery, args
}

func IsDate(date string) bool {
	pattern := `^\d{2}-\d{2}-\d{4}$`

	regex := regexp.MustCompile(pattern)

	return regex.MatchString(date)
}

func IsName(name string) bool {
	pattern := `^[a-zA-Zа-яА-Я\s]+$`

	regex := regexp.MustCompile(pattern)

	return regex.MatchString(name)
}

func IsNumber(input string) bool {
	pattern := `^[0-9]+$`

	regex := regexp.MustCompile(pattern)

	return regex.MatchString(input)
}

func IsValidTimeRange(time string) (string, bool) {
	time = strings.ReplaceAll(time, " ", "")
	pattern := `^(0?[0-9]|1[0-9]|2[0-3]):[0-5][0-9]-(0?[0-9]|1[0-9]|2[0-3]):[0-5][0-9]$`

	regex := regexp.MustCompile(pattern)

	return time, regex.MatchString(time)
}

func IsCardNumber(cardNumber string) bool {
	pattern := `^[0-9]{16}$`

	regex := regexp.MustCompile(pattern)

	return regex.MatchString(cardNumber)
}

func IsValidPhone(phone string) bool {
	pattern := `^998\d{9}$`

	regex := regexp.MustCompile(pattern)

	return regex.MatchString(phone)
}

func NewNullString(s string) sql.NullString {
	if len(s) == 0 {
		return sql.NullString{}
	}
	return sql.NullString{
		String: s,
		Valid:  true,
	}
}
