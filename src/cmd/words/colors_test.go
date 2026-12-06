package words

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeJSONList(t *testing.T, body string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "list.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write JSON list: %v", err)
	}
	return path
}

func generateJSON(t *testing.T, body string, count int) Generated {
	t.Helper()

	path := writeJSONList(t, body)
	generator := NewGenerator([]string{path})
	generator.Count = count
	return generator.Generate(path)
}

func colorAt(t *testing.T, generated Generated, word string) string {
	t.Helper()

	start := strings.Index(string(generated.Text), word)
	if start < 0 {
		t.Fatalf("%q is not in %q", word, string(generated.Text))
	}
	if start >= len(generated.Colors) {
		t.Fatalf("no color entry for %q", word)
	}
	return generated.Colors[start]
}

func TestParseWordEntry(t *testing.T) {
	raw := `{
		"metadata": {"name": "mixed", "size": 4, "version": 1, "shuffle": false},
		"words": [
			"plain",
			{"text": "whole", "color": "#112233"},
			{"text": "func main", "colors": [["func", "#445566"]]},
			{"text": "both", "color": "#111111", "colors": [["both", "#222222"]]}
		]
	}`

	var source WordSource
	if err := json.Unmarshal([]byte(raw), &source); err != nil {
		t.Fatalf("unmarshal word source: %v", err)
	}
	if len(source.Words) != 4 {
		t.Fatalf("expected four entries, got %d", len(source.Words))
	}
	if source.Words[0].Text != "plain" || source.Words[0].Color != "" {
		t.Fatalf("plain string parsed as %+v", source.Words[0])
	}
	if source.Words[1].Text != "whole" || source.Words[1].Color != "#112233" {
		t.Fatalf("whole-entry color parsed as %+v", source.Words[1])
	}
	if len(source.Words[2].Spans) != 1 || source.Words[2].Spans[0] != (Span{"func", "#445566"}) {
		t.Fatalf("spans parsed as %+v", source.Words[2])
	}
	if source.Words[3].Color != "#111111" || len(source.Words[3].Spans) != 1 {
		t.Fatalf("color and spans parsed as %+v", source.Words[3])
	}
}

func TestGenerateColorless(t *testing.T) {
	got := generateJSON(t, `{"metadata": {"shuffle": false}, "words": ["alpha", "beta", "gamma"]}`, 3)

	if string(got.Text) != "alpha beta gamma" {
		t.Fatalf("expected joined text, got %q", string(got.Text))
	}
	if len(got.Colors) != len(got.Text) {
		t.Fatalf("colors length %d does not match text length %d", len(got.Colors), len(got.Text))
	}
	for idx, color := range got.Colors {
		if color != "" {
			t.Fatalf("rune %d has unexpected color %q", idx, color)
		}
	}
}

func TestGenerateWholeEntryColor(t *testing.T) {
	got := generateJSON(t, `{
		"metadata": {"shuffle": false},
		"words": [
			{"text": "func", "color": "#112233"},
			"x"
		]
	}`, 2)

	if colorAt(t, got, "func") != "#112233" {
		t.Fatalf("whole entry is not colored: %v", got.Colors)
	}
	if got.Colors[len("func")] != "" {
		t.Fatalf("separator between entries must not be colored")
	}
	if got.Colors[len("func x")-1] != "" {
		t.Fatalf("uncolored entry received a color")
	}
}

func TestGenerateSpansInOrder(t *testing.T) {
	got := generateJSON(t, `{
		"metadata": {"shuffle": false},
		"words": [
			{"text": "{ } { }", "colors": [["{", "#111111"], ["}", "#222222"], ["{", "#333333"], ["}", "#444444"]]}
		]
	}`, 1)

	want := []string{"#111111", "", "#222222", "", "#333333", "", "#444444"}
	if strings.Join(got.Colors, ",") != strings.Join(want, ",") {
		t.Fatalf("unexpected colors %v, want %v", got.Colors, want)
	}
}

func TestGenerateSpanNotFound(t *testing.T) {
	got := generateJSON(t, `{
		"metadata": {"shuffle": false},
		"words": [
			{"text": "func main", "colors": [["nope", "#111111"], ["func", "#222222"]]}
		]
	}`, 1)

	if colorAt(t, got, "func") != "#222222" {
		t.Fatalf("span after a missing span was not applied: %v", got.Colors)
	}
}

