package internal

import (
	"fmt"
	"strings"
)

func Normalize(input string) (string, error) {
	result := strings.ReplaceAll(input, " ", "")
	result = strings.ReplaceAll(result, "-", "")

	for _, ch := range result {
		if ch < '0' || ch > '9' {
			return "", fmt.Errorf("номер содержит неправильные символы")
		}
	}

	if len(result) != 16 {
		return "", fmt.Errorf("неверный номер")
	}

	return result, nil
}

func Mask(number string) string {
	if len(number) != 16 {
		return ""
	}
	return number[0:4] + " **** **** " + number[12:16]
}
