package scan

import (
	"testing"

	"github.com/Architeg/gloss/internal/model"
)

func TestParseStaticAliasDefinitions(t *testing.T) {
	tests := []struct{ line, name, target string }{
		{`alias main-route='ip route show table main' # route table`, "main-route", "ip route show table main"},
		{`alias hash='echo #literal'`, "hash", "echo #literal"},
		{`alias show-ports='printf "%s\n" "#port"'`, "show-ports", `printf "%s\n" "#port"`},
		{`alias single='printf "%s" '\''it works'\'''`, "single", `printf "%s" 'it works'`},
		{`alias double="printf \"%s\" \"\$HOME\"" # comment`, "double", `printf "%s" "$HOME"`},
		{`alias escaped=echo\ one\#two`, "escaped", "echo one#two"},
		{`alias mixed='echo 'foo#bar`, "mixed", "echo foo#bar"},
		{`alias blank=''`, "blank", ""},
		{`alias raw=echo#suffix`, "raw", "echo#suffix"},
		{`alias -g zsh-only='| grep' # global alias`, "zsh-only", "| grep"},
		{`alias 'quoted-name=printf "hello"'`, "quoted-name", `printf "hello"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parseShellBytes("fixture", []byte(tc.line))
			if len(got) != 1 || got[0].Command != tc.name || got[0].Target != tc.target ||
				got[0].Type != model.EntryTypeAlias || got[0].Source != "fixture" || !got[0].Selected {
				t.Fatalf("parsed %+v; want %q = %q", got, tc.name, tc.target)
			}
			entry := SuggestionToEntry(got[0])
			if entry.ManagedAlias || entry.Command != tc.name || entry.Target != tc.target {
				t.Fatalf("import mapped %+v", entry)
			}
		})
	}
}

func TestParseShellSkipsNonAliasAndIncompleteWords(t *testing.T) {
	got := parseShellBytes("fixture", []byte("aliases name=bad\nalias incomplete='unterminated\nkeep_fn() { true; }\n"))
	if len(got) != 1 || got[0].Command != "keep_fn" || got[0].Type != model.EntryTypeFunction {
		t.Fatalf("parsed %+v; want only keep_fn", got)
	}
}
