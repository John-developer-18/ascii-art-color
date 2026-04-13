# ASCII-Art-Color Generator

A **Go-based command-line tool** that converts text strings into ASCII art using a template font file. It supports multiple lines, special characters, and specifically processes the `standard.txt` banner format. It can also colorize parts of your text in the terminal.

---

## Project Structure

* `main.go` – Core logic for reading input, processing, and rendering ASCII art.
* `ascii/` – Helper functions for character processing, coloring, and input parsing.
* `standard.txt` – Font file where each printable ASCII character is represented in 9 lines.
* `main_test.go` – Unit tests for input parsing, line processing, and ASCII indexing.
* `go.mod` – Go module file with dependencies and Go version.

---

## Features

* **Multi-line Input** – Supports literal `\n` sequences to print ASCII art on multiple lines.
* **Substring Coloring** – Highlight any part of the text in colors: `black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, or `white`.
* **Full ASCII Support** – Handles all printable ASCII characters from space (` `) to tilde (`~`).
* **Standard 9-line Font** – Each character in `standard.txt` is 9 lines tall for consistent output.
* **Error Handling** – Gracefully handles missing files, invalid colors, or empty input.

---

## Installation

1. Clone this repository or navigate to your project folder:

   ```bash
   git clone <repo-url>
   cd ASCII-Art-Color-Generator
   ```
2. Build the project:

   ```bash
   go build -o ascii-art
   ```

---

## Usage

### Basic ASCII Conversion

```bash
go run . "Hello World"
```

### Colored Substring

```bash
go run . --color=red World "Hello World"
```

* `--color=<color>` – Choose a color (`black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, `white`)
* `<substring>` – Part of the text to color
* `"string"` – Full input string

### Multi-line Example

```bash
go run . "Hello\nGoLang"
```

Prints ASCII art across multiple lines.

---

## Functions Overview

### `ascii.LinesProcessing(lines []string) [][]string`

Chunks the font file into 9-line blocks for each character.

### `ascii.parseInput(input string) []string`

Splits input on literal `\n` and trims leading spaces.

### `ascii.indexToColor(input string, substring string) []int`

Returns indices of characters that should be colored.

### `ascii.PrintASCII(input, substring, color string, lines []string)`

Prints the ASCII art, coloring specified substrings.

### `ascii.ReadFont(filename string) ([]string, error)`

Reads the font file and returns lines as a string slice.

---

## Testing

Run unit tests to verify functionality:

```bash
go test -v
```

Tests include:

* Splitting font lines into character blocks
* Parsing input with `\n`
* Calculating ASCII indices

---

## Example

```bash
go run . --color=blue GoLang "Hello GoLang"
```

**Output:**
ASCII art of `"Hello GoLang"` with `"GoLang"` displayed in blue.

---