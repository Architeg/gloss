package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Architeg/gloss/internal/model"
	"github.com/Architeg/gloss/internal/scan"
)

func TestHyphenatedAliasWorkflowsStaySeparate(t *testing.T) {
	ctx := context.Background()
	const name = "main-route"

	t.Run("Aliases Add, preview and sync", func(t *testing.T) {
		repo := newMessageTestRepo(t)
		shell := filepath.Join(t.TempDir(), "rc")
		m := New(Options{Repo: repo, Config: &model.Config{ShellFile: shell}}).(*Model)
		m.screen, m.aliasPhase = ScreenAliases, aliasPhaseMenu
		m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m.aliasForm.nameTI.SetValue(name)
		m.aliasForm.targetTI.SetValue(`printf "%s" 'ready'`)
		_, save := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
		if save == nil {
			t.Fatalf("Aliases Add did not save: %q", m.errBanner)
		}
		m.Update(save())
		entries, err := repo.GetAllEntries(ctx)
		if err != nil || len(entries) != 1 || entries[0].Command != name || !entries[0].ManagedAlias {
			t.Fatalf("stored aliases = %+v, %v", entries, err)
		}
		m.allEntries, m.aliasPhase = entries, aliasPhasePreview
		want := `alias main-route='printf "%s" '\''ready'\'''`
		if view := m.View(); !strings.Contains(view, want) {
			t.Fatalf("preview missing %q in %q", want, view)
		}
		m.aliasPhase, m.aliasMenuCursor = aliasPhaseMenu, 3
		_, sync := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if sync == nil {
			t.Fatal("Aliases Sync did not start")
		}
		m.Update(sync())
		got, err := os.ReadFile(shell)
		if err != nil || !strings.Contains(string(got), want+"\n") {
			t.Fatalf("shell file = %q, %v; want line %q", got, err, want)
		}
	})

	t.Run("Commands Add", func(t *testing.T) {
		repo := newMessageTestRepo(t)
		m := New(Options{Repo: repo}).(*Model)
		m.form.prepareAdd()
		m.form.cmdTI.SetValue(name)
		entry, err := m.entryFromForm()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.CreateEntry(ctx, entry); err != nil {
			t.Fatal(err)
		}
		got, err := repo.GetEntryByCommand(ctx, name)
		if err != nil || got.Command != name || got.ManagedAlias || got.Type != model.EntryTypeManual {
			t.Fatalf("stored command = %+v, %v", got, err)
		}
	})

	t.Run("Scan import", func(t *testing.T) {
		repo := newMessageTestRepo(t)
		home := t.TempDir()
		t.Setenv("HOME", home)
		file := filepath.Join(home, "fixture.rc")
		content := `alias main-route='echo #literal' # comment
alias show-ports="printf \"%s\" \"\$HOME\"" # comment
alias single='printf "%s" '\''ready'\'''
`
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		result, err := scan.Run(&model.Config{ScanPaths: []string{file}}, nil)
		if err != nil || len(result.Suggestions) != 3 {
			t.Fatalf("Scan = %+v, %v", result, err)
		}
		msg := importScanCmd(repo, result.Suggestions)()
		if imported, ok := msg.(importScanMsg); !ok || imported.err != nil || imported.imported != 3 {
			t.Fatalf("import = %#v", msg)
		}
		for name, want := range map[string]string{
			name: "echo #literal", "show-ports": `printf "%s" "$HOME"`, "single": `printf "%s" 'ready'`,
		} {
			got, err := repo.GetEntryByCommand(ctx, name)
			if err != nil || got.Command != name || got.Target != want || got.ManagedAlias || got.Type != model.EntryTypeAlias {
				t.Fatalf("imported %s = %+v, %v; want target %q", name, got, err, want)
			}
		}
		managed, err := repo.GetManagedAliases(ctx)
		if err != nil || len(managed) != 0 {
			t.Fatalf("managed aliases after Scan = %+v, %v", managed, err)
		}
	})
}
