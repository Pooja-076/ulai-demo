// Command greet prints a greeting for a single name.
package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 {
		fmt.Fprintf(stdout, "Hello, %s\n", args[0])
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
