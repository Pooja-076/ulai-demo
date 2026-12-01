package shop

import "testing"

func TestAddr(t *testing.T) {
	if got := Addr(""); got != ":9200" {
		t.Fatalf("default: got %q, want :9200", got)
	}
	if got := Addr("8123"); got != ":8123" {
		t.Fatalf("PORT=8123: got %q", got)
	}
}
