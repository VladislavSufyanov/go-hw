package main

import (
	"errors"
	"os"
	"os/exec"
)

// RunCmd runs a command + arguments (cmd) with environment variables from env.
func RunCmd(cmd []string, env Environment) (returnCode int, err error) {
	program := cmd[0]
	execCmd := exec.Command(program, cmd[1:]...)
	for k, v := range env {
		if v.NeedRemove {
			err := os.Unsetenv(k)
			if err != nil {
				return 0, err
			}
		} else {
			err := os.Setenv(k, v.Value)
			if err != nil {
				return 0, err
			}
		}
	}
	execCmd.Stderr, execCmd.Stdout, execCmd.Stdin = os.Stderr, os.Stdout, os.Stdin
	err = execCmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}
		return 0, err
	}
	return 0, nil
}
