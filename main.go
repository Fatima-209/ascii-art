package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

func main() {
	arg := os.Args
	
	if len(arg) != 2 {
		fmt.Println("Error: args length should be 2")
		return
	}
	text := arg[1]
	if !TextHandle(text) {
		fmt.Println("Error: ASCII characters only")
		return
	}
	Read("standard.txt")
	PrintAsciiArt(text)
}