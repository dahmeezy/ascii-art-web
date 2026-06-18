package main

import (
	"fmt"
	"os"
	"strings"
)

func Ascii(str, banner string) string {
	words := strings.Split(str, "\n")

	readBanner, err := os.ReadFile("banners/" + banner + ".txt")
	if err != nil {
		fmt.Println(err)
		return ""
	}

	ban := strings.Split(string(readBanner), "\n")

	var draw strings.Builder

	for _, word := range words {
		if word == "" {
			draw.WriteString("\n")
			continue
		}

		for row := 0; row < 8; row++ {
			result := ""
			for _, c := range word {
				start := (int(c)-32)*9 + 1
				result += ban[start+row]
			}
			draw.WriteString(result)
			draw.WriteString("\n")

		}
	}
	return draw.String()
}
