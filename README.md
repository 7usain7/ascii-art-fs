# ASCII Art Generator (`ascii-art-fs`)

A fast and flexible command-line tool written in Go that generates ASCII art representations of text using customizable banner fonts (`standard`, `shadow`, and `thinkertoy`). Features support for multi-line inputs, terminal color highlighting, and exporting results directly to text files.

---

## Features

- **Multiple Banner Styles**: Choice between `standard`, `shadow`, and `thinkertoy` font models (via `-banner` / `-b` flag or positional argument).
- **In-Memory Caching**: $O(1)$ character lookup performance by loading font templates once on startup.
- **Color Customization**: Full support for terminal coloring with ANSI escape codes (`--color=<color>` or `-c <color>`), with support for whole-string or target substring coloring.
- **File Export**: Output ASCII art straight to a text file using `--output=<filename.txt>` or `-o <filename.txt>`.
- **Multi-Line Handling**: Render multi-line text by passing `\n` line breaks in input strings.

---

## Installation & Usage

### Prerequisites

- [Go](https://golang.org/doc/install) 1.22+ installed.

### Basic Syntax

```bash
go run . [OPTION] [SUBSTRING] <STRING> [BANNER]
```

---

## Command-Line Options

| Long Flag             | Short Flag      | Description                                              | Example         |
| :-------------------- | :-------------- | :------------------------------------------------------- | :-------------- |
| `--banner=<style>`    | `-b <style>`    | Specify banner font (`standard`, `shadow`, `thinkertoy`) | `-b shadow`     |
| `--color=<color>`     | `-c <color>`    | Color the text or target substring                       | `-c red`        |
| `--output=<file.txt>` | `-o <file.txt>` | Export generated ASCII art to specified `.txt` file      | `-o result.txt` |

---

## Examples

### 1. Basic Usage (Default `standard` banner)

```bash
go run . "Hello World"
```

### 2. Using Banner Flags or Positional Arguments

```bash
# Using the -b / --banner flag
go run . -b shadow "Hello World"
go run . --banner=thinkertoy "Hello World"

# Using positional banner argument
go run . "Hello World" shadow
```

### 3. Multi-Line Text

```bash
go run . "Hello\nWorld"
```

### 4. Terminal Coloring

```bash
# Color the entire sentence red
go run . -c red "Hello World"

# Color only a specific substring ("World") in green
go run . --color=green "World" "Hello World"
```

### 5. Saving to File

```bash
go run . -o banner.txt "Hello World" -b shadow
```

---

## Banner Models

Font templates are stored under the `models/` directory:

- `models/standard.txt` - Standard block banner style.
- `models/shadow.txt` - Shadowed 3D banner style.
- `models/thinkertoy.txt` - Minimalist wireframe banner style.

---

## Project Structure

```
ascii-art-fs/
├── main.go              # Argument parsing and CLI entrypoint
├── input_processing.go  # Banner loading, rendering, and file IO logic
├── models/              # ASCII font banner templates
│   ├── standard.txt
│   ├── shadow.txt
│   └── thinkertoy.txt
├── go.mod               # Go module definition
└── README.md            # Project documentation
```

## License

This project is proprietary. The code is publicly visible for portfolio and viewing purposes only. No unauthorized copying, modification, or distribution is permitted. See LICENSE for details.
