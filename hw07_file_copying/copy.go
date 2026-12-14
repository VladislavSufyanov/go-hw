package main

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
)

var (
	ErrUnsupportedFile       = errors.New("unsupported file")
	ErrOffsetExceedsFileSize = errors.New("offset exceeds file size")
	ErrFileIsNotRegular      = errors.New("from file is not regular")
)

type progressBar struct {
	Total   int64
	current int64
}

func (pb *progressBar) Write(p []byte) (n int, err error) {
	n = len(p)
	pb.current += int64(n)
	pb.printProgress()
	return n, nil
}

func (pb *progressBar) printProgress() {
	percent := float64(pb.current) / float64(pb.Total) * 100
	fmt.Fprintf(os.Stderr, "\rКопирование: %.1f%% (%d / %d байт)", percent, pb.current, pb.Total)
}

func Copy(fromPath, toPath string, offset, limit int64) error {
	fInfo, err := os.Stat(fromPath)
	if err != nil {
		return err
	}
	if !fInfo.Mode().IsRegular() {
		return ErrFileIsNotRegular
	}
	if fInfo.Size() <= offset {
		return ErrOffsetExceedsFileSize
	}
	fromF, err := os.Open(fromPath)
	if err != nil {
		return err
	}
	defer func() {
		err := fromF.Close()
		if err != nil {
			slog.Warn("close from file error", "err", err)
		}
	}()
	toF, err := os.Create(toPath)
	if err != nil {
		return err
	}
	defer func() {
		err := toF.Close()
		if err != nil {
			slog.Warn("close to file error", "err", err)
		}
	}()
	if offset == 0 && (fInfo.Size() <= limit || limit == 0) {
		pb := &progressBar{Total: fInfo.Size()}
		progress := io.TeeReader(fromF, pb)
		_, err := io.Copy(toF, progress)
		return err
	}
	pb := &progressBar{Total: min(fInfo.Size()-offset, limit)}
	section := io.NewSectionReader(fromF, offset, limit)
	progress := io.TeeReader(section, pb)
	_, err = io.Copy(toF, progress)
	fmt.Fprintln(os.Stderr)
	return err
}
