package words

import (
	"bufio"
	"bytes"
	_ "embed"
	"encoding/json"
	"math/rand"
	"os"
	"regexp"
	"strings"
	"time"
)

type Metadata struct {
	Name       string
	Size       int
	PackagedAt string //Use some kind of date type here?
	Version    int
	Shuffle    *bool
}

// Span is a piece of an entry with its own color, for example ["func", "#C678DD"].
type Span [2]string

// WordEntry is one line or word of a list. Text is always present; Color paints
// the whole entry, and Spans paint parts of it.
type WordEntry struct {
	Text  string
	Color string
	Spans []Span
}

func (entry *WordEntry) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil
	}
	if data[0] == '"' {
		return json.Unmarshal(data, &entry.Text)
	}

	var raw struct {
		Text   string `json:"text"`
		Color  string `json:"color"`
		Colors []Span `json:"colors"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	entry.Text = raw.Text
	entry.Color = raw.Color
	entry.Spans = raw.Colors
	return nil
}

type WordSource struct {
	Metadata Metadata
	Words    []WordEntry
}

// Generated is the text of a test together with the syntax color of every rune.
// Colors has the same length as Text; an empty color means no syntax color.
type Generated struct {
	Text   []rune
	Colors []string
}

//go:embed embedables/words/common-english.json
var commonEnglish string

//go:embed embedables/sentences/frankenstein.json
var frankensteinSentences string

//go:embed embedables/sentences/go.json
var goSentences string

//go:embed embedables/sentences/rust.json
var rustSentences string

//go:embed embedables/sentences/swift.json
var swiftSentences string

//go:embed embedables/sentences/kotlin.json
var kotlinSentences string

//go:embed embedables/sentences/clojure.json
var clojureSentences string

func init() {
	seed := time.Now().UnixNano()
	rand.Seed(seed)
}

type WordsGenerator struct {
	Count     int
	pools     map[string]string
	poolsJson map[string]WordSource
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func addEmbededSource(sources map[string]WordSource) map[string]WordSource {
	add := func(name string, raw string) {
		var source WordSource
		check(json.Unmarshal([]byte(raw), &source))
		sources[name] = source
	}

	add("Common words", commonEnglish)
	add("Frankenstein sentences", frankensteinSentences)
	add("Go", goSentences)
	add("Rust", rustSentences)
	add("Swift", swiftSentences)
	add("Kotlin", kotlinSentences)
	add("Clojure", clojureSentences)

	return sources
}

func unmarshalSources(paths []string) map[string]WordSource {
	acc := make(map[string]WordSource, len(paths))
	for _, sourceFilePath := range paths {
		var wordSource WordSource
		if strings.HasSuffix(sourceFilePath, ".json") {
			wordSource = readJsonSource(sourceFilePath)
		} else {
			wordSource = readNewLineSource(sourceFilePath)
		}

		acc[sourceFilePath] = wordSource
	}

	return acc
}

func readJsonSource(sourceFilePath string) WordSource {
	var wordSource WordSource

	fh, err := os.Open(sourceFilePath)
	defer fh.Close()
	check(err)

	decoder := json.NewDecoder(fh)
	err = decoder.Decode(&wordSource)
	check(err)

	return wordSource
}

func readNewLineSource(sourceFilePath string) WordSource {
	fh, err := os.Open(sourceFilePath)
	defer fh.Close()
	check(err)

	var lines []string
	scanner := bufio.NewScanner(fh)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	words := make([]WordEntry, 0, len(lines))
	for _, line := range lines {
		words = append(words, WordEntry{Text: line})
	}

	metadata := Metadata{
		Name:       fh.Name(),
		Size:       len(words),
		PackagedAt: "1970-01-01T00:00:00Z",
		Version:    1,
	}

	return WordSource{
		Metadata: metadata,
		Words:    words,
	}
}

func NewGenerator(paths []string) (g WordsGenerator) {
	g.Count = 300
	g.poolsJson = unmarshalSources(paths)
	g.poolsJson = addEmbededSource(g.poolsJson)

	return g
}

func (this WordsGenerator) Generate(listName string) Generated {
	source := this.poolsJson[listName]
	pool := make([]WordEntry, len(source.Words))
	copy(pool, source.Words)

	if source.Metadata.Shuffle == nil || *source.Metadata.Shuffle {
		rand.Seed(time.Now().UnixNano())
		rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	}

	takeAmount := min(this.Count, len(pool))
	if takeAmount < 0 {
		takeAmount = 0
	}
	words := pool[0:takeAmount]

	var text []rune
	var colors []string
	for idx, word := range words {
		if idx > 0 {
			text = append(text, ' ')
			colors = append(colors, "")
		}
		text = append(text, []rune(word.Text)...)
		colors = append(colors, word.runesColors()...)
	}

	return Generated{Text: text, Colors: colors}
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func validColor(color string) bool {
	return hexColor.MatchString(color)
}

func (entry WordEntry) runesColors() []string {
	runes := []rune(entry.Text)
	colors := make([]string, len(runes))

	if validColor(entry.Color) {
		for idx := range colors {
			colors[idx] = entry.Color
		}
	}

	position := 0
	for _, span := range entry.Spans {
		spanText := []rune(span[0])
		color := span[1]
		if len(spanText) == 0 || !validColor(color) {
			continue
		}

		found := indexRunes(runes, spanText, position)
		if found < 0 {
			continue
		}

		for idx := found; idx < found+len(spanText); idx++ {
			colors[idx] = color
		}
		position = found + len(spanText)
	}

	return colors
}

// indexRunes returns the first position of needle in haystack at or after from,
// or -1 when the needle is not there.
func indexRunes(haystack []rune, needle []rune, from int) int {
	if from < 0 {
		from = 0
	}
	for start := from; start+len(needle) <= len(haystack); start++ {
		match := true
		for offset := range needle {
			if haystack[start+offset] != needle[offset] {
				match = false
				break
			}
		}
		if match {
			return start
		}
	}
	return -1
}
