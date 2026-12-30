package main

import (
	"bufio"
	"fmt"
	"strings"
)

func readInput(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)

	input, err := reader.ReadString('\n')
	if err != nil {
		return ""
	}

	return strings.TrimSpace(input)
}
