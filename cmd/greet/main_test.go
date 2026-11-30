package main

import (
	"bytes"
	"testing"
)

func TestRunExists(t *testing.T) {
	var out, errb bytes.Buffer
	_ = run([]string{}, &out, &errb)
}
