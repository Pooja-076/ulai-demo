package main

import (
	"bytes"
	"testing"
)

func TestRunExists(t *testing.T) {
	var out, errb bytes.Buffer
	_ = run([]string{}, &out, &errb)
}

func TestGreetsSingleName(t *testing.T) {
	for _, name := range []string{"Ada", "Grace"} {
		var out, errb bytes.Buffer
		code := run([]string{name}, &out, &errb)
		if code != 0 {
			t.Errorf("%s: exit = %d, want 0", name, code)
		}
		if want := "Hello, " + name + "\n"; out.String() != want {
			t.Errorf("%s: stdout = %q, want %q", name, out.String(), want)
		}
		if errb.Len() != 0 {
			t.Errorf("%s: stderr = %q, want empty", name, errb.String())
		}
	}
}
