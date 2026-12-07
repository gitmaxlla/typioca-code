package cmd

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/guptarohit/asciigraph"
	"github.com/muesli/reflow/indent"
)

var (
	lineLenLimit int
	minLineLen   int = 5
	maxLineLen   int = 40
	resultsStyle     = lipgloss.NewStyle().
			Align(lipgloss.Center).
			PaddingTop(1).
			PaddingBottom(1).
			PaddingLeft(5).
			PaddingRight(5)
)

func wrapWithCursor(shouldWrap bool, line string, stringStyle StringStyle) string {
	cursor := " "
	cursorClose := " "
	if shouldWrap {
		cursor = style(">", stringStyle)
		cursorClose = style("<", stringStyle)
	}

	return fmt.Sprintf("%s %s%s", cursor, line, cursorClose)
}

func renderSelectionWindow[T any](
	maxAmtToShow, cursor, prevSelectionAmt int,
	cursorWidgetStyle StringStyle,
	selections []T,
	lineRenderer func(elem T, isCursorOnLine bool) string,
) string {
	internalCursorPos := cursor - prevSelectionAmt
	total := len(selections)
	upperInc := int(math.Min(math.Max(float64(maxAmtToShow), float64(internalCursorPos)), float64(total-1)))
	lowerInc := int(math.Max(float64(upperInc-maxAmtToShow), float64(0)))
	var view string

	cursorWidget := fmt.Sprintf("  [%d-%d:%d]", lowerInc+1, upperInc+1, total)
	view += style(cursorWidget, cursorWidgetStyle)
	view += "\n"

	selectionsToShow := selections[lowerInc : upperInc+1]
	for idx, elem := range selectionsToShow {
		view += lineRenderer(elem, idx+lowerInc+prevSelectionAmt == cursor)
	}

	return view
}

