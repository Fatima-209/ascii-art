package ascii

import (
	"bufio"
	"fmt"
	"os"
)

var art [][]string
var array []string

func Read(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 0
	// loops through each line
	for scanner.Scan() {
		line := scanner.Text()
		// seperation (line) between characters
		if line == "" {
			if count > 0 {
				art = append(art, array)
				count = 0
				array = []string{}
			}
			continue
		}
		count++
		array = append(array, line)
		if count == 8 {
			art = append(art, array)
			count = 0
			array = []string{}
		}
	}

	if count > 0 {
		art = append(art, array)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
}
