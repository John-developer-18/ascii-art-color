package ascii

func LinesProcessing(lines []string) [][]string {
	var store [][]string

	for i := 0; i < len(lines); i += 9 {
		end := i + 9

		if end > len(lines) {
			end = len(lines)
		}

		store = append(store, lines[i:end])
	}
	return store
}