package ascii

import (
	"fmt"
	"slices"
	"strings"
)

var stepSize int = 9

const (
	Reset = "\033[0m"
	black   = "\033[30m"
	red     = "\033[31m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	blue    = "\033[34m"
	magenta = "\033[35m"
	cyan    = "\033[36m"
	white   = "\033[37m"
	orange  = "\033[38;2;255;165;0m"
	purple = "\033[38;5;127m"
)

var colorMap = map[string]string{
	"black":   black,
	"red":     red,
	"green":   green,
	"yellow":  yellow,
	"blue":    blue,
	"magenta": magenta,
	"cyan":    cyan,
	"white":   white,
	"orange":  orange,
	"purple": purple,
	"":        Reset,
}

func printChar(val [][]string, indexToColor []int, color string) {

	_, ok := colorMap[color]
	if !ok {
		fmt.Println("Color should be black, red, green, yellow, blue, magenta, orange, purple, cyan or white")
		return
	}

	for j := 0; j < stepSize; j++ {

		var sb strings.Builder

		for i := 0; i < len(val); i++ {
			if slices.Contains(indexToColor, i) {
				sb.WriteString(colorMap[color] + val[i][j] + Reset)
			} else {
				sb.WriteString(val[i][j])
			}
		}
		fmt.Println(sb.String())
	}
}
