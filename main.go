package main

import (
	ascii "ascii/Functions"
	"fmt"
	"os"
)

func main() {
	arg := os.Args
	if len(arg) != 2 {
		fmt.Println("Error: args length should be 2")
		return
	}
	text := arg[1]
	if !ascii.TextHandle(text) {
		fmt.Println("Error: ASCII characters only")
		return
	}
	ascii.Read("standard.txt")
	ascii.PrintAsciiArt(text)
}	