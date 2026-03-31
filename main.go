package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

func main() {
	mainstring()
}

func mainstring() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nSENTINEL STRING TRANSFORMER")
		fmt.Println("────────────────────────────")

		fmt.Print("Enter text: ")
		input, _ := reader.ReadString('\n')
		text := strings.TrimSpace(input)

		if text == "" {
			fmt.Println("No text provided")
			continue
		}

		fmt.Println("\nChoose Transformation:")
		fmt.Println("1 → UPPER")
		fmt.Println("2 → LOWER")
		fmt.Println("3 → CAP")
		fmt.Println("4 → TITLE")
		fmt.Println("5 → SNAKE")
		fmt.Println("6 → REVERSE")
		fmt.Println("7 → EXIT")

		fmt.Print("> ")
		var choice string
		fmt.Scanln(&choice)

		switch choice {

		case "1":
			fmt.Println("→", strings.ToUpper(text))

		case "2":
			fmt.Println("→", strings.ToLower(text))

		case "3":
			fmt.Println("→", capWords(text))

		case "4":
			fmt.Println("→", titleCase(text))

		case "5":
			fmt.Println("→", snakeCase(text))

		case "6":
			fmt.Println("→", reverseEachWord(text))

		case "7":
			fmt.Println("Goodbye Agent.")
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}

func capWords(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(string(w[0])) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}

func titleCase(s string) string {
	small := map[string]bool{
		"a": true, "an": true, "the": true, "and": true, "but": true,
		"or": true, "for": true, "nor": true, "on": true, "at": true,
		"to": true, "by": true, "in": true, "of": true, "up": true,
		"as": true, "is": true, "it": true,
	}

	words := strings.Fields(strings.ToLower(s))

	for i, w := range words {
		if i == 0 || !small[w] {
			if len(w) > 0 {
				words[i] = strings.ToUpper(string(w[0])) + w[1:]
			}
		}
	}

	return strings.Join(words, " ")
}

func snakeCase(s string) string {
	var result []rune

	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			result = append(result, r)
		} else if unicode.IsSpace(r) {
			result = append(result, '_')
		}
	}

	return strings.Join(strings.FieldsFunc(string(result), func(r rune) bool {
		return r == '_'
	}), "_")
}

func reverseEachWord(s string) string {
	var result []rune
	word := []rune{}

	flush := func() {
		for i := len(word) - 1; i >= 0; i-- {
			result = append(result, word[i])
		}
		word = []rune{}
	}

	for _, r := range s {
		if unicode.IsSpace(r) {
			flush()
			result = append(result, r)
		} else {
			word = append(word, r)
		}
	}

	flush()
	return string(result)
}
