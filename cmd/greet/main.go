// Command greet prints a greeting for a single name.
package main

import (
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
