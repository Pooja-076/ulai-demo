package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var binPath string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "greet-test")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binPath = filepath.Join(dir, "greet")
	if out, err := exec.Command("go", "build", "-o", binPath, ".").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build failed: %v\n%s", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestProgramRuns(t *testing.T) {
	if err := exec.Command(binPath, "Ada").Run(); err != nil {
		t.Fatalf("greet Ada failed to run: %v", err)
	}
}

func run(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(binPath, args...)
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	err := cmd.Run()
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run failed: %v", err)
		}
		code = ee.ExitCode()
	}
	return so.String(), se.String(), code
}

func TestGreetsSingleName(t *testing.T) {
	stdout, _, code := run(t, "Ada")
	if stdout != "Hello, Ada\n" || code != 0 {
		t.Fatalf("got stdout %q code %d, want %q code 0", stdout, code, "Hello, Ada\n")
	}
}

func TestNoArgsPrintsUsageAndExits2(t *testing.T) {
	stdout, stderr, code := run(t)
	if stdout != "" || stderr != "usage: greet <name>\n" || code != 2 {
		t.Fatalf("got stdout %q stderr %q code %d, want empty, usage line, 2", stdout, stderr, code)
	}
}

func TestUsesNoNetworkOrDatabasePackages(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for _, pkg := range strings.Fields(string(out)) {
		if pkg == "net" || strings.HasPrefix(pkg, "net/") || strings.HasPrefix(pkg, "database/") {
			t.Errorf("program depends on %s", pkg)
		}
	}
}

func TestGreetsWithEmptyEnvironment(t *testing.T) {
	cmd := exec.Command(binPath, "Ada")
	cmd.Env = []string{}
	out, err := cmd.Output()
	if err != nil || string(out) != "Hello, Ada\n" {
		t.Fatalf("got %q err %v", out, err)
	}
}
