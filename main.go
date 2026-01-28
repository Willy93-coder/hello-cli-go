package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Error: missing name")
		fmt.Fprintln(os.Stderr, "Usage: hello <name>")
	}

	name := os.Args[1]
	fmt.Printf("Hello %s\n", name)
}
