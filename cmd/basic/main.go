package main

import (
	"fmt"
	"io"
	"os"

	"github.com/janbodnar/dartmouth-basic"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	if len(args) != 2 || args[0] != "run" || args[1] == "" {
		fmt.Fprintln(stderr, "usage: basic run FILE")
		return 2
	}

	filename := args[1]
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer file.Close()

	if _, err := basic.Parse(filename, file); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