func (m model) View() string {
	var s string

	termWidth, termHeight := m.width, m.height

	reactiveLimit := (termWidth * 6) / 10
	lineLenLimit = int(math.Min(float64(maxLineLen), math.Max(float64(minLineLen), float64(reactiveLimit))))

	switch state := m.state.(type) {
	case MainMenu:
		typioca := style("  typioca", m.styles.faintGreen)
		typioca = lipgloss.NewStyle().PaddingBottom(1).Render(typioca)

		var choices []string
		choiceStyle := lipgloss.NewStyle().PaddingTop(1)
		for i, choice := range state.selections {
			choiceShow := choice.show(m.styles)
			if !choice.Enabled() {
				choiceShow = style(dropAnsiCodes(choiceShow), m.styles.toEnter)
			}

			choiceShow = wrapWithCursor(state.cursor == i, choiceShow, m.styles.runningTimer)
			choiceShow = choiceStyle.Render(choiceShow)
			choices = append(choices, choiceShow)
		}

		joined := lipgloss.JoinVertical(lipgloss.Left, append([]string{typioca}, choices...)...)
		s = lipgloss.NewStyle().Align(lipgloss.Left).Render(joined)

		return lipgloss.Place(termWidth, termHeight, lipgloss.Center, lipgloss.Center, s)

	case ConfigView:
		absolutePad := longestStringLen(names(state.config.WordLists)) + 2
		var view string
		sectionMaxAmountToShow := m.height / 7

		header := "Config\n\n"
		view += header

		wordlistHeader := fmt.Sprintf("%s%*s%s/%s\n\n", "  wordlist", absolutePad-11, " ", "synced", "enabled")
		view += wordlistHeader

		accumulatedLength := len(state.config.EmbededWordLists)
		for idx, elem := range state.config.EmbededWordLists {
			var enabled string
			if elem.Enabled {
				enabled = "x"
			} else {
				enabled = " "
			}
			enabled = style(enabled, m.styles.greener)

			toPad := absolutePad - len(elem.Name)
			line := fmt.Sprintf("%s%*s     [%s] ", style(elem.Name, m.styles.greener), toPad, "", enabled)

			view += wrapWithCursor(idx == state.cursor, line, m.styles.runningTimer)
			view += "\n"
		}
		view += "\n"

		view += renderSelectionWindow(
			sectionMaxAmountToShow,
			state.cursor,
			accumulatedLength,
			m.styles.toEnter,
			state.config.WordLists,
			func(elem WordList, isCursorOnLine bool) string {
				var synced string
				if elem.synced {
					synced = "x"
				} else {
					synced = " "
				}
				if !elem.isLocal {
					synced = style(synced, m.styles.greener)
				} else {
					synced = style(synced, m.styles.toEnter)
				}

				var enabled string
				if elem.Enabled {
					enabled = "x"
				} else {
					enabled = " "
				}

				if !elem.isLocal {
					enabled = style(enabled, m.styles.greener)
				} else {
					enabled = style(enabled, m.styles.toEnter)
				}

				toPad := absolutePad - len(elem.Name)
				line := fmt.Sprintf("%s%*s[%s]  [%s] ", style(elem.Name, m.styles.greener), toPad, "", synced, enabled)
				if !elem.syncOK {
					line = style(dropAnsiCodes(line), m.styles.mistakes)
				}

				lineContents := wrapWithCursor(isCursorOnLine, line, m.styles.runningTimer)
				lineContents += "\n"

				return lineContents
			},
		)
		view += "\n"
		accumulatedLength += len(state.config.WordLists)

		view += "\n"
		layoutListHeader := fmt.Sprintf("%s%*s%s/%s\n\n", "  layouts", absolutePad-11, " ", "synced", "enabled")
		view += layoutListHeader
		view += renderSelectionWindow(
			sectionMaxAmountToShow,
			state.cursor,
			accumulatedLength,
			m.styles.toEnter,
			state.config.LayoutFiles,
			func(elem LayoutFile, isCursorOnLine bool) string {
				var synced string
				if elem.synced {
					synced = "x"
				} else {
					synced = " "
				}

				var enabled string
				if elem.Name == state.config.Layout.Name {
					enabled = "x"
				} else {
					enabled = " "
				}

				toPad := absolutePad - len(elem.Name)
				line := fmt.Sprintf("%s%*s[%s]  [%s] ", style(elem.Name, m.styles.greener), toPad, "", synced, enabled)

				if elem.Name == "Qwerty" {
					line = fmt.Sprintf("%s%*s     [%s] ", style(elem.Name, m.styles.greener), toPad, "", enabled)
				}

				lineContent := wrapWithCursor(isCursorOnLine, line, m.styles.runningTimer)
				lineContent += "\n"
				return lineContent
			},
		)
		view += "\n"
		accumulatedLength += len(state.config.LayoutFiles)

		help := style("s sync/delete, e enable/disable, ctrl+q to menu", m.styles.toEnter)
		help = lipgloss.NewStyle().Align(lipgloss.Center).Padding(1).Render(help)
		view = lipgloss.NewStyle().Align(lipgloss.Left).Render(view)

		all := lipgloss.JoinVertical(lipgloss.Center, view, help)

		return lipgloss.Place(termWidth, termHeight, lipgloss.Center, lipgloss.Center, all)

	case TimerBasedTestResults:
		rawWpmShow := "raw: " + style(strconv.Itoa(state.results.rawWpm), m.styles.greener)
		wpm := "wpm: " + style(strconv.Itoa(state.results.wpm), m.styles.runningTimer)
		deltaWpm := "Δavg: " + style(fmt.Sprintf("%s%.2f%%", plusIfPositive(state.results.deltaWpm), math.Min(state.results.deltaWpm, 100.0)), m.styles.greener)
		givenTime := "time: " + style(state.results.time.String(), m.styles.greener)
		accuracy := "accuracy: " + style(fmt.Sprintf("%.1f", state.results.accuracy), m.styles.greener)
		words := "words: " + style(state.results.wordList, m.styles.greener)

		miscStatsLine1 := fmt.Sprintf("%s %s %s %s", accuracy, deltaWpm, rawWpmShow, givenTime)
		miscStatsLine2 := "cpm: " + style(strconv.Itoa(state.results.cpm), m.styles.greener) + " " + words

		miscStatsLine1Len := len(dropAnsiCodes(miscStatsLine1))
		plotData := append(state.wpmEachSecond, float64(state.results.wpm))
		wpmsPlot := plotWpms(plotData, miscStatsLine1Len-2)

		fullParagraph := lipgloss.JoinVertical(lipgloss.Center, resultsStyle.Padding(1).Render(wpm), wpmsPlot, resultsStyle.Padding(0).Render(miscStatsLine1), resultsStyle.Render(miscStatsLine2))
		s = lipgloss.Place(termWidth, termHeight, lipgloss.Center, lipgloss.Center, fullParagraph)

	case WordCountTestResults:
		rawWpmShow := "raw: " + style(strconv.Itoa(state.results.rawWpm), m.styles.greener)
		wpm := "wpm: " + style(strconv.Itoa(state.results.wpm), m.styles.runningTimer)
		deltaWpm := "Δavg: " + style(fmt.Sprintf("%s%.2f%%", plusIfPositive(state.results.deltaWpm), math.Min(state.results.deltaWpm, 100.0)), m.styles.greener)
		givenTime := "time: " + style(state.results.time.String(), m.styles.greener)
		wordCnt := "cnt: " + style(strconv.Itoa(state.wordCnt), m.styles.greener)
		accuracy := "accuracy: " + style(fmt.Sprintf("%.1f", state.results.accuracy), m.styles.greener)
		words := "words: " + style(state.results.wordList, m.styles.greener)

		miscStatsLine1 := fmt.Sprintf("%s %s %s %s", accuracy, deltaWpm, rawWpmShow, givenTime)
		miscStatsLine2 := wordCnt + " cpm: " + style(strconv.Itoa(state.results.cpm), m.styles.greener) + " " + words

		miscStatsLine1Len := len(dropAnsiCodes(miscStatsLine1))

		plotData := append(state.wpmEachSecond, float64(state.results.wpm))
		wpmsPlot := plotWpms(plotData, miscStatsLine1Len-2)

		fullParagraph := lipgloss.JoinVertical(lipgloss.Center, resultsStyle.Padding(1).Render(wpm), wpmsPlot, resultsStyle.Padding(0).Render(miscStatsLine1), resultsStyle.Render(miscStatsLine2))
		s = lipgloss.Place(termWidth, termHeight, lipgloss.Center, lipgloss.Center, fullParagraph)

	case SentenceCountTestResults:
		rawWpmShow := "raw: " + style(strconv.Itoa(state.results.rawWpm), m.styles.greener)
		wpm := "wpm: " + style(strconv.Itoa(state.results.wpm), m.styles.runningTimer)
		deltaWpm := "Δavg: " + style(fmt.Sprintf("%s%.2f%%", plusIfPositive(state.results.deltaWpm), math.Min(state.results.deltaWpm, 100.0)), m.styles.greener)
		givenTime := "time: " + style(state.results.time.String(), m.styles.greener)
		sentenceCnt := "cnt: " + style(strconv.Itoa(state.sentenceCnt), m.styles.greener)
		accuracy := "accuracy: " + style(fmt.Sprintf("%.1f", state.results.accuracy), m.styles.greener)
		words := "sentences: " + style(state.results.wordList, m.styles.greener)

		miscStatsLine1 := fmt.Sprintf("%s %s %s %s", accuracy, deltaWpm, rawWpmShow, givenTime)
		miscStatsLine2 := sentenceCnt + " cpm: " + style(strconv.Itoa(state.results.cpm), m.styles.greener) + " " + words

		miscStatsLine1Len := len(dropAnsiCodes(miscStatsLine1))
		plotData := append(state.wpmEachSecond, float64(state.results.wpm))
		wpmsPlot := plotWpms(plotData, miscStatsLine1Len-2)

		fullParagraph := lipgloss.JoinVertical(lipgloss.Center, resultsStyle.Padding(1).Render(wpm), wpmsPlot, resultsStyle.Padding(0).Render(miscStatsLine1), resultsStyle.Render(miscStatsLine2))
		s = lipgloss.Place(termWidth, termHeight, lipgloss.Center, lipgloss.Center, fullParagraph)

	case TimerBasedTest:
		var coloredTimer string
		if state.timer.isRunning {
			coloredTimer = style(state.timer.timer.View(), m.styles.runningTimer)
		} else {
			coloredTimer = style(state.timer.timer.View(), m.styles.stoppedTimer)
		}

		paragraphView := state.base.paragraphView(lineLenLimit, m.styles)
		lines := strings.Split(paragraphView, "\n")
		cursorLine := findCursorLine(lines, state.base.cursor)

		linesAroundCursor := strings.Join(getLinesAroundCursor(lines, cursorLine), "\n")

		s += positionVerticaly(termHeight)
		avgLineLen := averageLineLen(lines)
		indentBy := uint(math.Max(0, float64(termWidth/2-avgLineLen/2)))

		s += m.indent(coloredTimer, indentBy) + "\n\n" + m.indent(linesAroundCursor, indentBy)

		if !state.timer.isRunning {
			s += "\n\n\n"
			s += lipgloss.PlaceHorizontal(termWidth, lipgloss.Center, style("ctrl+r to restart, ctrl+q to menu", m.styles.toEnter))
		}

	case WordCountBasedTest:
		var coloredStopwatch string
		if state.stopwatch.isRunning {
			coloredStopwatch = style(state.stopwatch.stopwatch.View(), m.styles.runningTimer)
		} else {
			coloredStopwatch = style(state.stopwatch.stopwatch.View(), m.styles.stoppedTimer)
		}

		paragraphView := state.base.paragraphView(lineLenLimit, m.styles)
		lines := strings.Split(paragraphView, "\n")
		cursorLine := findCursorLine(strings.Split(paragraphView, "\n"), state.base.cursor)

		linesAroundCursor := strings.Join(getLinesAroundCursor(lines, cursorLine), "\n")

		s += positionVerticaly(termHeight)
		avgLineLen := averageLineLen(lines)
		indentBy := uint(math.Max(0, float64(termWidth/2-avgLineLen/2)))

		s += m.indent(coloredStopwatch, indentBy) + "\n\n" + m.indent(linesAroundCursor, indentBy)

		if !state.stopwatch.isRunning {
			s += "\n\n\n"
			s += lipgloss.PlaceHorizontal(termWidth, lipgloss.Center, style("ctrl+r to restart, ctrl+q to menu", m.styles.toEnter))
		}

	case SentenceCountBasedTest:
		var coloredStopwatch string
		if state.stopwatch.isRunning {
			coloredStopwatch = style(state.stopwatch.stopwatch.View(), m.styles.runningTimer)
		} else {
			coloredStopwatch = style(state.stopwatch.stopwatch.View(), m.styles.stoppedTimer)
		}

		paragraphView := state.base.paragraphView(lineLenLimit, m.styles)
		lines := strings.Split(paragraphView, "\n")
		cursorLine := findCursorLine(lines, state.base.cursor)

		linesAroundCursor := strings.Join(getLinesAroundCursor(lines, cursorLine), "\n")

		avgLineLen := averageLineLen(lines)
		indentBy := uint(math.Max(0, float64(termWidth/2-avgLineLen/2)))

		s += positionVerticaly(termHeight)
		s += m.indent(coloredStopwatch, indentBy) + "\n\n" + m.indent(linesAroundCursor, indentBy)

		if !state.stopwatch.isRunning {
			s += "\n\n\n"
			s += lipgloss.PlaceHorizontal(termWidth, lipgloss.Center, style("ctrl+r to restart, ctrl+q to menu", m.styles.toEnter))
		}

	}

	return s
}

