package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyInput = errors.New("empty input")

const allowedMorseSpace = " \n\r\t"

func DetectAndConvert(input string) (string, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", ErrEmptyInput
	}

	if isLikelyMorse(s) {
		return morse.ToText(s), nil
	}
	return morse.ToMorse(s), nil
}

func isLikelyMorse(s string) bool {
	for _, r := range s {
		if strings.ContainsRune(allowedMorseSpace, r) {
			continue
		}
		if r != '.' && r != '-' {
			return false
		}
	}
	return true
}
