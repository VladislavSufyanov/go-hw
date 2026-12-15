package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Environment map[string]EnvValue

// EnvValue helps to distinguish between empty files and files with the first empty line.
type EnvValue struct {
	Value      string
	NeedRemove bool
}

func ReadFirstLine(filePath string) (value string, err error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer func() {
		err = errors.Join(err, file.Close())
	}()
	firstLine, err := bufio.NewReader(file).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	firstLine = strings.TrimRight(firstLine, "\n \t")
	firstLine = string(bytes.ReplaceAll([]byte(firstLine), []byte{0x00}, []byte{'\n'}))
	return firstLine, nil
}

// ReadDir reads a specified directory and returns map of env variables.
// Variables represented as files where filename is name of variable, file first line is a value.
func ReadDir(dir string) (Environment, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	envs := make(Environment, len(entries))
	for _, entry := range entries {
		if entry.Type().IsRegular() && !strings.Contains(entry.Name(), "=") {
			value, err := ReadFirstLine(filepath.Join(dir, entry.Name()))
			if err != nil {
				return nil, err
			}
			envs[entry.Name()] = EnvValue{Value: value, NeedRemove: value == ""}
		}
	}
	return envs, nil
}
