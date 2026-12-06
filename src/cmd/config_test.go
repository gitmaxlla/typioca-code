package cmd

import "testing"

func TestDefaultConfigRegistersLanguageSets(t *testing.T) {
	config := defaultConfig()

	registered := make(map[string]EmbededWordList, len(config.EmbededWordLists))
	for _, list := range config.EmbededWordLists {
		registered[list.Name] = list
	}

	for _, name := range []string{"Go", "Rust", "Swift", "Kotlin", "Clojure"} {
		list, ok := registered[name]
		if !ok {
			t.Fatalf("embedded list %q is not registered", name)
		}
		if !list.IsSentences {
			t.Fatalf("%q is not registered as a sentence list", name)
		}
		if !list.Enabled {
			t.Fatalf("%q is registered but disabled", name)
		}
	}
}
