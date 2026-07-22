package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const (
	asciiStart      = 32
	asciiEnd        = 126
	linesPerChar    = 8
	linesInBlock    = 9
	resetColor      = "\033[0m"
	defaultBanner   = "standard"
	bannerExtension = ".txt"
)

type Banner map[rune][linesPerChar]string

func loadBanner(bannerName string) (Banner, error) {
	if bannerName == "" {
		bannerName = defaultBanner
	}

	filePath := "models/" + bannerName + bannerExtension
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open banner file: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan banner file: %w", err)
	}

	banner := make(Banner)
	for char := rune(asciiStart); char <= asciiEnd; char++ {
		charIdx := int(char - asciiStart)
		startLine := charIdx*linesInBlock + 1
		if startLine+linesPerChar > len(lines) {
			break
		}

		var charLines [linesPerChar]string
		for i := 0; i < linesPerChar; i++ {
			charLines[i] = lines[startLine+i]
		}
		banner[char] = charLines
	}

	return banner, nil
}

func processInput(str, substr, colorArg, output, bannerName string) error {
	banner, err := loadBanner(bannerName)
	if err != nil {
		return err
	}

	lines := strings.Split(str, "\\n")

	if output != "" {
		if err := writeToFile(lines, banner, output); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
	} else {
		printASCIIArt(lines, banner, substr, colorArg)
	}

	return nil
}

// getSubstringIndexes returns a map of character indices in str that match occurrences of substr.
func getSubstringIndexes(str string, substr string) map[int]bool {
	indexes := make(map[int]bool)
	if substr == "" {
		return indexes
	}

	subLen := len(substr)
	start := 0

	for start <= len(str)-subLen {
		idx := strings.Index(str[start:], substr)
		if idx == -1 {
			break
		}
		actualIdx := start + idx
		for i := range subLen {
			indexes[actualIdx+i] = true
		}
		start = actualIdx + 1
	}

	return indexes
}

// getColorCode returns ANSI escape sequences based on color parameter.
func getColorCode(colorArg string) string {
	if colorArg == "" {
		return ""
	}

	color := strings.TrimPrefix(strings.ToLower(colorArg), "--color=")

	switch color {
	case "red":
		return "\033[31m"
	case "green":
		return "\033[32m"
	case "yellow":
		return "\033[33m"
	case "blue":
		return "\033[34m"
	case "magenta", "magneta":
		return "\033[35m"
	case "cyan":
		return "\033[36m"
	case "gray", "grey":
		return "\033[37m"
	case "orange":
		return "\033[38;5;208m"
	case "white":
		return "\033[97m"
	default:
		return ""
	}
}

// printASCIIArt prints ASCII art output to the terminal with optional ANSI coloring.
func printASCIIArt(lines []string, banner Banner, substr, colorArg string) {
	color := getColorCode(colorArg)
	allColored := (substr == "" && color != "")

	allEmpty := true
	for _, line := range lines {
		if line != "" {
			allEmpty = false
			break
		}
	}

	if allEmpty {
		for i := 0; i < len(lines)-1; i++ {
			fmt.Println()
		}
		return
	}

	for _, line := range lines {
		if line == "" {
			fmt.Println()
			continue
		}

		indexes := getSubstringIndexes(line, substr)

		for row := 0; row < linesPerChar; row++ {
			for idx, char := range line {
				charArt, exists := banner[char]
				if !exists {
					charArt = banner['?']
				}
				artLine := charArt[row]

				if color != "" && (allColored || indexes[idx]) {
					fmt.Print(color + artLine + resetColor)
				} else {
					fmt.Print(artLine)
				}
			}
			fmt.Println()
		}
	}
}

// writeToFile writes generated ASCII art directly into an output text file.
func writeToFile(lines []string, banner Banner, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	allEmpty := true
	for _, line := range lines {
		if line != "" {
			allEmpty = false
			break
		}
	}

	if allEmpty {
		for i := 0; i < len(lines)-1; i++ {
			if _, err := writer.WriteString("\n"); err != nil {
				return err
			}
		}
		return writer.Flush()
	}

	for _, line := range lines {
		if line == "" {
			if _, err := writer.WriteString("\n"); err != nil {
				return err
			}
			continue
		}

		for row := 0; row < linesPerChar; row++ {
			for _, char := range line {
				charArt, exists := banner[char]
				if !exists {
					charArt = banner['?']
				}
				if _, err := writer.WriteString(charArt[row]); err != nil {
					return err
				}
			}
			if _, err := writer.WriteString("\n"); err != nil {
				return err
			}
		}
	}

	if err := writer.Flush(); err != nil {
		return err
	}

	fmt.Println("Text written successfully!")
	return nil
}