func plusIfPositive(f float64) string {
	if f > 0.0 {
		return "+"
	} else {
		return ""
	}
}

func positionVerticaly(termHeight int) string {
	var acc strings.Builder

	for i := 0; i < termHeight/2-3; i++ {
		acc.WriteRune('\n')
	}

	return acc.String()
}

func plotWpms(wpms []float64, width int) string {
	wpmGraph := asciigraph.Plot(
		wpms,
		asciigraph.Precision(0),
		asciigraph.Height(5),
		asciigraph.Width(width),
		asciigraph.CaptionColor(2),
		asciigraph.LabelColor(2),
	)

	return lipgloss.NewStyle().Padding(1).Render(wpmGraph)
}

func averageLineLen(lines []string) int {
	linesLen := len(lines)
	if linesLen > 1 {
		lines = lines[:linesLen-1] // Drop last line, as it might skew up average length
	}

	return averageStringLen(lines)
}

func (selection TimerBasedTestSettings) show(styles Styles) string {
	var wordListSelection string
	if selection.enabled {
		wordListSelection = selection.wordListSelections[selection.wordListCursor].name
	} else {
		wordListSelection = "no wordlist enabled"
	}

	selections := []string{selection.timeSelections[selection.timeCursor].String(), wordListSelection}
	selectionsStr := showSelections(selections, selection.cursor, styles)
	return fmt.Sprintf("%s %s", "Timer run", selectionsStr)
}

