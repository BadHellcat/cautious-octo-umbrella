package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// ConvertAuto автоматически определяет тип данных (текст или код Морзе)
// и выполняет соответствующую конвертацию
func ConvertAuto(data string) (string, error) {
	if data == "" {
		return "", errors.New("пустая строка")
	}

	// Проверяем, является ли строка кодом Морзе
	// Код Морзе содержит только точки, тире и пробелы
	isMorse := true
	for _, char := range data {
		if char != '.' && char != '-' && char != ' ' && char != '\n' && char != '\r' && char != '\t' {
			isMorse = false
			break
		}
	}

	// Если это код Морзе, конвертируем в текст
	if isMorse && strings.ContainsAny(data, ".-") {
		result := morse.ToText(data)
		return result, nil
	}

	// Иначе конвертируем текст в код Морзе
	result := morse.ToMorse(data)
	return result, nil
}
