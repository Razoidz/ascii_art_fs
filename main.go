package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		printUsage()
	return
	}

	input := os.Args[1]
	banner := "standard"

	if len(os.Args) == 3 {
		banner = os.Args[2]
	}

	// Validate banner
	if banner != "standard" && banner != "shadow" && banner != "thinkertoy" {

	printUsage()
	return
}

	// Read banner file
	filePath := "./" + banner + ".txt"
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Error reading banner file:", err)
		return
	}

	lines := strings.Split(string(data), "\n")
	var builder strings.Builder

	// Handle \n in input
	input = strings.ReplaceAll(input, `\n`, "\n")
	inputLines := strings.Split(input, "\n")

	// Generate ASCII
	for _, inputLine := range inputLines {
		if inputLine == "" {
			builder.WriteString("\n")
			continue
		}

		charLines := make([][]string, len(inputLine))
		maxHeight := 0

		for i, char := range inputLine {
			if char < 32 || char > 126 {
				char = ' '
			}
			cl := GetCharLines(char, lines)
			charLines[i] = cl

			if len(cl) > maxHeight {
				maxHeight = len(cl)
			}
		}

		// Print row-by-row
		for row := 0; row < maxHeight; row++ {
			for _, cl := range charLines {
				if row < len(cl) {
					builder.WriteString(cl[row])
				} else if len(cl) > 0 {
					builder.WriteString(strings.Repeat(" ", len(cl[0])))
				}
			}
			builder.WriteString("\n")
		}
	}

	result := builder.String()

	// Output
	fmt.Print(result)
}

func FetchIndex(char rune) int {
	return 9*(int(char)-32) + 1
}

func GetCharLines(char rune, lines []string) []string {
	start := FetchIndex(char)
	end := start + 8

	if start < 0 || end > len(lines) {
		return []string{}
	}

	return lines[start:end]
}

func printUsage() {
	fmt.Println("Usage: go run . [STRING] [BANNER]")
	fmt.Println("EX: go run . something standard")
}