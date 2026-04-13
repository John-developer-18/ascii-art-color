package ascii

import  "fmt"

func PrintASCII(input string, substring string, color string, lines []string) {

		// Exit if input is empty
		if input == "" {
			return
		}

		// Print a single newline if input is literal "\n"
		if input == "\\n" {
			fmt.Println()
			return
		}

		processedLines := LinesProcessing(lines)

		inputLines := parseInput(input)

		for _, inputLine := range inputLines {
			var artLines [][]string

			if inputLine == "" {
				fmt.Println()
				continue
			}

			for _, char := range inputLine {
				index := int(char) - 32
				artLines = append(artLines, processedLines[index])
			}
			printChar(artLines, indexToColor(inputLine, substring), color)
		}
}