func (selection WordCountBasedTestSettings) show(styles Styles) string {
	var wordListSelection string
	if selection.enabled {
		wordListSelection = selection.wordListSelections[selection.wordListCursor].name
	} else {
		wordListSelection = "no wordlist enabled"
	}

	selections := []string{fmt.Sprint(selection.wordCountSelections[selection.wordCountCursor]), wordListSelection}
	selectionsStr := showSelections(selections, selection.cursor, styles)
	return fmt.Sprintf("%s %s", "Word count run", selectionsStr)
}

func (selection SentenceCountBasedTestSettings) show(styles Styles) string {
	var wordListSelection string
	if selection.enabled {
		wordListSelection = selection.sentenceListSelections[selection.sentenceListCursor].name
	} else {
		wordListSelection = "no wordlist enabled"
	}
	selections := []string{fmt.Sprint(selection.sentenceCountSelections[selection.sentenceCountCursor]), wordListSelection}
	selectionsStr := showSelections(selections, selection.cursor, styles)
	return fmt.Sprintf("%s %s", "Sentence count run", selectionsStr)
}

func (selection ConfigViewSelection) show(styles Styles) string {
	return "Config "
}

func showSelections(selections []string, cursor int, styles Styles) string {
	var selectionsStr string
	for i, option := range selections {
		if i+1 == cursor {
			selectionsStr += "[" + style(option, styles.runningTimer) + "]"
		} else {
			selectionsStr += "[" + style(option, styles.greener) + "]"
		}
		selectionsStr += " "
	}
	return selectionsStr
}

