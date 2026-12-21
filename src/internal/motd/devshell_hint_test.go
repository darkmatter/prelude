package motd

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	devshellHintTitle  = "▲ Cached devshell · some features aren't active yet"
	devshellHintAction = "Run nix develop for the full devshell."
)

func TestRenderDevshellHintKeepsHeaderAndShortcutsOnly(t *testing.T) {
	cfg := opaqueCardConfig()
	cfg.Project = "demo"
	cfg.Header.Tagline = "Devshell UI for Nix flakes"
	cfg.Header.Status = []HeaderStatus{{Label: "flake check", Status: "ok"}}
	cfg.Shortcuts = []Shortcut{
		{Alias: "?", Command: "motd"},
		{Alias: "x", Command: "menu"},
		{Alias: "d", Command: "docs"},
	}
	cfg.Description.Text = "SECRET_DESCRIPTION_BODY"
	cfg.Commands = []Command{{Command: "x test", Description: "run tests"}}
	cfg.Env = []EnvItem{{Label: "ENV_TOKEN", Value: "secret-val"}}
	cfg.Links = []Link{{Label: "Project Docs", URL: "https://example.com"}}
	cfg.Width = 80
	cfg.Align = "center"

	plain := ansi.Strip(Render(RenderInput{
		Config:         cfg,
		Cache:          Cache{},
		TerminalWidth:  100,
		TerminalHeight: 40,
		DevshellHint:   true,
	}))

	for _, want := range []string{
		"demo",
		"Devshell UI for Nix flakes",
		"[x] menu",
		"[d] docs",
		"▲ Cached devshell",
		"some features aren't active yet",
		"Run nix develop for the full devshell.",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("cached-devshell MOTD missing %q:\n%s", want, plain)
		}
	}

	for _, forbidden := range []string{
		"SECRET_DESCRIPTION_BODY",
		"run tests",
		"ENV_TOKEN",
		"flake check",
		"Project Docs",
	} {
		if strings.Contains(plain, forbidden) {
			t.Fatalf("cached-devshell MOTD should omit %q:\n%s", forbidden, plain)
		}
	}
}

func TestRenderDevshellHintUsesCardGeometry(t *testing.T) {
	cases := []struct {
		name       string
		width      int
		align      string
		border     bool
		wantCard   int
		wantOffset int
	}{
		{name: "narrow left", width: 30, align: "left", wantCard: 23, wantOffset: 4},
		{name: "wide centered bordered", width: 120, align: "center", border: true, wantCard: 64, wantOffset: 28},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := opaqueCardConfig()
			cfg.Project = "demo"
			cfg.Description.Text = "CARD"
			cfg.Width = 0
			cfg.MaxWidth = 64
			cfg.Align = tc.align
			cfg.Border = tc.border
			cfg.Margin = Spacing{Top: 1, Bottom: 1, Left: 4, Right: 3}
			cfg.Padding = Spacing{Left: 2, Right: 2}
			model := Resolve(cfg, Cache{}, tc.width, 40, time.Now())
			if model.CardWidth != tc.wantCard || model.HorizontalOffset != tc.wantOffset {
				t.Fatalf("resolved card geometry = (%d, %d), want (%d, %d)", model.CardWidth, model.HorizontalOffset, tc.wantCard, tc.wantOffset)
			}

			output := Render(RenderInput{
				Config:         cfg,
				Cache:          Cache{},
				TerminalWidth:  tc.width,
				TerminalHeight: 40,
				DevshellHint:   true,
			})
			hintRows := renderedDevshellHintBoxRows(t, output)
			expectedBoxWidth := model.ContentWidth
			if tc.border {
				expectedBoxWidth = max(model.ContentWidth-2, 1)
			}

			var innerText []string
			for i, row := range hintRows {
				plain := ansi.Strip(row)
				if lipgloss.Width(row) > tc.width {
					t.Fatalf("notice row %d exceeds terminal width %d: %q", i, tc.width, plain)
				}
				segment := extractNoticeBoxSegment(plain, tc.border)
				if got := lipgloss.Width(segment); got != expectedBoxWidth {
					t.Fatalf("notice box row %d width = %d, want %d: %q", i, got, expectedBoxWidth, plain)
				}
				if i > 0 && i < len(hintRows)-1 {
					inner := strings.TrimPrefix(segment, "│")
					inner = strings.TrimSuffix(inner, "│")
					innerText = append(innerText, strings.TrimSpace(inner))
				}
			}

			got := strings.Join(strings.Fields(strings.Join(innerText, " ")), " ")
			want := devshellHintTitle + " " + devshellHintAction
			if got != want {
				t.Fatalf("wrapped notice lost or changed text:\ngot  %q\nwant %q", got, want)
			}
		})
	}
}

