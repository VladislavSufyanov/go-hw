package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCopy(t *testing.T) {
	toFileName := "copy-test-out.txt"

	t.Run("file is not regular", func(t *testing.T) {
		tempDir := t.TempDir()
		toPath := filepath.Join(tempDir, toFileName)
		err := Copy("/dev/urandom", toPath, 0, 0)
		require.ErrorIs(t, err, ErrFileIsNotRegular)
		_, err = os.Stat(toPath)
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("file does not exists", func(t *testing.T) {
		tempDir := t.TempDir()
		toPath := filepath.Join(tempDir, toFileName)
		err := Copy(filepath.Join(tempDir, "testcopynotexists.txt"), toPath, 0, 0)
		require.ErrorIs(t, err, os.ErrNotExist)
		_, err = os.Stat(toPath)
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("offset bigger than file size", func(t *testing.T) {
		tempDir := t.TempDir()
		toPath := filepath.Join(tempDir, toFileName)
		fromPath := filepath.Join("testdata", "input.txt")
		fromInfo, err := os.Stat(fromPath)
		require.NoError(t, err, "error getting stat of input.txt")
		err = Copy(fromPath, toPath, fromInfo.Size(), 0)
		require.ErrorIs(t, err, ErrOffsetExceedsFileSize)
		_, err = os.Stat(toPath)
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	cases := []struct {
		name           string
		offset         int64
		limit          int64
		correctResPath string
	}{
		{"offset 0 limit 0", 0, 0, filepath.Join("testdata", "out_offset0_limit0.txt")},
		{"offset 0 limit 10", 0, 10, filepath.Join("testdata", "out_offset0_limit10.txt")},
		{"offset 0 limit 0", 0, 1000, filepath.Join("testdata", "out_offset0_limit1000.txt")},
		{"offset 0 limit 0", 0, 10000, filepath.Join("testdata", "out_offset0_limit10000.txt")},
		{"offset 0 limit 0", 100, 1000, filepath.Join("testdata", "out_offset100_limit1000.txt")},
		{"offset 0 limit 0", 6000, 1000, filepath.Join("testdata", "out_offset6000_limit1000.txt")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tempDir := t.TempDir()
			toPath := filepath.Join(tempDir, toFileName)
			fromPath := filepath.Join("testdata", "input.txt")
			err := Copy(fromPath, toPath, c.offset, c.limit)
			require.NoError(t, err, "error Copy")
			toBytes, err := os.ReadFile(toPath)
			require.NoError(t, err, "error read toPath file")
			correctBytes, err := os.ReadFile(c.correctResPath)
			require.NoError(t, err, "error read correctResPath file")
			require.Equal(t, toBytes, correctBytes)
		})
	}
}
