package utils

import (
	"errors"
	"strings"
)

func SplitNameAndReg(input string) (string, string, error) {
	parts := strings.Fields(strings.TrimSpace(input))

	if len(parts) < 2 {
		return "", "", errors.New("invalid name format")
	}

	reg := strings.ToUpper(parts[len(parts)-1])
	name := strings.Join(parts[:len(parts)-1], " ")

	return name, reg, nil
}
