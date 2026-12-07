package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bloznelis/typioca/cmd/words"
	"github.com/charmbracelet/bubbles/stopwatch"
	"github.com/charmbracelet/bubbles/timer"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/kirsle/configdir"
	"github.com/muesli/termenv"
)

func writeTextList(t *testing.T, lines ...string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "words.txt")
	body := ""
	for _, line := range lines {
		body += line + "\n"
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write word list: %v", err)
	}
	return path
}

func TestTimerBasedTestCompletes(t *testing.T) {
	prepareTUIConfig(t)

	path := writeTextList(t, "alpha")
	generator := words.NewGenerator([]string{path})
	settings := TimerBasedTestSettings{
		timeSelections:     []time.Duration{time.Second},
		timeCursor:         0,
		wordListSelections: []WordsSelection{{name: "Temp", generatorKey: path}},
		wordListCursor:     0,
		enabled:            true,
	}

	state := initTimerBasedTest(settings, MainMenu{timeBasedGenerator: generator})
	state.timer.timer = timer.NewWithInterval(time.Second, time.Second)
	state.timer.duration = time.Second
	state.base.inputBuffer = []rune("alpha")
	state.base.rawInputCnt = 5
	state.base.cursor = 5

	next, _ := model{state: state}.Update(timer.TickMsg{ID: state.timer.timer.ID()})
	if _, ok := next.(model).state.(TimerBasedTestResults); !ok {
		t.Fatalf("timer did not open the results screen: %T", next.(model).state)
	}
}

func TestWordCountBasedTestCompletes(t *testing.T) {
	prepareTUIConfig(t)

	state := WordCountBasedTest{
		settings: WordCountBasedTestSettings{
			wordCountSelections: []int{1},
			wordCountCursor:     0,
			wordListSelections:  []WordsSelection{{name: "Temp", generatorKey: "temp"}},
			wordListCursor:      0,
			enabled:             true,
		},
		stopwatch: myStopWatch{stopwatch: stopwatch.New(), isRunning: true},
		base: TestBase{
			wordsToEnter: []rune("a"),
			inputBuffer:  make([]rune, 0),
			mistakes: mistakes{
				mistakesAt: make(map[int]bool),
			},
		},
	}

	next, _ := model{state: state}.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if _, ok := next.(model).state.(WordCountTestResults); !ok {
		t.Fatalf("word count test did not open the results screen: %T", next.(model).state)
	}
}

func TestBackspaceRemovesRuneAndMistake(t *testing.T) {
	base := TestBase{
		wordsToEnter: []rune("hello"),
		inputBuffer:  []rune("helo"),
		mistakes: mistakes{
			mistakesAt:     map[int]bool{3: true},
			rawMistakesCnt: 1,
		},
		cursor: 4,
	}

	handleBackspace(&base)

	if string(base.inputBuffer) != "hel" {
		t.Fatalf("backspace produced %q, want %q", string(base.inputBuffer), "hel")
	}
	if base.cursor != 3 {
		t.Fatalf("cursor is %d, want 3", base.cursor)
	}
	if _, ok := base.mistakes.mistakesAt[3]; ok {
		t.Fatalf("mistake at the removed rune was kept")
	}
	if base.mistakes.rawMistakesCnt != 1 {
		t.Fatalf("raw mistake counter changed: %d", base.mistakes.rawMistakesCnt)
	}
}

func TestCtrlWRemovesLastWord(t *testing.T) {
	base := TestBase{
		wordsToEnter: []rune("hello world"),
		inputBuffer:  []rune("hello world"),
		mistakes: mistakes{
			mistakesAt: map[int]bool{8: true},
		},
		cursor: 11,
	}

	handleCtrlW(&base)

	if string(base.inputBuffer) != "hello " {
		t.Fatalf("Ctrl+W produced %q, want %q", string(base.inputBuffer), "hello ")
	}
	if base.cursor != len("hello ") {
		t.Fatalf("cursor is %d, want %d", base.cursor, len("hello "))
	}
	if len(base.mistakes.mistakesAt) != 0 {
		t.Fatalf("mistakes after the cursor were kept: %v", base.mistakes.mistakesAt)
	}
}

func TestLocalTOMLListAppearsInMenu(t *testing.T) {
	cacheDir := t.TempDir()
	configDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	configdir.Refresh()

	wordsPath := writeTextList(t, "alpha", "beta")
	localConfig := filepath.Join(configDir, "typioca", "typioca.conf")
	if err := os.MkdirAll(filepath.Dir(localConfig), 0o755); err != nil {
		t.Fatalf("create config dir: %v", err)
	}
	body := fmt.Sprintf(`[[words]]
  name = "My words"
  path = %q
  sentences = false
  enabled = true
`, wordsPath)
	if err := os.WriteFile(localConfig, []byte(body), 0o600); err != nil {
		t.Fatalf("write local config: %v", err)
	}

	config := ReadConfig()
	if len(config.WordLists) == 0 || config.WordLists[0].Name != "My words" {
		t.Fatalf("local list is not in the config: %+v", config.WordLists)
	}
	if !config.WordLists[0].synced {
		t.Fatalf("existing local list is not marked as synced")
	}

	selections := filterEnabledWordSelection(config)
	found := false
	for _, selection := range selections {
		if selection.name == "My words" && selection.generatorKey == wordsPath {
			found = true
		}
	}
	if !found {
		t.Fatalf("local list is not available in the word count menu: %+v", selections)
	}
}

