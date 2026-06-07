package asciiart

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func AsciiArtFs(text, banner string) string {
	//Read path of banners
	Path := "banners/" + banner + ".txt"

	file, err := os.ReadFile(Path)
	if err != nil {
		log.Print(err)
	}
	
	ascii_text := strings.Split(string(file), "\n")
	text = strings.ReplaceAll(text, "\\n", "\n")
	words := strings.Split(text, "\n")

	var StringBuild strings.Builder

	for _, word := range words {
		if word == "" {
			StringBuild.WriteByte('\n')
			fmt.Println(word)
		}
		//Target exact length of ascii char
		for row := 0; row < 8; row++ {
			for _, char := range word {
				Index := (int(char) - 32) * 9
				StringBuild.WriteString(ascii_text[Index+row])
			}
			StringBuild.WriteByte('\n')
		}
	}
	return StringBuild.String()

}
