package cmd

import (
	"bytes"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
	"github.com/muesli/termenv"
)

func sendRunes(tm *teatest.TestModel, text string) {
	for _, char := range text {
		if char == ' ' {
			tm.Send(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
		} else {
			tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{char}})
		}
	}
}

// TestFR9ScenarioThroughTUI opens the sentence menu, picks Go with one
// sentence and types it through the normal TUI entry point.
func TestFR9ScenarioThroughTUI(t *testing.T) {
	prepareTUIConfig(t)

	tm := teatest.NewTestModel(
		t,
		initialModel(termenv.TrueColor, termenv.TrueColor.Color("#ffffff"), true, 100, 40),
		teatest.WithInitialTermSize(100, 40),
	)

	teatest.WaitFor(t, tm.Output(), func(out []byte) bool {
		return bytes.Contains(out, []byte("Timer run"))
	}, teatest.WithDuration(5*time.Second))

	// Main menu: move to Sentence count run.
	tm.Send(tea.KeyMsg{Type: tea.KeyDown})
	tm.Send(tea.KeyMsg{Type: tea.KeyDown})
	// Settings: five sentences (the default), then the Go list.
	tm.Send(tea.KeyMsg{Type: tea.KeyRight})
	tm.Send(tea.KeyMsg{Type: tea.KeyRight})
	tm.Send(tea.KeyMsg{Type: tea.KeyDown})
	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})

	teatest.WaitFor(t, tm.Output(), func(out []byte) bool {
		plain := dropAnsiCodes(string(out))
		return bytes.Contains([]byte(plain), []byte("package main")) &&
			bytes.Contains(out, []byte(escapeFor(dimHex(purple, true)))) &&
			bytes.Contains(out, []byte(escapeFor(dimHex(green, true)))) &&
			!bytes.Contains(out, []byte(escapeFor(purple)))
	}, teatest.WithDuration(5*time.Second))

	// Type the first lines and stop, so the renderer is guaranteed to flush a
	// frame where the keyword and the string are already typed.
	sendRunes(tm, `package main import "fmt"`)

	teatest.WaitFor(t, tm.Output(), func(out []byte) bool {
		return bytes.Contains(out, []byte(escapeFor(purple))) &&
			bytes.Contains(out, []byte(escapeFor(green)))
	}, teatest.WithDuration(5*time.Second))

	sendRunes(tm, ` // add returns the sum of two numbers func add(a, b int) int {`+" return a + b")

	teatest.WaitFor(t, tm.Output(), func(out []byte) bool {
		return bytes.Contains(out, []byte("accuracy:")) &&
			bytes.Contains(out, []byte("100.0"))
	}, teatest.WithDuration(10*time.Second))

	stopTestModel(t, tm)
}
