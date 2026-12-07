package cmd

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bloznelis/typioca/cmd/words"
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
	dark := true

	return Styles{
		correct: func(str string) termenv.Style {
			return termenv.String(str).Foreground(fore)
		},
		toEnter: func(str string) termenv.Style {
			return termenv.String(str).Foreground(dimColor(profile, fore, dark))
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
		syntaxDim: func(hex string) StringStyle {
			dimmed := dimColor(profile, termenv.RGBColor(hex), dark)
			return func(str string) termenv.Style {
				return termenv.String(str).Foreground(dimmed)
			}
		},
	}
}

// escapeFor returns the SGR parameters termenv really renders for a TrueColor
// hex value. Computing them from the hex bytes is not enough: termenv rounds
// some channels down by one through its float conversion.
func escapeFor(hex string) string {
	sequence := termenv.String("x").Foreground(termenv.TrueColor.Color(hex)).String()
	sequence = strings.TrimPrefix(sequence, "\x1b[")
	return strings.TrimSuffix(sequence, "mx\x1b[0m")
}

func TestColorWordsToEnterUsesDimmedSyntaxColors(t *testing.T) {
	styles := testStyles()
	base := TestBase{
		wordsToEnter: []rune("ab"),
		inColors:     []string{purple, blue},
		inputBuffer:  []rune{},
	}

	out := base.colorWordsToEnter(styles)

	if strings.Contains(out, escapeFor(purple)) || strings.Contains(out, escapeFor(blue)) {
		t.Fatalf("the untyped tail kept the full syntax color: %q", out)
	}
	if !strings.Contains(out, escapeFor(dimHex(blue, true))) {
		t.Fatalf("the untyped tail lost its dimmed syntax color: %q", out)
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

	if !strings.Contains(out, escapeFor(dimHex("#ffffff", true))) {
		t.Fatalf("the uncolored tail did not use the dimmed toEnter style: %q", out)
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

func TestTypedInputUsesSyntaxColor(t *testing.T) {
	styles := testStyles()
	base := TestBase{
		wordsToEnter: []rune("ab"),
		inColors:     []string{purple, purple},
		inputBuffer:  []rune("a"),
	}

	out := base.colorInput(styles)

	if !strings.Contains(out, escapeFor(purple)) {
		t.Fatalf("typed rune did not use the full syntax color: %q", out)
	}
	if strings.Contains(out, escapeFor(dimHex(purple, true))) {
		t.Fatalf("typed rune kept the dimmed syntax color: %q", out)
	}
}

func TestTypedInputWithoutColorUsesCorrectStyle(t *testing.T) {
	styles := testStyles()
	base := TestBase{
		wordsToEnter: []rune("ab"),
		inColors:     []string{"", ""},
		inputBuffer:  []rune("a"),
	}

	out := base.colorInput(styles)

	if !strings.Contains(out, escapeFor("#ffffff")) {
		t.Fatalf("typed rune did not use the correct style: %q", out)
	}
}

func TestDimHexMixesTowardsBackground(t *testing.T) {
	cases := []struct {
		hex  string
		dark bool
		want string
	}{
		{"#ffffff", true, "#999999"},
		{purple, true, "#764884"},
		{"#000000", false, "#666666"},
	}

	for _, testCase := range cases {
		if got := dimHex(testCase.hex, testCase.dark); got != testCase.want {
			t.Fatalf("dimHex(%q, %v) = %q, want %q", testCase.hex, testCase.dark, got, testCase.want)
		}
	}
}

func TestDimmedPaletteStaysReadableInANSI256(t *testing.T) {
	palette := []string{purple, blue, green, "#E5C07B", "#D19A66", "#9DA5B4"}

	for _, hex := range palette {
		sequence := termenv.ANSI256.Color(dimHex(hex, true)).Sequence(false)

		index := -1
		if _, err := fmt.Sscanf(sequence, "38;5;%d", &index); err != nil {
			t.Fatalf("dimmed %s produced %q: %v", hex, sequence, err)
		}
		if index < 16 || (index >= 232 && index <= 239) {
			t.Fatalf("dimmed %s maps to the dark index %d", hex, index)
		}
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

func TestWrapClosesCursorStyleBeforeNewline(t *testing.T) {
	styles := testStyles()
	cursorSpace := style(" ", styles.cursor)
	paragraph := strings.Repeat("a", 39) + cursorSpace + styles.syntax(purple)("bc").String()

	wrapped := wrapStyledParagraph(paragraph, 40)
	first, second, ok := strings.Cut(wrapped, "\n")
	if !ok {
		t.Fatalf("the paragraph did not wrap: %q", wrapped)
	}
	if !strings.HasSuffix(first, cursorSpace) {
		t.Fatalf("the cursor space was split from its reset: %q", first)
	}
	if !strings.HasPrefix(second, "\x1b["+escapeFor(purple)+"m") {
		t.Fatalf("the next line did not start with its own style: %q", second)
	}
}

func TestWrapClosesMistakeStyleBeforeNewline(t *testing.T) {
	styles := testStyles()
	mistakeSpace := style(" ", styles.mistakes)
	paragraph := strings.Repeat("a", 39) + mistakeSpace + styles.syntax(purple)("bc").String()

	wrapped := wrapStyledParagraph(paragraph, 40)
	first, _, ok := strings.Cut(wrapped, "\n")
	if !ok {
		t.Fatalf("the paragraph did not wrap: %q", wrapped)
	}
	if !strings.HasSuffix(first, mistakeSpace) {
		t.Fatalf("the mistake space was split from its reset: %q", first)
	}
}

func TestWrapKeepsDanglingStyleStartWithItsText(t *testing.T) {
	styles := testStyles()
	start := "\x1b[" + escapeFor(purple) + "m"
	paragraph := strings.Repeat("a", 40) + styles.syntax(purple)("bc").String()

	wrapped := wrapStyledParagraph(paragraph, 40)
	first, second, ok := strings.Cut(wrapped, "\n")
	if !ok {
		t.Fatalf("the paragraph did not wrap: %q", wrapped)
	}
	if strings.Contains(first, start) {
		t.Fatalf("the style start stayed on the closed line: %q", first)
	}
	if !strings.HasPrefix(second, start) {
		t.Fatalf("the style start did not move with its text: %q", second)
	}
}

func TestSwiftCursorSpacesSurviveWrapping(t *testing.T) {
	styles := testStyles()
	generator := words.NewGenerator(nil)
	generator.Count = 15
	generated := generator.Generate("Swift")
	cursorSpace := style(" ", styles.cursor)

	checked := 0
	for idx, char := range generated.Text {
		if char != ' ' {
			continue
		}
		base := TestBase{
			wordsToEnter: generated.Text,
			inColors:     generated.Colors,
			inputBuffer:  generated.Text[:idx],
		}

		wrapped := base.paragraphView(40, styles)
		if !strings.Contains(wrapped, cursorSpace) {
			t.Fatalf("cursor space at %d was split from its reset: %q", idx, wrapped)
		}
		checked++
	}

	if checked == 0 {
		t.Fatal("the Swift set has no spaces")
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
