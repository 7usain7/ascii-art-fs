package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strings"
)

func isASCII(str string) bool {
	for _, char := range str {
		if char > 127 {
			return false
		}
	}
	return true
}

func isBanner(arg string) bool {
	switch arg {
	case "standard", "shadow", "thinkertoy":
		return true
	default:
		return false
	}
}

func parseArguments(args []string) (sentence, substr, color, output, banner string, err error) {
	if len(args) == 0 {
		return "", "", "", "", "", fmt.Errorf("usage: go run . [OPTION] [SUBSTRING] <STRING> [BANNER]")
	}

	fs := flag.NewFlagSet("ascii-art-fs", flag.ContinueOnError)
	var errBuf bytes.Buffer
	fs.SetOutput(&errBuf)

	var colorFlag string
	var outputFlag string
	var bannerFlag string

	fs.StringVar(&colorFlag, "color", "", "color of the text or substring")
	fs.StringVar(&colorFlag, "c", "", "color of the text or substring (short)")

	fs.StringVar(&outputFlag, "output", "", "output text file name (.txt)")
	fs.StringVar(&outputFlag, "o", "", "output text file name (short)")

	fs.StringVar(&bannerFlag, "banner", "", "banner template (standard, shadow, thinkertoy)")
	fs.StringVar(&bannerFlag, "b", "", "banner template (short)")

	if err := fs.Parse(args); err != nil {
		errStr := strings.TrimSpace(errBuf.String())
		if errStr != "" {
			return "", "", "", "", "", fmt.Errorf("%s", errStr)
		}
		return "", "", "", "", "", err
	}

	if outputFlag != "" {
		if !strings.HasSuffix(outputFlag, ".txt") || outputFlag == ".txt" {
			return "", "", "", "", "", fmt.Errorf("invalid file name, must end with .txt")
		}
		output = outputFlag
	}

	color = colorFlag

	if bannerFlag != "" {
		if !isBanner(bannerFlag) {
			return "", "", "", "", "", fmt.Errorf("invalid banner name: %s", bannerFlag)
		}
		banner = bannerFlag
	}

	posArgs := fs.Args()
	if len(posArgs) == 0 {
		return "", "", "", "", "", fmt.Errorf("missing sentence argument")
	}

	switch len(posArgs) {
	case 1:
		sentence = posArgs[0]
		if banner == "" {
			banner = "standard"
		}

	case 2:
		if isBanner(posArgs[1]) {
			sentence = posArgs[0]
			if banner == "" {
				banner = posArgs[1]
			}
		} else {
			substr = posArgs[0]
			sentence = posArgs[1]
			if banner == "" {
				banner = "standard"
			}
		}

	case 3:
		substr = posArgs[0]
		sentence = posArgs[1]
		if !isBanner(posArgs[2]) {
			return "", "", "", "", "", fmt.Errorf("invalid banner name: %s", posArgs[2])
		}
		if banner == "" {
			banner = posArgs[2]
		}

	default:
		return "", "", "", "", "", fmt.Errorf("too many arguments provided")
	}

	if !isASCII(sentence) {
		return "", "", "", "", "", fmt.Errorf("only ASCII characters are accepted")
	}

	return sentence, substr, color, output, banner, nil
}

func main() {
	sentence, substr, color, output, banner, err := parseArguments(os.Args[1:])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if err := processInput(sentence, substr, color, output, banner); err != nil {
		fmt.Println("Error:", err)
	}
}
