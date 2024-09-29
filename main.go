package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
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
	for scanner.Scan() {
		line := scanner.Text()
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

func main() {
	arg := os.Args
	if len(arg) != 2 {
		fmt.Println("Error args length")
		return
	}
	text := arg[1]
	Read("standard.txt")
	lines := strings.Split(text, "\\n")
	for _, line := range lines {
		if line == "" {
			fmt.Println()
			continue
		} else {
			fmt.Println(line)
		}
	}

}
