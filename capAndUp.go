package main

import (
	"fmt"
	"strings"
)

func processSpecialWords(words []string) []string {
	result := make([]string, len(words)) // avoid modifying original
	copy(result, words)

	for i := 0; i < len(result); i++ {
		switch result[i] {
		case "(cap)":
			if i > 0 {
				result[i-1] = strings.Title(result[i-1])
			}
			// Remove the command
			result = append(result[:i], result[i+1:]...)
			i-- // adjust index after removal

		case "(up)":
			if i > 0 {
				result[i-1] = strings.ToUpper(result[i-1])
			}
			result = append(result[:i], result[i+1:]...)
			i--
		}
	}
	return result
}

func main() {
	input := []string{"Hello", "world", "(cap)"}
	output := processSpecialWords(input)
	fmt.Println(output) // [HELLO WORLD]
}
