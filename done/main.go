package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var commandRe = regexp.MustCompile(`^\((hex|bin|up|low|cap)(?:,\s*(\d+))?\)$`)

func hexToDecimal(hexStr string) (int64, error) {
	return strconv.ParseInt(hexStr, 16, 64)
}

func binToDecimal(binStr string) (int64, error) {
	return strconv.ParseInt(binStr, 2, 64)
}

func capWord(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(strings.ToLower(s))
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func toUpper(s string) string {
	return strings.ToUpper(s)
}

func toLower(s string) string {
	return strings.ToLower(s)
}

func isPunctuationRune(r rune) bool {
	return strings.ContainsRune(".,!?;:", r)
}

func isPunctuationToken(s string) bool {
	if s == "" || s == "'" {
		return false
	}
	for _, r := range s {
		if !isPunctuationRune(r) {
			return false
		}
	}
	return true
}

func isCommand(s string) bool {
	return commandRe.MatchString(s)
}

func isWordToken(s string) bool {
	return s != "" && s != "'" && !isPunctuationToken(s) && !isCommand(s)
}

func tokenize(line string) []string {
	var tokens []string
	r := []rune(line)

	for i := 0; i < len(r); {
		if unicode.IsSpace(r[i]) {
			i++
			continue
		}

		if r[i] == '(' {
			j := i + 1
			for j < len(r) && r[j] != ')' {
				j++
			}
			if j < len(r) {
				candidate := string(r[i : j+1])
				if isCommand(candidate) {
					tokens = append(tokens, candidate)
					i = j + 1
					continue
				}
			}
		}

		if r[i] == '\'' {
			tokens = append(tokens, "'")
			i++
			continue
		}

		if isPunctuationRune(r[i]) {
			j := i + 1
			for j < len(r) && isPunctuationRune(r[j]) {
				j++
			}
			tokens = append(tokens, string(r[i:j]))
			i = j
			continue
		}

		j := i + 1
		for j < len(r) && !unicode.IsSpace(r[j]) && r[j] != '\'' && r[j] != '(' && r[j] != ')' && !isPunctuationRune(r[j]) {
			j++
		}
		tokens = append(tokens, string(r[i:j]))
		i = j
	}

	return tokens
}

func parseCommand(token string) (name string, n int, ok bool) {
	match := commandRe.FindStringSubmatch(token)
	if len(match) == 0 {
		return "", 0, false
	}
	name = match[1]
	n = 1
	if match[2] != "" {
		if parsed, err := strconv.Atoi(match[2]); err == nil && parsed > 0 {
			n = parsed
		}
	}
	return name, n, true
}

func applyCaseToPreviousWords(tokens []string, at int, n int, fn func(string) string) {
	for i := at - 1; i >= 0 && n > 0; i-- {
		if isWordToken(tokens[i]) {
			tokens[i] = fn(tokens[i])
			n--
		}
	}
}

func findPreviousWord(tokens []string, at int) int {
	for i := at - 1; i >= 0; i-- {
		if isWordToken(tokens[i]) {
			return i
		}
	}
	return -1
}

func applyCommands(tokens []string) []string {
	for i := 0; i < len(tokens); {
		name, n, ok := parseCommand(tokens[i])
		if !ok {
			i++
			continue
		}

		switch name {
		case "hex":
			if idx := findPreviousWord(tokens, i); idx >= 0 {
				if val, err := hexToDecimal(tokens[idx]); err == nil {
					tokens[idx] = strconv.FormatInt(val, 10)
				}
			}
		case "bin":
			if idx := findPreviousWord(tokens, i); idx >= 0 {
				if val, err := binToDecimal(tokens[idx]); err == nil {
					tokens[idx] = strconv.FormatInt(val, 10)
				}
			}
		case "up":
			applyCaseToPreviousWords(tokens, i, n, toUpper)
		case "low":
			applyCaseToPreviousWords(tokens, i, n, toLower)
		case "cap":
			applyCaseToPreviousWords(tokens, i, n, capWord)
		}

		tokens = append(tokens[:i], tokens[i+1:]...)
	}
	return tokens
}

func article(word string, previous string) string {
	if word == "" {
		if previous == "A" {
			return "An"
		}
		return "an"
	}
	first := unicode.ToLower([]rune(word)[0])
	if strings.ContainsRune("aeiouh", first) {
		if previous == "A" {
			return "An"
		}
		return "an"
	}
	return previous
}

func applyArticleRule(tokens []string) {
	for i := 0; i < len(tokens)-1; i++ {
		if tokens[i] != "a" && tokens[i] != "A" {
			continue
		}
		next := -1
		for j := i + 1; j < len(tokens); j++ {
			if isWordToken(tokens[j]) {
				next = j
				break
			}
		}
		if next == -1 {
			continue
		}
		tokens[i] = article(tokens[next], tokens[i])
	}
}

func render(tokens []string) string {
	var b strings.Builder
	quoteOpen := false
	last := rune(0)

	writeRune := func(r rune) {
		b.WriteRune(r)
		last = r
	}
	writeString := func(s string) {
		b.WriteString(s)
		runes := []rune(s)
		if len(runes) > 0 {
			last = runes[len(runes)-1]
		}
	}

	for _, tk := range tokens {
		switch {
		case tk == "'":
			if !quoteOpen && b.Len() > 0 && last != ' ' && last != '\n' {
				writeRune(' ')
			}
			writeRune('\'')
			quoteOpen = !quoteOpen

		case isPunctuationToken(tk):
			writeString(tk)

		default:
			if b.Len() > 0 && last != ' ' && last != '\n' {
				if !(last == '\'' && quoteOpen) {
					writeRune(' ')
				}
			}
			writeString(tk)
		}
	}

	return strings.TrimSpace(b.String())
}

func processLine(line string) string {
	tokens := tokenize(line)
	tokens = applyCommands(tokens)
	applyArticleRule(tokens)
	return render(tokens)
}

func processSentence(text string) string {
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = processLine(lines[i])
	}
	return strings.Join(lines, "\n")
}

func readFile(filename string) (string, error) {
	content, err := os.ReadFile(filename)
	return string(content), err
}

func writeFile(filename string, data string) error {
	return os.WriteFile(filename, []byte(data), 0o644)
}

func transformText(input string) string {
	return processSentence(input)
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("usage: go run . <input_file> <output_file>")
		os.Exit(1)
	}

	text, err := readFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := writeFile(os.Args[2], processSentence(text)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
