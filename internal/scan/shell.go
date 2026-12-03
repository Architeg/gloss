package scan

import (
	"bufio"
	"bytes"
	"os"
	"regexp"
	"strings"

	"github.com/Architeg/gloss/internal/model"
)

var (
	reFuncParen = regexp.MustCompile(`^\s*function\s+([a-zA-Z_][a-zA-Z0-9_:-]*)\s*\(\s*\)\s*\{`)
	reFuncBrace = regexp.MustCompile(`^\s*function\s+([a-zA-Z_][a-zA-Z0-9_:-]*)\s*\{`)
	reNamedFn   = regexp.MustCompile(`^\s*([a-zA-Z_][a-zA-Z0-9_:-]*)\s*\(\s*\)\s*\{`)
)

// ParseShellFile reads path and extracts alias and simple function suggestions.
func ParseShellFile(path string) ([]model.ScanSuggestion, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseShellBytes(path, data), nil
}

func parseShellBytes(sourcePath string, data []byte) []model.ScanSuggestion {
	var out []model.ScanSuggestion
	sc := bufio.NewScanner(bytes.NewReader(data))
	// Allow long lines in odd configs.
	const max = 1024 * 1024
	buf := make([]byte, max)
	sc.Buffer(buf, max)

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if s, ok := parseAliasLine(sourcePath, line); ok {
			out = append(out, s)
			continue
		}
		if s, ok := parseFunctionLine(sourcePath, line); ok {
			out = append(out, s)
		}
	}
	return out
}

func parseAliasLine(sourcePath, line string) (model.ScanSuggestion, bool) {
	rest, found := strings.CutPrefix(line, "alias")
	if !found || len(rest) == 0 || !isShellBlank(rest[0]) {
		return model.ScanSuggestion{}, false
	}
	rest = strings.TrimLeft(rest, " \t")
	// Preserve Scan's support for definitions with leading flags, e.g. Zsh -g.
	for strings.HasPrefix(rest, "-") {
		i := strings.IndexAny(rest, " \t")
		if i < 0 {
			return model.ScanSuggestion{}, false
		}
		rest = strings.TrimLeft(rest[i:], " \t")
	}
	if strings.HasPrefix(rest, "#") {
		return model.ScanSuggestion{}, false
	}
	word, tail, ok := readStaticShellWord(rest)
	if !ok {
		return model.ScanSuggestion{}, false
	}
	// A comment can only begin at a token boundary. A '#' within the
	// assignment word (including immediately after text) is literal.
	if tail = strings.TrimLeft(tail, " \t"); tail != "" && !strings.HasPrefix(tail, "#") {
		return model.ScanSuggestion{}, false
	}
	name, val, assigned := strings.Cut(word, "=")
	if !assigned || name == "" || strings.ContainsAny(name, " \t\r\n") {
		return model.ScanSuggestion{}, false
	}
	return model.ScanSuggestion{
		Command:  name,
		Type:     model.EntryTypeAlias,
		Source:   sourcePath,
		Target:   val,
		Selected: true,
	}, true
}

func parseFunctionLine(sourcePath, line string) (model.ScanSuggestion, bool) {
	var name string
	switch {
	case reFuncParen.MatchString(line):
		name = reFuncParen.FindStringSubmatch(line)[1]
	case reFuncBrace.MatchString(line):
		name = reFuncBrace.FindStringSubmatch(line)[1]
	case reNamedFn.MatchString(line):
		name = reNamedFn.FindStringSubmatch(line)[1]
	default:
		return model.ScanSuggestion{}, false
	}
	return model.ScanSuggestion{
		Command:  name,
		Type:     model.EntryTypeFunction,
		Source:   sourcePath,
		Target:   "shell function",
		Selected: true,
	}, true
}

func isShellBlank(c byte) bool {
	return c == ' ' || c == '\t'
}

// readStaticShellWord removes ordinary shell quoting from one word. It never
// evaluates expansions, and rejects syntax outside its single-line subset.
func readStaticShellWord(s string) (word, tail string, ok bool) {
	var b strings.Builder
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch quote {
		case '\'':
			if c == quote {
				quote = 0
			} else {
				b.WriteByte(c)
			}
		case '"':
			if c == quote {
				quote = 0
				continue
			}
			if c == '\\' && i+1 < len(s) && strings.ContainsRune("\"\\$`", rune(s[i+1])) {
				i++
				c = s[i]
			}
			b.WriteByte(c)
		default:
			switch c {
			case ' ', '\t':
				return b.String(), s[i:], true
			case '\'', '"':
				quote = c
			case '\\':
				if i+1 == len(s) {
					return "", "", false
				}
				i++
				b.WriteByte(s[i])
			case ';', '|', '&', '<', '>', '(', ')':
				return "", "", false
			case '$':
				// ANSI-C and locale quoting are not ordinary quoted words.
				if i+1 < len(s) && (s[i+1] == '\'' || s[i+1] == '"') {
					return "", "", false
				}
				b.WriteByte(c)
			default:
				b.WriteByte(c)
			}
		}
	}
	return b.String(), "", quote == 0
}
