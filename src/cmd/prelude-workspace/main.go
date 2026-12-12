// Prelude workspace: an interactive Bash with a private rc, a protected
// footer, and a real borderless Prelude docs/menu window that can be shown
// or hidden. --noprofile --rcfile skips user shell rc files (ble.sh stays
// out); the user's inputrc and history file still apply. Devshell tools and
// exported functions are inherited. The engine is VT-only.
//
// Output: children -> PTYs -> Ghostty -> Go-owned cells -> workspace frame.
// Input: outer terminal -> Bubble Tea -> focused Ghostty encoder -> child PTY.
// Child escape sequences never reach the outer terminal directly: Ghostty
// interprets them inside the child's screen, and the host draws the result.
//
// Reading order: run, host.Update, chords.go/render.go, prompt.go, terminal.go.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/term"
)

func main() {
	starship := flag.Bool("starship", true, "use real Starship in private Bash (Bash >=4.4); --starship=false selects the fixed prelude $ prompt")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "prelude-workspace: an interactive Bash workspace (private rc; your ~/.inputrc and history file apply, ~/.bashrc does not).")
		flag.PrintDefaults()
		fmt.Fprintln(flag.CommandLine.Output(), "Alt+m prints MOTD in the main shell; Alt+x toggles the menu; Alt+d toggles docs; Alt+w shows/hides the current window; Alt+Tab switches focus between Bash and a live window.")
		fmt.Fprintln(flag.CommandLine.Output(), "Ctrl+] next / Ctrl+[ previous layout (legacy fallback Ctrl+\\); floating -> left -> right -> top -> bottom -> full -> floating. Full covers the content area above the footer and hides Bash. Docs default to full, the menu to floating; each remembers its chosen layout for the session.")
		fmt.Fprintln(flag.CommandLine.Output(), "With a window open, Ctrl+P unlocks layout commands: ] next / [ previous layout | Tab focus (for desktops that take Alt+Tab). It stays unlocked until Esc or Ctrl+P locks; other keys are consumed. With no window, Ctrl+P reaches Bash.")
		fmt.Fprintln(flag.CommandLine.Output(), "Ctrl+G belongs to the child, not Prelude. Ctrl+V quotes reserved keys; exit: quit the main shell.")
		fmt.Fprintln(flag.CommandLine.Output(), "Alt+x/Alt+d/Alt+w/Alt+Tab act without restarting a live pane, and lock command mode. Menu selection closes the picker and runs in the main Bash, preserving parked readline input.")
		fmt.Fprintln(flag.CommandLine.Output(), "With normal Bash prompt markers, a selection made while Bash is busy or at a secondary prompt is dropped with a footer notice, never run later; see docs/guides/workspace.md for the OSC133 trust limitation.")
		fmt.Fprintln(flag.CommandLine.Output(), "Normal motd prints once before the first prompt; Alt+m reprints it in the main shell, preserving parked input, and is dropped with a footer notice if Bash is busy or at PS2. MOTD never uses a pane.")
		fmt.Fprintln(flag.CommandLine.Output(), "The Nix launcher supplies completion-only Bash init without ble.sh. Tab goes straight to Bash Readline: catalogue keys complete natively after x, single matches insert directly, and ambiguous matches list on the first Tab.")
		fmt.Fprintln(flag.CommandLine.Output(), "File/argument completion also stays in Readline; a later Enter runs the completed command in the main shell. Key hints match the command menu: bold accent keycaps, muted labels, and right-aligned status; only keycaps, the unlocked badge, and the viewer pill have a background.")
		fmt.Fprintln(flag.CommandLine.Output(), "Generated Starship retains its original right-side styling: Alt + [m] motd [x] menu [d] docs. The footer shows ^P layout while a window is open and an always-on ⌥ + pill for Alt+w and Alt+Tab.")
		fmt.Fprintln(flag.CommandLine.Output(), "Menu panes use x --embedded: transparent outer canvas, with themed menu panel backgrounds and highlights retained.")
		fmt.Fprintln(flag.CommandLine.Output(), "The mouse is captured only while a visible child requests tracking; otherwise the outer terminal owns it for native drag-select. Alternate-scroll is disabled for the session so the wheel cannot become Bash history keys, and restored on exit.")
		fmt.Fprintln(flag.CommandLine.Output(), "Children keep your TERM when its terminfo entry resolves here; otherwise they get TERM=xterm-256color, which the inner renderer implements.")
	}
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "prelude-workspace: no positional arguments supported")
		os.Exit(1)
	}
	// direnv evaluates .envrc with the terminal still attached, so the TTY
	// check in run would pass and the workspace would block activation. Exit
	// cleanly so the rest of .envrc (use flake) still loads.
	if os.Getenv("DIRENV_IN_ENVRC") != "" {
		fmt.Fprint(os.Stderr, envrcNotice)
		os.Exit(0)
	}
	code, err := run(*starship)
	if err != nil {
		fmt.Fprintln(os.Stderr, "prelude-workspace:", err)
		code = 1
	}
	os.Exit(code)
}

const envrcNotice = "prelude-workspace: not started from .envrc; direnv cannot host an interactive workspace.\n" +
	"Run nix develop for the full devshell, or run prelude once direnv has loaded. Keep .envrc as `use flake`.\n"

// run owns both lifecycles: Bubble Tea restores the outer terminal, then the
// deferred host cleanup closes all child PTYs and frees their native engines.
func run(starship bool) (code int, err error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return 1, fmt.Errorf("needs a real TTY on stdin and stdout")
	}
	cols, rows, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 1, fmt.Errorf("outer terminal size: %w", err)
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(signals)

	h, err := newHost(cols, rows, os.Environ(), starship)
	if err != nil {
		return 1, err
	}
	// Keep cleanup in run: main's os.Exit does not execute deferred functions.
	defer func() {
		if closeErr := h.close(); closeErr != nil {
			err = errors.Join(err, closeErr)
			code = 1
		}
	}()
	program := tea.NewProgram(h, tea.WithFPS(60), tea.WithoutSignalHandler(),
		tea.WithFilter(func(_ tea.Model, msg tea.Msg) tea.Msg {
			if sig, ok := msg.(syscall.Signal); ok {
				h.code = 128 + int(sig) // The filter runs on the UI loop, before QuitMsg.
				return tea.Quit()
			}
			return msg
		}))
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case sig := <-signals:
			program.Send(sig)
		case <-done:
		}
	}()
	_, runErr := program.Run()
	// Bubble Tea has restored the outer terminal; re-enable the alternate
	// scroll mode Init disabled so the wheel scrolls the outer shell again.
	fmt.Fprint(os.Stdout, restoreAltScroll)
	if runErr != nil {
		return 1, fmt.Errorf("host terminal: %w", runErr)
	}
	if h.err != nil {
		return 1, h.err
	}
	return h.code, nil
}
