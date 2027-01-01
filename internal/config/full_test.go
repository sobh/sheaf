package config

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func loadText(t *testing.T, text string) Config {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, File), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(root)
	if err != nil {
		t.Fatalf("%v in:\n%s", err, text)
	}
	return c
}

// The file can go into any site: it changes nothing until a key is in use.
func TestFullChangesNothing(t *testing.T) {
	if got := loadText(t, Full(nil)); !reflect.DeepEqual(got, Default()) {
		t.Errorf("got %+v, want the defaults", got)
	}
}

// Every key works when the # before it is taken off.
func TestFullWithItsKeys(t *testing.T) {
	on := regexp.MustCompile(`(?m)^#([a-z\[])`).ReplaceAllString(Full(nil), "$1")
	if got, want := loadText(t, on), loadText(t, full); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestFullSets(t *testing.T) {
	title := "a \"b\" \\ $1 \u0645\u0648\u0642\u0639\x07"
	text := Full(map[string]string{"title": title, "content": "content"})
	want := Default()
	want.Title, want.Content = title, "content"
	if got := loadText(t, text); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if strings.Count(text, "\n") != strings.Count(Full(nil), "\n") {
		t.Error("the other lines changed")
	}
}
