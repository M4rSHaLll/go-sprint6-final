package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(data string) bool {
	countMorseSymb := strings.Count(data, "-") + strings.Count(data, ".") + strings.Count(data, " ")
	if countMorseSymb == len(data) {
		return true
	}
	return false
}

func Convert(data string) (string, error) {
	var newData string
	if isMorse(data) {
		newData = morse.ToText(data)
		return newData, nil
	}
	newData = morse.ToMorse(data)
	if !isMorse(newData) {
		return "", fmt.Errorf("Incorrect data format for conversion to Morse code")
	}
	return newData, nil

}