func TestRenderDevshellHintStyling(t *testing.T) {
	t.Run("transparent card keeps transparent notice box", func(t *testing.T) {
		cfg := opaqueCardConfig()
		cfg.Background = ""
		cfg.Project = "demo"
		cfg.Width = 80
		cfg.Align = "center"
		output := Render(RenderInput{
			Config:         cfg,
			Cache:          Cache{},
			TerminalWidth:  100,
			TerminalHeight: 40,
			DevshellHint:   true,
		})
		rows := renderedDevshellHintBoxRows(t, output)
		if len(rows) != 4 {
			t.Fatalf("wide notice box has %d rows, want 4:\n%s", len(rows), ansi.Strip(output))
		}
		for i, row := range rows {
			if strings.Contains(row, "48;") {
				t.Fatalf("transparent notice box row %d painted a background: %q", i, row)
			}
		}
		accentBold := lipgloss.NewStyle().
			Foreground(lipgloss.Color(cfg.Palette.Accent.String())).
			Bold(true).
			Inline(true).
			Render("nix develop")
		if !strings.Contains(rows[2], accentBold) {
			t.Fatalf("command row does not render bold accented `nix develop`:\ngot  %q\nwant substring %q", rows[2], accentBold)
		}
	})

	t.Run("opaque card inherits card background without separate fill", func(t *testing.T) {
		cfg := opaqueCardConfig()
		cfg.Project = "demo"
		cfg.Width = 80
		cfg.Border = true
		cfg.Align = "center"
		output := Render(RenderInput{
			Config:         cfg,
			Cache:          Cache{},
			TerminalWidth:  100,
			TerminalHeight: 40,
			DevshellHint:   true,
		})
		rows := renderedDevshellHintBoxRows(t, output)
		if !strings.Contains(rows[1], "48;2;17;34;51") {
			t.Fatalf("opaque card notice did not inherit card background: %q", rows[1])
		}
	})
}

func TestRenderDevshellHintIsOptIn(t *testing.T) {
	cfg := opaqueCardConfig()
	cfg.Description.Text = "CARD"
	input := RenderInput{Config: cfg, Cache: Cache{}, TerminalWidth: 80, TerminalHeight: 24}
	withoutHint := Render(input)
	plain := ansi.Strip(withoutHint)
	if !strings.Contains(plain, "CARD") {
		t.Fatalf("default Render lost the card: %q", plain)
	}
	if strings.Contains(plain, "Cached devshell") || strings.Contains(plain, "nix develop") {
		t.Fatalf("default Render included a loader notice: %q", plain)
	}

	input.DevshellHint = true
	renderedDevshellHintBoxRows(t, Render(input))
	input.DevshellHint = false
	if got := Render(input); got != withoutHint {
		t.Fatalf("explicitly disabled notice changed the default render:\ngot  %q\nwant %q", got, withoutHint)
	}
}

