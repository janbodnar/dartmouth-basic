package main

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/janbodnar/dartmouth-basic/internal/basic"
)

func main() {
	// Report a closed stdout pipe through the same path as other write errors.
	signal.Ignore(syscall.SIGPIPE)
	os.Exit(runCLI(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func runCLI(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "session" {
		if err := runSession(stdin, stdout, stderr, "."); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	return run(args, stdout, stderr)
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 || args[0] != "run" || args[1] == "" {
		fmt.Fprintln(stderr, "usage: basic run FILE | basic session")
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