func getLinesAroundCursor(lines []string, cursorLine int) []string {
	cursor := cursorLine

	// 3 lines to show
	if cursorLine == 0 {
		cursor += 3
	} else {
		cursor += 2
	}

	low := int(math.Max(0, float64(cursorLine-1)))
	high := int(math.Min(float64(len(lines)), float64(cursor)))

	return lines[low:high]
}

func dropAnsiCodes(colored string) string {
	m := regexp.MustCompile("\x1b\\[[0-9;]*m")

	return m.ReplaceAllString(colored, "")
}

func (m model) indent(block string, indentBy uint) string {
	indentedBlock := indent.String(block, indentBy) // this crashes on small windows

	return indentedBlock
}

func (base *TestBase) paragraphView(lineLimit int, styles Styles) string {
	paragraph := base.colorInput(styles)
	paragraph += base.colorCursor(styles)
	paragraph += base.colorWordsToEnter(styles)

	wrapped := wrapStyledParagraph(paragraph, lineLimit)

	return wrapped
}

func (base *TestBase) colorInput(styles Styles) string {
	mistakes := toKeysSlice(base.mistakes.mistakesAt)
	mistakeAt := make(map[int]bool, len(mistakes))
	for _, at := range mistakes {
		mistakeAt[at] = true
	}

	var coloredInput strings.Builder
	var run []rune
	runColor := ""
	runMistake := false

	flush := func() {
		if len(run) == 0 {
			return
		}

		switch {
		case runMistake:
			coloredInput.WriteString(style(string(run), styles.mistakes))
		case runColor != "" && styles.syntax != nil:
			coloredInput.WriteString(styles.syntax(runColor)(string(run)).String())
		default:
			coloredInput.WriteString(styleAllRunes(run, styles.correct))
		}
		run = run[:0]
	}

	for idx := 0; idx < len(base.inputBuffer); idx++ {
		mistake := mistakeAt[idx]
		color := ""
		if !mistake && idx < len(base.inColors) {
			color = base.inColors[idx]
		}

		if mistake != runMistake || color != runColor {
			flush()
			runMistake = mistake
			runColor = color
		}

		if mistake && idx < len(base.wordsToEnter) {
			run = append(run, base.wordsToEnter[idx])
		} else {
			run = append(run, base.inputBuffer[idx])
		}
	}
	flush()

	return coloredInput.String()
}

func (base *TestBase) colorCursor(styles Styles) string {
	cursorLetter := base.wordsToEnter[len(base.inputBuffer) : len(base.inputBuffer)+1]

	return style(string(cursorLetter), styles.cursor)
}

func (base *TestBase) colorWordsToEnter(styles Styles) string {
	start := len(base.inputBuffer) + 1 // skip the cursor
	if start > len(base.wordsToEnter) {
		start = len(base.wordsToEnter)
	}
	wordsToEnter := base.wordsToEnter[start:]

	var colors []string
	if start < len(base.inColors) {
		colors = base.inColors[start:]
	}

	var acc strings.Builder
	var run []rune
	runColor := ""
	flush := func() {
		if len(run) == 0 {
			return
		}
		if runColor == "" || styles.syntaxDim == nil {
			acc.WriteString(style(string(run), styles.toEnter))
		} else {
			acc.WriteString(styles.syntaxDim(runColor)(string(run)).String())
		}
		run = run[:0]
	}

	for idx, char := range wordsToEnter {
		color := ""
		if idx < len(colors) {
			color = colors[idx]
		}
		if color != runColor {
			flush()
			runColor = color
		}
		run = append(run, char)
	}
	flush()

	return acc.String()
}

