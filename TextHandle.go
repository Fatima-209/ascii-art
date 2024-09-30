package main

import "unicode"

func TextHandle(text string) bool {
	for _, c := range text {
		if c > unicode.MaxASCII {
			return false
		}
	}
	return true
}
