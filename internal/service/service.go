package service

import (
	"errors"
	"strings"
	"unicode"

	"finalSixSprint/pkg/morse"
)

// ErrInvalidInput возвращается, если не удалось ничего распознать
var ErrInvalidInput = errors.New("unable to determine input type")

// определяет что подано и возвращает противоположное представление
func Convert(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", ErrInvalidInput
	}
	// проверка на морзе
	isMorse := true
	for _, ch := range input {
		if ch != '.' && ch != '-' && ch != ' ' && ch != '\n' && ch != '\r' {
			isMorse = false
			break
		}
	}
	// если морзе то конвертирует в текст
	if isMorse {
		return morse.ToText(input), nil
	}

	// проверка на текст
	hasText := false
	for _, ch := range input {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			hasText = true
			break
		}
	}

	// если текст найден конвертирует в морзе
	if hasText {
		return morse.ToMorse(input), nil
	}

	// иначе не распознано
	return "", ErrInvalidInput
}
