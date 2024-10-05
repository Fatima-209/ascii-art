package main

import (
	ascii "ascii/Functions"
	"fmt"
	"os"
)

func main() {
	arg := os.Args
	text := arg[1]
	
	if len(arg) != 2 {
		fmt.Println("Error: args length should be 2")
		return
	}
	
	if !ascii.TextHandle(text) {
		fmt.Println("Error: ASCII characters only")
		return
	}
	ascii.Read("standard.txt")
	ascii.PrintAsciiArt(text)
}