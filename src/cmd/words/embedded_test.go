package words

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var codeSets = []string{"go.json", "rust.json", "swift.json", "kotlin.json", "clojure.json"}

func isCodeSet(path string) bool {
	name := filepath.Base(path)
	for _, codeSet := range codeSets {
		if codeSet == name {
			return true
		}
	}
	return false
}

func TestEmbeddedSetsValid(t *testing.T) {
	paths, err := filepath.Glob("embedables/*/*.json")
	if err != nil {
		t.Fatalf("glob datasets: %v", err)
	}
	if len(paths) == 0 {
		t.Fatal("no embedded datasets found")
	}

	for _, path := range paths {
		path := path
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}

			var source WordSource
			if err := json.Unmarshal(data, &source); err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}

			if source.Metadata.Size != len(source.Words) {
				t.Fatalf("metadata.size is %d, but the file has %d entries", source.Metadata.Size, len(source.Words))
			}

			colored := false
			for idx, entry := range source.Words {
				if entry.Text == "" {
					t.Fatalf("entry %d is empty", idx)
				}
				if entry.Color != "" {
					if !validColor(entry.Color) {
						t.Fatalf("entry %d has invalid color %q", idx, entry.Color)
					}
					colored = true
				}

				runes := []rune(entry.Text)
				position := 0
				for _, span := range entry.Spans {
					if span[0] == "" {
						t.Fatalf("entry %d has an empty span", idx)
					}
					if !validColor(span[1]) {
						t.Fatalf("entry %d has invalid span color %q", idx, span[1])
					}
					found := indexRunes(runes, []rune(span[0]), position)
					if found < 0 {
						t.Fatalf("entry %d: span %q is not found after position %d in %q", idx, span[0], position, entry.Text)
					}
					position = found + len([]rune(span[0]))
					colored = true
				}
			}

			if isCodeSet(path) && !colored {
				t.Fatalf("%s has no colors", path)
			}
		})
	}
}

func TestEmbeddedCodeSetsDoNotShuffle(t *testing.T) {
	for _, name := range codeSets {
		name := name
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("embedables/sentences", name))
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}

			var source WordSource
			if err := json.Unmarshal(data, &source); err != nil {
				t.Fatalf("parse %s: %v", name, err)
			}
			if source.Metadata.Shuffle == nil || *source.Metadata.Shuffle {
				t.Fatalf("code set %s must set shuffle:false", name)
			}
		})
	}
}

func TestEmbeddedLanguageSetsGenerate(t *testing.T) {
	generator := NewGenerator(nil)
	generator.Count = 5

	for _, name := range []string{"Go", "Rust", "Swift", "Kotlin", "Clojure"} {
		got := generator.Generate(name)
		if len(got.Text) == 0 {
			t.Fatalf("%s generated no text", name)
		}
		if len(got.Colors) != len(got.Text) {
			t.Fatalf("%s: colors length %d does not match text length %d", name, len(got.Colors), len(got.Text))
		}

		colored := 0
		for _, color := range got.Colors {
			if color != "" {
				colored++
			}
		}
		if colored == 0 {
			t.Fatalf("%s generated text without syntax colors", name)
		}

		if !strings.HasPrefix(string(got.Text), firstLine(t, name)) {
			t.Fatalf("%s did not keep the file order: %q", name, string(got.Text))
		}
	}
}

func firstLine(t *testing.T, name string) string {
	t.Helper()

	files := map[string]string{
		"Go":      "go.json",
		"Rust":    "rust.json",
		"Swift":   "swift.json",
		"Kotlin":  "kotlin.json",
		"Clojure": "clojure.json",
	}
	data, err := os.ReadFile(filepath.Join("embedables/sentences", files[name]))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}

	var source WordSource
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	if len(source.Words) == 0 {
		t.Fatalf("%s is empty", name)
	}
	return source.Words[0].Text
}
