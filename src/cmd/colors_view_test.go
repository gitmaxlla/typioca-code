package cmd

import (
	"fmt"
	"strings"
	"testing"

	"github.com/muesli/termenv"
)

const (
	purple = "#C678DD"
	blue   = "#61AFEF"
	green  = "#98C379"
)

func testStyles() Styles {
	profile := termenv.TrueColor
	fore := termenv.TrueColor.Color("#ffffff")

	return Styles{
		correct: func(str string) termenv.Style {
			return termenv.String(str).Foreground(fore)
		},
		toEnter: func(str string) termenv.Style {
			return termenv.String(str).Foreground(fore).Faint()
		},
		mistakes: func(str string) termenv.Style {
			return termenv.String(str).Foreground(profile.Color("1")).Underline()
		},
		cursor: func(str string) termenv.Style {
			return termenv.String(str).Reverse().Bold()
		},
		syntax: func(hex string) StringStyle {
			return func(str string) termenv.Style {
				return termenv.String(str).Foreground(profile.Color(hex))
			}
		},
	}
}

func escapeFor(hex string) string {
	r, g, b := 0, 0, 0
	fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	return fmt.Sprintf("38;2;%d;%d;%d", r, g, b)
}

func TestColorWordsToEnterUsesSyntaxColors(t *testing.T) {
	styles := testStyles()
	base := TestBase{
		wordsToEnter: []rune("ab"),
		inColors:     []string{purple, blue},
		inputBuffer:  []rune{},
	}

	out := base.colorWordsToEnter(styles)

	if strings.Contains(out, escapeFor(purple)) {
		t.Fatalf("the cursor rune was colored with syntax color: %q", out)
	}
	if !strings.Contains(out, escapeFor(blue)) {
		t.Fatalf("the untyped tail lost its syntax color: %q", out)
	}
}

func TestColorWordsToEnterFallsBackToEnterStyle(t *testing.T) {
	styles := testStyles()
	base := TestBase{
		wordsToEnter: []rune("ab"),
		inColors:     []string{"", ""},
		inputBuffer:  []rune{},
	}

	out := base.colorWordsToEnter(styles)

	if !strings.Contains(out, escapeFor("#ffffff")) {
		t.Fatalf("the uncolored tail did not use the toEnter style: %q", out)
	}
}

func TestCursorOverridesSyntax(t *testing.T) {
	styles := testStyles()
	base := TestBase{
		wordsToEnter: []rune("a"),
		inColors:     []string{purple},
		inputBuffer:  []rune{},
	}

	out := base.colorCursor(styles)

	if !strings.Contains(out, "\x1b[7;1m") {
		t.Fatalf("the cursor did not use the reverse style: %q", out)
	}
	if strings.Contains(out, escapeFor(purple)) {
		t.Fatalf("the cursor kept the syntax color: %q", out)
	}
}

func TestTypedInputKeepsCorrectStyle(t *testing.T) {
	styles := testStyles()
	base := TestBase{
		wordsToEnter: []rune("ab"),
		inColors:     []string{purple, purple},
		inputBuffer:  []rune("a"),
	}

	out := base.colorInput(styles)

	if !strings.Contains(out, escapeFor("#ffffff")) {
		t.Fatalf("typed rune did not use the correct style: %q", out)
	}
	if strings.Contains(out, escapeFor(purple)) {
		t.Fatalf("typed rune kept the syntax color: %q", out)
	}
}

func TestMistakeKeepsMistakeStyle(t *testing.T) {
	styles := testStyles()
	base := TestBase{
		wordsToEnter: []rune("ab"),
		inColors:     []string{purple, purple},
		inputBuffer:  []rune("a"),
		mistakes: mistakes{
			mistakesAt: map[int]bool{0: true},
		},
	}

	out := base.colorInput(styles)

	if strings.Contains(out, escapeFor(purple)) {
		t.Fatalf("mistake kept the syntax color: %q", out)
	}
	if !strings.Contains(out, ";4m") {
		t.Fatalf("mistake did not use the underline style: %q", out)
	}
}

func coloredParagraph(styles Styles, words int) (string, string) {
	var plain strings.Builder
	var colored strings.Builder
	for i := 0; i < words; i++ {
		word := fmt.Sprintf("word%02d", i)
		if i > 0 {
			plain.WriteString(" ")
			colored.WriteString(" ")
		}
		plain.WriteString(word)
		colored.WriteString(styles.syntax(purple)(word).String())
	}
	return plain.String(), colored.String()
}

func TestWrapStyledParagraphKeepsTextAndWidth(t *testing.T) {
	styles := testStyles()
	plain, colored := coloredParagraph(styles, 15)

	wrapped := wrapStyledParagraph(colored, 40)

	if got := strings.ReplaceAll(dropAnsiCodes(wrapped), "\n", ""); got != plain {
		t.Fatalf("wrapping changed the text:\n got %q\nwant %q", got, plain)
	}

	for idx, line := range strings.Split(wrapped, "\n") {
		if width := len([]rune(dropAnsiCodes(line))); width > 40 {
			t.Fatalf("line %d is %d characters wide: %q", idx, width, line)
		}
	}
}

func TestFindCursorLineMapsEveryRune(t *testing.T) {
	styles := testStyles()
	plain, colored := coloredParagraph(styles, 30)
	_ = plain

	wrapped := wrapStyledParagraph(colored, 40)
	lines := strings.Split(wrapped, "\n")

	offset := 0
	for lineNo, line := range lines {
		lineLen := len([]rune(dropAnsiCodes(line)))
		for cursor := offset; cursor < offset+lineLen; cursor++ {
			if got := findCursorLine(lines, cursor); got != lineNo {
				t.Fatalf("cursor %d is on line %d, but findCursorLine returned %d", cursor, lineNo, got)
			}
		}
		offset += lineLen
	}
}

func TestColorsDoNotAffectResults(t *testing.T) {
	plain := TestBase{
		wordsToEnter: []rune("func main"),
		inputBuffer:  []rune("func main"),
		rawInputCnt:  9,
	}
	colored := plain
	colored.inColors = make([]string, len(plain.wordsToEnter))
	for idx := range colored.inColors {
		colored.inColors[idx] = purple
	}

	if plain.calculateNormalizedWpm(1) != colored.calculateNormalizedWpm(1) {
		t.Fatalf("syntax colors changed WPM")
	}
	if plain.calculateAccuracy() != colored.calculateAccuracy() {
		t.Fatalf("syntax colors changed accuracy")
	}
	if plain.calculateRawWpm(1) != colored.calculateRawWpm(1) {
		t.Fatalf("syntax colors changed raw WPM")
	}
}
