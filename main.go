package main

import (
	"fmt"
	"os"
	"strings"
)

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
