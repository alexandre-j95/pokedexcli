package main

import (
	"strings"
)

func cleanInput(text string) []string {
	res := strings.Fields(strings.ToLower(text))
	return res
}
