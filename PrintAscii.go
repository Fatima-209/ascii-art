package main

import (
	"fmt"
	"strings"
)

// newLine = bool to indicate weather to handle a \n or not
// lines = To print a new line before the outpur or not
func PrintAsciiArt(text string) {
	userLines := strings.Split(text, "\n") // Split on actual new line characters.
	
	for _, line := range userLines {
		if line == "" {
			fmt.Println() // Print an empty line for empty input
			continue
		}

		// Print corresponding ASCII art for each character in the line
		for i := 0; i < 8; i++ { 
			outputString := ""
			for _, char := range line {
				if char < 32 || char > 126 {
					continue
				}
				outputString += art[char-32][i]
			}
			fmt.Println(outputString) // Print the constructed line for the ASCII art
		}
	}
}