func wrapStyledParagraph(paragraph string, lineLimit int) string {
	if lineLimit <= 0 {
		return paragraph
	}

	tokens := styledTokens(paragraph)
	var out strings.Builder
	line := make([]string, 0, lineLimit)
	width := 0
	lastSpace := -1

	flush := func() {
		for _, token := range line {
			out.WriteString(token)
		}
		line = line[:0]
		width = 0
		lastSpace = -1
	}

	for _, token := range tokens {
		if isAnsiToken(token) {
			line = append(line, token)
			continue
		}

		char := []rune(token)[0]
		if char == '\n' {
			flush()
			out.WriteString("\n")
			continue
		}

		for width+1 > lineLimit && len(line) > 0 {
			if lastSpace >= 0 {
				rest := line[lastSpace:]

				// A style reset that follows the space belongs to the closed
				// line. Leaving it on the next line lets the cursor or mistake
				// style bleed across the newline.
				closed := 0
				for closed < len(rest) && isSGRReset(rest[closed]) {
					closed++
				}

				for _, part := range line[:lastSpace] {
					out.WriteString(part)
				}
				for _, part := range rest[:closed] {
					out.WriteString(part)
				}
				out.WriteString("\n")

				line = append(line[:0], rest[closed:]...)
				width = visibleWidth(line)
				lastSpace = lastSpaceIndex(line)
			} else {
				// A style start with no text after it would colour the line
				// break itself, so keep it with the run it was meant to open.
				body, tail := splitTrailingSGRStarts(line)
				for _, part := range body {
					out.WriteString(part)
				}
				out.WriteString("\n")

				line = append(line[:0], tail...)
				width = visibleWidth(line)
				lastSpace = lastSpaceIndex(line)
			}
		}

		line = append(line, token)
		width++
		if char == ' ' {
			lastSpace = len(line)
		}
	}
	flush()

	return out.String()
}

func styledTokens(styled string) []string {
	runes := []rune(styled)
	tokens := make([]string, 0, len(runes))
	for idx := 0; idx < len(runes); {
		if runes[idx] != '\x1b' {
			tokens = append(tokens, string(runes[idx]))
			idx++
			continue
		}

		end := idx + 1
		for end < len(runes) {
			char := runes[end]
			end++
			if (char >= 0x40 && char <= 0x5a) || (char >= 0x61 && char <= 0x7a) {
				break
			}
		}
		tokens = append(tokens, string(runes[idx:end]))
		idx = end
	}
	return tokens
}

func isAnsiToken(token string) bool {
	return strings.HasPrefix(token, "\x1b")
}

func isSGR(token string) bool {
	return strings.HasPrefix(token, "\x1b[") && strings.HasSuffix(token, "m")
}

func isSGRReset(token string) bool {
	if !isSGR(token) {
		return false
	}

	for _, param := range strings.Split(token[2:len(token)-1], ";") {
		if param != "" && param != "0" {
			return false
		}
	}
	return true
}

// splitTrailingSGRStarts moves SGR sequences that sit at the very end of a line
// to the next line, keeping them attached to the text they were meant to style.
func splitTrailingSGRStarts(tokens []string) (body, tail []string) {
	cut := len(tokens)
	for cut > 0 && isSGR(tokens[cut-1]) && !isSGRReset(tokens[cut-1]) {
		cut--
	}
	return tokens[:cut], tokens[cut:]
}

func visibleWidth(tokens []string) int {
	width := 0
	for _, token := range tokens {
		if !isAnsiToken(token) {
			width++
		}
	}
	return width
}

func lastSpaceIndex(tokens []string) int {
	for idx := len(tokens) - 1; idx >= 0; idx-- {
		if tokens[idx] == " " {
			return idx + 1
		}
	}
	return -1
}

func findCursorLine(lines []string, cursorAt int) int {
	lenAcc := 0
	cursorLine := 0

	for _, line := range lines {
		lineLen := len(dropAnsiCodes(line))

		lenAcc += lineLen

		if cursorAt <= lenAcc-1 {
			return cursorLine
		} else {
			cursorLine += 1
		}
	}

	return cursorLine
}

func style(str string, style StringStyle) string {
	return style(str).String()
}

func styleAllRunes(runes []rune, style StringStyle) string {
	var acc strings.Builder

	for idx, char := range runes {
		_ = idx
		acc.WriteString(style(string(char)).String())
	}

	return acc.String()
}
