package main

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/vt"
)

// SendMouse consults the outer emulator's actual tracking modes. Injecting
// SGR bytes directly would miss a workspace that never requested the wheel.
func testWheelScrollback(t *testing.T, s *smokeOuterPTY) {
	t.Helper()
	wheel := func(button vt.MouseButton) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.emulator.SendMouse(vt.MouseWheel{X: 2, Y: 2, Button: button})
	}
	s.await("Bash prompt", func(f smokeFrame) bool { return f.hasInput("prelude $", "") })
	s.send("printf 'row-%03d\\n' {1..100}\r")
	s.await("output taller than the terminal", func(f smokeFrame) bool {
		return f.hasLine("row-100") && f.hasInput("prelude $", "")
	})
	s.send("echo draft")
	live := s.await("parked draft", func(f smokeFrame) bool { return f.hasInput("prelude $", "echo draft") })
	scrollUp := func() {
		wheel(vt.MouseWheelUp)
		s.await("earlier output above the fixed footer", func(f smokeFrame) bool {
			return f.rows[0] < live.rows[0] && strings.HasPrefix(f.rows[0], "row-") &&
				!f.hasLine("row-100") && f.footer() == live.footer()
		})
	}
	scrollUp()
	wheel(vt.MouseWheelDown)
	s.await("live output and unchanged draft", func(f smokeFrame) bool {
		return f.hasLine("row-100") && f.hasInput("prelude $", "echo draft")
	})
	scrollUp()
	s.send("1")
	s.await("typing returns to the draft", func(f smokeFrame) bool { return f.hasInput("prelude $", "echo draft1") })
	scrollUp()
	s.send("\x1b[200~-paste\x1b[201~")
	s.await("paste returns to the draft", func(f smokeFrame) bool { return f.hasInput("prelude $", "echo draft1-paste") })
	s.send("\r")
	s.await("paste and submit from history", func(f smokeFrame) bool { return f.hasLine("draft1-paste") })
	s.send("exit\r")
	s.expectExit(0)
}

func TestWheelTargetsVisibleSurfaceWithoutChangingFocus(t *testing.T) {
	frontendTools(t)
	h := newSpikeTestHost(t)
	h.Update(tea.PasteMsg{Content: `printf 'line-%02d\n' {1..30}`})
	spikeKey(h, tea.KeyEnter, 0)
	awaitSpike(t, h, "shell scrollback", func() bool {
		return h.prompt.ready && strings.Contains(spikeFrameText(h.frame), "line-30")
	})
	frontendAlt(h, 'x')
	awaitFrontendReady(t, h, "MENU")
	body := h.layout().Body
	h.Update(tea.MouseWheelMsg{X: 0, Y: 0, Button: tea.MouseWheelUp})
	parked := spikeFrameText(h.frame)
	if !h.paneFocused() || strings.Contains(parked, "line-30") {
		t.Fatal("scrolling exposed Bash output should not move focus from the pane")
	}
	frontendAlt(h, tea.KeyTab)
	h.Update(tea.MouseWheelMsg{X: body.Min.X + 1, Y: body.Min.Y, Button: tea.MouseWheelDown})
	awaitFrontend(t, h, "pane-local wheel report", func() bool {
		return strings.Contains(frontendCompactText(h.pane.frame), fmt.Sprintf("%x", "\x1b[<65;2;1M"))
	})
	h.Update(tea.MouseWheelMsg{X: 0, Y: h.layout().FooterY, Button: tea.MouseWheelDown})
	if h.paneFocused() || h.View().Cursor != nil || spikeFrameText(h.frame) != parked {
		t.Fatal("pane or footer wheel moved Bash history, showed a stale cursor or changed focus")
	}
}

func TestWheelOnAlternateScreen(t *testing.T) {
	h := newSpikeTestHost(t)
	command := `printf '\e[?1049hALT_READY'; IFS= read -r -N 3 key; printf '\e[?1049l\nKEY:%q\n' "$key"`
	h.Update(tea.PasteMsg{Content: command})
	spikeKey(h, tea.KeyEnter, 0)
	awaitSpike(t, h, "alternate screen", func() bool {
		return h.frame.AltScreen && strings.Contains(spikeFrameText(h.frame), "ALT_READY")
	})
	if h.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("no wheel reporting for an alternate-screen program")
	}
	h.Update(tea.MouseWheelMsg{X: 1, Y: 1, Button: tea.MouseWheelUp})
	awaitSpike(t, h, "alternate-screen program receives Up", func() bool {
		return h.prompt.ready && strings.Contains(spikeFrameText(h.frame), `KEY:$'\E[A'`)
	})
}

// With no history to scroll, mirror only the visible child's mouse mode.
func TestViewMirrorsVisibleChildMouseMode(t *testing.T) {
	h := &host{cols: 40, rows: 10}
	h.frame = spikeFrame(40, 9)
	if got := h.View().MouseMode; got != tea.MouseModeNone {
		t.Fatalf("mouse mode = %v, want none with no tracking child", got)
	}
	for _, mode := range []int{1000, 1002} {
		h.frame.MouseMode = mode
		if got := h.View().MouseMode; got != tea.MouseModeCellMotion {
			t.Fatalf("child mode %d: mouse mode = %v, want cell motion", mode, got)
		}
	}
	h.frame.MouseMode = 1003
	if got := h.View().MouseMode; got != tea.MouseModeAllMotion {
		t.Fatalf("child mode 1003: mouse mode = %v, want all motion", got)
	}
	h.frame.MouseMode = 0
	if got := h.View().MouseMode; got != tea.MouseModeNone {
		t.Fatalf("mouse mode = %v, want none after the child disables tracking", got)
	}
}

// A full-screen pane covers Bash, which can then never receive a mouse
// event; its tracking must not take the mouse from the outer terminal. Any
// layout that leaves part of Bash exposed still mirrors it.
func TestViewIgnoresCoveredShellMouseMode(t *testing.T) {
	h := &host{cols: 40, rows: 10, surface: surfaceDocs, paneVisible: true}
	h.frame = spikeFrame(40, 9)
	h.frame.MouseMode = 1003
	for _, step := range []struct {
		where placement
		want  tea.MouseMode
	}{
		{placementFull, tea.MouseModeNone},
		{placementFloating, tea.MouseModeAllMotion},
		{placementLeft, tea.MouseModeAllMotion},
	} {
		h.placement = step.where
		if got := h.View().MouseMode; got != step.want {
			t.Fatalf("%s: mouse mode = %v, want %v", step.where, got, step.want)
		}
	}
}
