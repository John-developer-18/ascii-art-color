package ascii

func indexToColor(a string, b string) []int {

	endSize := len(b)

	var index []int

	var indexToColor []int

	if b == "" {
		for i, _ := range a {
			indexToColor = append(indexToColor, i)
		}
	}

	for i := 0; i <= len(a)-endSize; i++ {
		if a[i:i+endSize] == b {
			index = append(index, i)

		}
	}

	for i := 0; i < len(index); i++ {
		for j := index[i]; j < index[i]+endSize; j++ {
			indexToColor = append(indexToColor, j)
		}
	}

	

	return indexToColor
}