func TestGenerateSpanWithSpaces(t *testing.T) {
	got := generateJSON(t, `{
		"metadata": {"shuffle": false},
		"words": [
			{"text": "print(\"hello world\")", "colors": [["\"hello world\"", "#98C379"]]}
		]
	}`, 1)

	if colorAt(t, got, "\"hello world\"") != "#98C379" {
		t.Fatalf("string literal with spaces was not colored")
	}
	if got.Colors[len("print(")+1] != "#98C379" {
		t.Fatalf("space inside the literal lost its color")
	}
}

func TestGenerateBadHex(t *testing.T) {
	got := generateJSON(t, `{
		"metadata": {"shuffle": false},
		"words": [
			{"text": "broken", "color": "#zzzzzz"},
			{"text": "short", "colors": [["short", "#12345"]]}
		]
	}`, 2)

	if string(got.Text) != "broken short" {
		t.Fatalf("text changed: %q", string(got.Text))
	}
	for idx, color := range got.Colors {
		if color != "" {
			t.Fatalf("invalid hex produced color %q at %d", color, idx)
		}
	}
}

func TestGenerateShuffleKeepsPairing(t *testing.T) {
	var entries []string
	want := make(map[string]string)
	for i := 0; i < 10; i++ {
		word := fmt.Sprintf("word%d", i)
		color := fmt.Sprintf("#00000%d", i)
		want[word] = color
		entries = append(entries, fmt.Sprintf(`{"text": %q, "color": %q}`, word, color))
	}

	body := `{"words": [` + strings.Join(entries, ",") + `]}`
	path := writeJSONList(t, body)
	generator := NewGenerator([]string{path})
	generator.Count = 10

	for run := 0; run < 50; run++ {
		got := generator.Generate(path)
		words := strings.Fields(string(got.Text))
		if len(words) != 10 {
			t.Fatalf("run %d: expected ten words, got %d", run, len(words))
		}
		for _, word := range words {
			if color := colorAt(t, got, word); color != want[word] {
				t.Fatalf("run %d: %q has color %q, want %q", run, word, color, want[word])
			}
		}
	}
}

func TestGenerateNoShuffleKeepsOrder(t *testing.T) {
	got := generateJSON(t, `{
		"metadata": {"shuffle": false},
		"words": ["alpha", "beta", "gamma"]
	}`, 2)

	if string(got.Text) != "alpha beta" {
		t.Fatalf("shuffle:false changed order: %q", string(got.Text))
	}
}

func TestGenerateCountTakesPrefix(t *testing.T) {
	got := generateJSON(t, `{
		"metadata": {"shuffle": false},
		"words": [
			{"text": "one", "color": "#111111"},
			{"text": "two", "color": "#222222"},
			{"text": "three", "color": "#333333"}
		]
	}`, 2)

	if string(got.Text) != "one two" {
		t.Fatalf("expected the first two entries, got %q", string(got.Text))
	}
	if colorAt(t, got, "two") != "#222222" {
		t.Fatalf("prefix lost the color of the second entry")
	}
}

func TestSuccessDataset(t *testing.T) {
	generator := NewGenerator([]string{"testdata/fr9-success.json"})
	generator.Count = 3
	got := generator.Generate("testdata/fr9-success.json")

	if !strings.HasPrefix(string(got.Text), "func main() {") {
		t.Fatalf("unexpected text: %q", string(got.Text))
	}
	if colorAt(t, got, "func") != "#C678DD" {
		t.Fatalf("keyword func is not colored")
	}
	if colorAt(t, got, "main") != "#61AFEF" {
		t.Fatalf("function main is not colored")
	}
	if colorAt(t, got, "\"hi\"") != "#98C379" {
		t.Fatalf("string literal is not colored")
	}
}

func TestErrorDataset(t *testing.T) {
	generator := NewGenerator([]string{"testdata/fr9-error.json"})
	generator.Count = 3
	got := generator.Generate("testdata/fr9-error.json")

	if string(got.Text) != "func broken return \"x\" }" {
		t.Fatalf("text changed: %q", string(got.Text))
	}
	if colorAt(t, got, "func") != "" {
		t.Fatalf("invalid whole-entry color was applied")
	}
	if colorAt(t, got, "\"x\"") != "#98C379" {
		t.Fatalf("valid span after a missing span was not applied")
	}
}
