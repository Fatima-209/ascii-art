package main

import (

	"fmt"
	"os"
	"strings"

)

func main() {
	arg := os.Args
	text := arg[1]
	if len(arg) != 2 {
		fmt.Println("Error args length")
		return
	}
	
	if !TextHandle(text) {
		fmt.Println("Error: ASCII characters only")
		return
	}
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
