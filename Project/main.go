package main

import (
	"ascii"
	"fmt"
	"os"
	"strings"
)

func main() {

	usage := `Usage: go run . [OPTION] [STRING]

EX: go run . --color=<color> <substring to be colored> "something"`

	lines, err := ascii.ReadFont("standard.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	switch len(os.Args) {
	case 2:
		input := os.Args[1]

		ascii.PrintASCII(input, "", "", lines)
	
	case 3:
		input := os.Args[2]
		colorArray := strings.Split(os.Args[1], "=")
		if len(colorArray)!= 2 {
			fmt.Println(usage)
			return
		}
		if !ascii.IsColorFlag(colorArray[0]){
			fmt.Println(usage)
			return
		}
		color := strings.ToLower(colorArray[1])

		ascii.PrintASCII(input, "", color, lines)

	case 4:
		input := os.Args[3]
		substring := os.Args[2]
		colorArray := strings.Split(os.Args[1], "=")
		if len(colorArray)!= 2 {
			fmt.Println(usage)
			return
		}
		if !ascii.IsColorFlag(colorArray[0]){
			fmt.Println(usage)
			return
		}
		color := strings.ToLower(colorArray[1])

		ascii.PrintASCII(input, substring, color, lines)

	default:
		fmt.Println(usage)
	}
}
