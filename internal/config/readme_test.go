package config

import (
	"reflect"
	"testing"

	"github.com/awalvie/slurmtui/internal/keymap"
	"github.com/awalvie/slurmtui/internal/readme"
)

// TestReadmeConfigExample parses the README example with the real parser. It
// fails on a field that the parser does not know, and on a field of the file
// or of a Context that the example does not set.
func TestReadmeConfigExample(t *testing.T) {
	example := readme.CodeBlock(t, readme.Section(t, "Config"), "yaml")
	f, err := parse([]byte(example))
	if err != nil {
		t.Fatalf("README.md config example: %v", err)
	}

	for _, name := range keymap.PresetNames() {
		k, err := keymap.Preset(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.override(k); err != nil {
			t.Errorf("README.md config example: keys with the %s keymap: %v", name, err)
		}
	}

	top := map[string]bool{}
	setFields("", reflect.ValueOf(f), top)
	delete(top, "contexts")
	for name, set := range top {
		if !set {
			t.Errorf("README.md config example: the top level does not set %s", name)
		}
	}

	inContexts := map[string]bool{}
	for _, ctx := range f.contexts {
		setFields("", reflect.ValueOf(ctx), inContexts)
	}
	for name, set := range inContexts {
		if !set {
			t.Errorf("README.md config example: no context sets Context.%s", name)
		}
	}
}

// setFields records each leaf field of the struct v. A field is true when v,
// or an earlier struct recorded into the same map, sets it.
func setFields(prefix string, v reflect.Value, into map[string]bool) {
	for i := range v.NumField() {
		name := prefix + v.Type().Field(i).Name
		field := v.Field(i)
		if field.Kind() == reflect.Struct {
			setFields(name+".", field, into)
			continue
		}
		into[name] = into[name] || !field.IsZero()
	}
}
