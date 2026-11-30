package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: greet <name>")
		os.Exit(2)
	}
	fmt.Printf("Hello, %s\n", os.Args[1])
}
