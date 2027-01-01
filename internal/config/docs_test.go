package config

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"github.com/BurntSushi/toml"
)

// TestDocsExampleHasEveryKey: the full example in the documentation is a good
// sheaf.toml, and sets every key that sheaf knows.
func TestDocsExampleHasEveryKey(t *testing.T) {
	page, err := os.ReadFile("../../docs/content/reference/configuration.md")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile("(?ms)^## \\S+ Full example$.*?^```toml\n(.*?)^```$").FindSubmatch(page)
	if m == nil {
		t.Fatal("configuration.md has no full example")
	}
	if string(m[1]) != full {
		t.Error("the example in configuration.md is not full.toml, which sheaf config prints")
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, File), m[1], 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(root); err != nil {
		t.Error(err)
	}
	var c Config
	md, err := toml.Decode(string(m[1]), &c)
	if err != nil {
		t.Fatal(err)
	}
	var check func(typ reflect.Type, prefix ...string)
	check = func(typ reflect.Type, prefix ...string) {
		for i := range typ.NumField() {
			f := typ.Field(i)
			key := append(prefix[:len(prefix):len(prefix)], f.Tag.Get("toml"))
			if !md.IsDefined(key...) {
				t.Errorf("the example in configuration.md lacks %v", key)
			}
			if f.Type.Kind() == reflect.Struct {
				check(f.Type, key...)
			}
		}
	}
	check(reflect.TypeFor[Config]())
}

// TestManPageHasEveryKey: so does the manual page.
func TestManPageHasEveryKey(t *testing.T) {
	page, err := os.ReadFile("../man/sheaf.toml.5")
	if err != nil {
		t.Fatal(err)
	}
	var check func(typ reflect.Type)
	check = func(typ reflect.Type) {
		for i := range typ.NumField() {
			f := typ.Field(i)
			key := f.Tag.Get("toml")
			if !regexp.MustCompile(`(?m)^\.(It|Ss) (Ic )?\[*` + key + `\b`).Match(page) {
				t.Errorf("sheaf.toml.5 lacks %s", key)
			}
			typ := f.Type
			if typ.Kind() == reflect.Slice {
				typ = typ.Elem()
			}
			if typ.Kind() == reflect.Struct {
				check(typ)
			}
		}
	}
	check(reflect.TypeFor[Config]())
}
