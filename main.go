package main

import (
	asciiart "ascii-art-fs/asciiArt"
	"fmt"
	"os"
)

func main() {
	text := ""
	banner := "standard"

	if len(os.Args) == 2 {
		text = os.Args[1]
		if text == "" {
			return
		}
		if text == "\\n" {
			fmt.Println()
			return
		}
	}
	if len(os.Args) == 3 {
		text = os.Args[1]
		banner = os.Args[2]

	}

	result := asciiart.AsciiArtFs(text, banner)
	fmt.Println(result)

}
