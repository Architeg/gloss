package alias

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Architeg/gloss/internal/model"
)

// Block markers in ~/.zshrc (or configured shell file).
const (
	StartMarker = "# >>> gloss aliases >>>"
	EndMarker   = "# <<< gloss aliases <<<"
)

// ManagedAliases returns managed alias entries sorted by command (case-insensitive).
func ManagedAliases(entries []model.Entry) []model.Entry {
	var out []model.Entry
	for _, e := range entries {
		if e.ManagedAlias && e.Type == model.EntryTypeAlias {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Command) < strings.ToLower(out[j].Command)
	})
	return out
}

// RenderManagedBlock builds the gloss-managed alias block including marker lines.
func RenderManagedBlock(entries []model.Entry) (string, error) {
	managed := ManagedAliases(entries)
	lines := make([]string, 0, len(managed))
	for _, e := range managed {
		if err := ValidateAliasName(e.Command); err != nil {
			return "", fmt.Errorf("managed alias %q: %w", e.Command, err)
		}
		target, err := QuoteShellLiteral(e.Target)
		if err != nil {
			return "", fmt.Errorf("managed alias %q: %w", e.Command, err)
		}
		lines = append(lines, fmt.Sprintf("alias %s=%s\n", e.Command, target))
	}

	var b strings.Builder
	b.WriteString(StartMarker)
	b.WriteByte('\n')
	for _, line := range lines {
		b.WriteString(line)
	}
	b.WriteString(EndMarker)
	return b.String(), nil
}

// MergeShellContent replaces an existing marked block or appends the block to the end.
func MergeShellContent(existing string, block string) string {
	block = strings.TrimRight(block, "\n")
	if start := strings.Index(existing, StartMarker); start >= 0 {
		rest := existing[start+len(StartMarker):]
		if end := strings.Index(rest, EndMarker); end >= 0 {
			// Preserve the prefix and suffix byte for byte, including the
			// newline after the end marker. An identical block is a no-op.
			return existing[:start] + block + rest[end+len(EndMarker):]
		}
	}
	if existing == "" {
		return block + "\n"
	}
	if !strings.HasSuffix(existing, "\n") {
		existing += "\n"
	}
	if !strings.HasSuffix(existing, "\n\n") {
		existing += "\n"
	}
	return existing + block + "\n"
}
