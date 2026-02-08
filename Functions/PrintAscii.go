package ascii

import (
	"fmt"
	"strings"
)

// newLine = bool to indicate weather to handle a \n or not
// lines = To print a new line before the outpur or not
func PrintAsciiArt(text string) {
	// Replace literal "\n" with actual newline characters
	text = strings.ReplaceAll(text, `\n`, "\n")
	userLines := strings.Split(text, "\n")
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
				outputString += art[int(char)-32][i]
			}
			fmt.Println(outputString)
		}

	}
}
