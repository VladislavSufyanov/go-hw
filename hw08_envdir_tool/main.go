package main

import (
	"errors"
	"fmt"
	"os"
)

var ErrTooFewArgs = errors.New("too few arguments")

func run(args []string) (int, error) {
	if len(args) < 2 {
		return 0, ErrTooFewArgs
	}
	dirPath := args[0]
	envs, err := ReadDir(dirPath)
	if err != nil {
		return 0, err
	}
	return RunCmd(args[1:], envs)
}

func main() {
	exitCode, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(111)
	}
	os.Exit(exitCode)
}
