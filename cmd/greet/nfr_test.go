package main

import (
	"os/exec"
	"strings"
	"testing"
)

// The program must use no network or database: none of those packages may be
// among its dependencies.
func TestNoNetworkOrDatabaseDependencies(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for _, pkg := range strings.Fields(string(out)) {
		if pkg == "net" || strings.HasPrefix(pkg, "net/") || strings.HasPrefix(pkg, "database/") {
			t.Errorf("forbidden dependency %q", pkg)
		}
	}
}
