package shop

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// NFR-002: no database driver in the dependency graph, no outbound calls in code.
func TestNoDatabaseDriverOrOutboundCalls(t *testing.T) {
	if out, err := exec.Command("go", "list", "-deps", "ulai-demo/cmd/shop").Output(); err == nil {
		for _, pkg := range strings.Fields(string(out)) {
			if strings.HasPrefix(pkg, "database/") || strings.Contains(pkg, "sql") || strings.Contains(pkg, "mongo") || strings.Contains(pkg, "redis") {
				t.Errorf("database package in dependencies: %s", pkg)
			}
		}
	} else {
		t.Logf("go list unavailable: %v", err)
	}
	outbound := regexp.MustCompile(`http\.(Get|Post|PostForm|Head|DefaultClient|NewRequest|Client)\b|net\.Dial|net\.Lookup|\.Dial\(`)
	files, _ := filepath.Glob("../../*/*/*.go")
	more, _ := filepath.Glob("*.go")
	for _, f := range append(files, more...) {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		if m := outbound.Find(b); m != nil {
			t.Errorf("%s: outbound network call %q", f, m)
		}
	}
}

// NFR-004: each start begins from the initial state.
func TestEachStartBeginsFromInitialState(t *testing.T) {
	h := NewHandler()
	add(t, h, "c1", "sku-apple", 2)
	checkout(t, h, "c1")
	h2 := NewHandler()
	_, body, _ := do(t, h2, "GET", "/products", "")
	jsonEq(t, body, "["+apple+","+pear+","+melon+"]")
	code, b, _ := do(t, h2, "GET", "/orders/ord-1", "")
	if code != 404 || b != "" {
		t.Fatalf("got %d %q", code, b)
	}
}

// NFR-005: money is whole cents, never a decimal.
func TestMoneyIsIntegerCents(t *testing.T) {
	h := NewHandler()
	_, list, _ := do(t, h, "GET", "/products", "")
	_, cart := add(t, h, "c1", "sku-apple", 2)
	_, cart2 := add(t, h, "c1", "sku-melon", 1)
	_, order := checkout(t, h, "c1")
	money := regexp.MustCompile(`"(price_cents|line_cents|total_cents)":\s*(\S+?)[,}\]]`)
	integer := regexp.MustCompile(`^-?\d+$`)
	n := 0
	for _, body := range []string{list, cart, cart2, order} {
		for _, m := range money.FindAllStringSubmatch(body, -1) {
			n++
			if !integer.MatchString(m[2]) {
				t.Errorf("%s = %s is not an integer", m[1], m[2])
			}
		}
	}
	if n < 8 {
		t.Fatalf("only %d money values inspected", n)
	}
}