func TestRenderDevshellHintAppendStyle(t *testing.T) {
	cfg := opaqueCardConfig()
	cfg.Project = "demo"
	cfg.Header.Status = []HeaderStatus{{Label: "flake check", Status: "ok"}}
	cfg.Description.Text = "FULL_MOTD_DESCRIPTION"
	cfg.Commands = []Command{{Command: "x test", Description: "run tests"}}
	cfg.DevShellHint = DevShellHintConfig{Enable: true, Style: "append"}
	cfg.Width = 80
	cfg.Border = true
	cfg.Align = "center"

	baseline := Render(RenderInput{
		Config:         cfg,
		Cache:          Cache{},
		TerminalWidth:  100,
		TerminalHeight: 40,
	})
	output := Render(RenderInput{
		Config:         cfg,
		Cache:          Cache{},
		TerminalWidth:  100,
		TerminalHeight: 40,
		DevshellHint:   true,
	})
	plain := ansi.Strip(output)

	for _, want := range []string{
		"FULL_MOTD_DESCRIPTION",
		"run tests",
		"flake check",
		"▲ Cached devshell",
		"Run nix develop for the full devshell.",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("append-style cached-devshell MOTD missing %q:\n%s", want, plain)
		}
	}

	baseRows := strings.Split(ansi.Strip(baseline), "\n")
	outRows := strings.Split(plain, "\n")
	lastCard := len(baseRows) - max(cfg.Margin.Bottom, 0) - 2
	if got := strings.Join(outRows[:lastCard+1], "\n"); got != strings.Join(baseRows[:lastCard+1], "\n") {
		t.Fatalf("append-style notice altered the card above it:\n%s", plain)
	}

	boxRows := renderedDevshellHintBoxRows(t, output)
	for i, row := range boxRows {
		if strings.Contains(row, "48;") {
			t.Fatalf("appended notice box row %d extended the opaque card background: %q", i, row)
		}
	}
}

func TestShouldShowDevshellHint(t *testing.T) {
	env := func(vals map[string]string) func(string) string {
		return func(key string) string { return vals[key] }
	}
	enabled := Config{DevShellHint: DevShellHintConfig{Enable: true, Style: "replace"}}
	disabled := Config{DevShellHint: DevShellHintConfig{Enable: false, Style: "replace"}}

	if shouldShowDevshellHint(enabled, env(map[string]string{})) {
		t.Fatal("expected false without DIRENV_IN_ENVRC")
	}
	if !shouldShowDevshellHint(enabled, env(map[string]string{"DIRENV_IN_ENVRC": "1"})) {
		t.Fatal("expected true with enable=true and DIRENV_IN_ENVRC=1")
	}
	if shouldShowDevshellHint(enabled, env(map[string]string{"DIRENV_IN_ENVRC": "1", "PRELUDE_WORKSPACE_ACTIVE": "1"})) {
		t.Fatal("expected false inside an active workspace")
	}
	if shouldShowDevshellHint(disabled, env(map[string]string{"DIRENV_IN_ENVRC": "1"})) {
		t.Fatal("expected false when devShellHint.enable is false")
	}
}

func renderedDevshellHintBoxRows(t *testing.T, output string) []string {
	t.Helper()
	rows := strings.Split(output, "\n")
	for i, row := range rows {
		if !strings.Contains(ansi.Strip(row), "▲") {
			continue
		}
		top := i
		for top > 0 && !strings.Contains(ansi.Strip(rows[top]), "╭") {
			top--
		}
		bottom := i
		for bottom < len(rows)-1 && !strings.Contains(ansi.Strip(rows[bottom]), "╰") {
			bottom++
		}
		if !strings.Contains(ansi.Strip(rows[top]), "╭") || !strings.Contains(ansi.Strip(rows[bottom]), "╰") {
			t.Fatalf("cached-devshell notice is not framed in a rounded box:\n%s", ansi.Strip(output))
		}
		return rows[top : bottom+1]
	}
	t.Fatalf("render has no cached-devshell notice:\n%s", ansi.Strip(output))
	return nil
}

func extractNoticeBoxSegment(plain string, outerBorder bool) string {
	trimmed := strings.TrimSpace(plain)
	if outerBorder {
		trimmed = strings.TrimPrefix(trimmed, "│")
		trimmed = strings.TrimSuffix(trimmed, "│")
		trimmed = strings.TrimSpace(trimmed)
	}
	return trimmed
}
