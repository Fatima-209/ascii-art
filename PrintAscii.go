package main

import "fmt"

func PrintAscii(text string, lines bool, lineNum int, newLine bool) {
	// This will print empty lines base on the input number of lines
	if lines {
		for i := 0; i < lineNum; i++ {
			fmt.Println()
		}
		return
	}
	
}