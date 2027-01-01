// Package words has the texts of the theme and of the pages that sheaf makes,
// in the language of a site. The English text is the name of each.
package words

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// Default is the language of a site that does not say.
const Default = "en"

// Out is the script with the texts for the theme's scripts. An English site
// does not need it.
const Out = "words.js"

// Words are the texts in one language. Those it lacks are English, and so are
// all texts of a nil Words.
type Words struct {
	language string
	text     map[string]string // by the English text
}

var tag = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)

// Check says what is wrong with a language's name, as in "ar" or "pt-BR".
func Check(language string) error {
	if !tag.MatchString(language) {
		return fmt.Errorf(`language: %q is not a name such as "en", "ar", or "pt-BR"`, language)
	}
	return nil
}

// Direction is how a language is written: "ltr" or "rtl".
func Direction(language string) string {
	parts := strings.Split(strings.ToLower(language), "-")
	rtl := slices.Contains([]string{"ar", "arc", "ckb", "dv", "fa", "he", "ps", "sd", "ug", "ur", "yi"}, parts[0])
	for _, script := range parts[1:] {
		if len(script) == 4 {
			rtl = slices.Contains([]string{"arab", "hebr", "thaa", "syrc", "nkoo"}, script)
		}
	}
	if rtl {
		return "rtl"
	}
	return "ltr"
}

// Load reads the texts of a language from languages/ in the built-in theme, and
// then from the site's. "ar-EG" has those of "ar", and its own over them.
func Load(language string, builtIn, own fs.FS) (*Words, error) {
	w := &Words{language: language, text: map[string]string{}}
	// The one translation that is always whole knows every text
	known := map[string]string{}
	if _, err := toml.DecodeFS(builtIn, "languages/ar.toml", &known); err != nil {
		return nil, err
	}
	names := []string{language}
	if base, _, ok := strings.Cut(language, "-"); ok {
		names = []string{base, language}
	}
	for _, name := range names {
		for _, files := range []fs.FS{builtIn, own} {
			file := "languages/" + name + ".toml"
			texts := map[string]string{}
			_, err := toml.DecodeFS(files, file, &texts)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("%s: %w", file, err)
			}
			for text, translated := range texts {
				if _, ok := known[text]; !ok {
					return nil, fmt.Errorf("%s: unknown text %q", file, text)
				}
				w.text[text] = translated
			}
		}
	}
	return w, nil
}

// T is text in the language, with the holes, such as {n}, filled: their names
// and values follow in pairs.
func (w *Words) T(text string, holes ...string) string {
	if w != nil {
		if translated, ok := w.text[text]; ok {
			text = translated
		}
	}
	for i := 0; i+1 < len(holes); i += 2 {
		holes[i] = "{" + holes[i] + "}"
	}
	return strings.NewReplacer(holes...).Replace(text)
}

// Language is the language's name, for HTML.
func (w *Words) Language() string {
	if w == nil {
		return Default
	}
	return w.language
}

// Name is what the language calls itself. Its file has that for "English"; the
// name for HTML stands in for one that is missing.
func (w *Words) Name() string {
	name := w.T("English")
	if base, _, _ := strings.Cut(w.Language(), "-"); name == "English" && !strings.EqualFold(base, "en") {
		return w.Language()
	}
	return name
}

// Direction is how the language is written: "ltr" or "rtl".
func (w *Words) Direction() string { return Direction(w.Language()) }

// Script is the file that Out names, or nil when all texts are English.
func (w *Words) Script() []byte {
	if w == nil || len(w.text) == 0 {
		return nil
	}
	data, err := json.Marshal(w.text)
	if err != nil {
		panic(err) // a map of strings always works
	}
	return []byte("sheafWords = " + string(data) + ";\n")
}