func fullStyles() Styles {
	profile := termenv.TrueColor
	fore := profile.Color("#ffffff")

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
		runningTimer: func(str string) termenv.Style {
			return termenv.String(str).Foreground(profile.Color("2"))
		},
		stoppedTimer: func(str string) termenv.Style {
			return termenv.String(str).Foreground(profile.Color("2")).Faint()
		},
		greener: func(str string) termenv.Style {
			return termenv.String(str).Foreground(profile.Color("6")).Faint()
		},
		faintGreen: func(str string) termenv.Style {
			return termenv.String(str).Foreground(profile.Color("10")).Faint()
		},
		syntax: func(hex string) StringStyle {
			return func(str string) termenv.Style {
				return termenv.String(str).Foreground(profile.Color(hex))
			}
		},
	}
}

func TestResultsScreenShowsAllMetrics(t *testing.T) {
	results := testResults(60)
	results.deltaWpm = 5.5
	results.time = 30 * time.Second

	for name, state := range map[string]State{
		"timer": TimerBasedTestResults{
			results:       results,
			wpmEachSecond: []float64{50, 55},
		},
		"words": WordCountTestResults{
			results:       results,
			wordCnt:       25,
			wpmEachSecond: []float64{50, 55},
		},
		"sentences": SentenceCountTestResults{
			results:       results,
			sentenceCnt:   5,
			wpmEachSecond: []float64{50, 55},
		},
	} {
		view := dropAnsiCodes(model{state: state, styles: fullStyles(), width: 100, height: 40}.View())
		for _, want := range []string{"wpm: 60", "accuracy: 100.0", "raw: 60", "cpm: 300", "Δavg: +5.50%", "time: 30s"} {
			if !strings.Contains(view, want) {
				t.Fatalf("%s results are missing %q:\n%s", name, want, view)
			}
		}
	}
}

func TestWordListDownloadAndDelete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "alpha")
		fmt.Fprintln(w, "beta")
	}))
	defer server.Close()

	path := filepath.Join(t.TempDir(), "downloaded.txt")
	list := WordList{Name: "Remote", Path: path, RemoteURI: server.URL}

	list.toggleSynced()
	if !list.synced || !list.syncOK {
		t.Fatalf("download did not mark the list as synced: %+v", list)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("downloaded file is missing: %v", err)
	}
	if !strings.Contains(string(body), "alpha") {
		t.Fatalf("downloaded file has unexpected content: %q", string(body))
	}

	list.toggleSynced()
	if list.synced {
		t.Fatalf("delete kept the list synced: %+v", list)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("delete kept the file on disk: %v", err)
	}
}

func TestWordListDownloadErrorKeepsExistingFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "gone", http.StatusNotFound)
	}))
	defer server.Close()

	path := filepath.Join(t.TempDir(), "existing.txt")
	if err := os.WriteFile(path, []byte("keep me\n"), 0o600); err != nil {
		t.Fatalf("prepare file: %v", err)
	}

	list := WordList{Name: "Remote", Path: path, RemoteURI: server.URL}
	list.toggleSynced()

	if list.syncOK {
		t.Fatalf("failed download was reported as successful: %+v", list)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("existing file was removed after a failed download: %v", err)
	}
	if string(body) != "keep me\n" {
		t.Fatalf("existing file was changed after a failed download: %q", string(body))
	}
}

func TestConfigSelectsLayout(t *testing.T) {
	prepareTUIConfig(t)

	layoutPath := filepath.Join(t.TempDir(), "test-layout.json")
	if err := os.WriteFile(layoutPath, []byte(`{"Name": "Test layout", "Mappings": {"97": 98}}`), 0o600); err != nil {
		t.Fatalf("write layout: %v", err)
	}

	config := defaultConfig()
	config.LayoutFiles = append(config.LayoutFiles, LayoutFile{
		Name:   "Test layout",
		Path:   layoutPath,
		synced: true,
	})

	view := initConfigView(config, MainMenu{})
	view.cursor = len(config.EmbededWordLists) + len(config.WordLists) + len(config.LayoutFiles) - 1
	next := view.handleInput(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}}, view)

	selected, ok := next.(ConfigView)
	if !ok {
		t.Fatalf("config view returned %T", next)
	}
	if selected.config.Layout.Name != "Test layout" {
		t.Fatalf("layout was not applied: %+v", selected.config.Layout)
	}

	persisted := ReadConfig()
	if persisted.Layout.Name != "Test layout" {
		t.Fatalf("layout was not saved: %+v", persisted.Layout)
	}
	if persisted.Layout.Mappings['a'] != 'b' {
		t.Fatalf("layout mappings were not saved: %+v", persisted.Layout.Mappings)
	}
}
