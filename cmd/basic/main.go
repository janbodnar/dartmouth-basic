package main

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/janbodnar/dartmouth-basic"
)

func main() {
	// Report a closed stdout pipe through the same path as other write errors.
	signal.Ignore(syscall.SIGPIPE)
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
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
	program, err := basic.Parse(filename, file)
	closeErr := file.Close()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if closeErr != nil {
		fmt.Fprintln(stderr, closeErr)
		return 1
	}
	if err := program.Run(stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
