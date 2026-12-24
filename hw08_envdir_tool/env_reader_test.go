package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadDir(t *testing.T) {
	t.Run("no directory", func(t *testing.T) {
		env, err := ReadDir(filepath.Join(t.TempDir(), "no_dir_abc"))
		require.Nil(t, env)
		require.Error(t, err)
	})

	t.Run("empty directory", func(t *testing.T) {
		env, err := ReadDir(t.TempDir())
		require.NoError(t, err)
		require.NotNil(t, env)
		require.Len(t, env, 0)
	})

	t.Run("testdata env", func(t *testing.T) {
		reqMap := Environment{
			"BAR":   {Value: "bar", NeedRemove: false},
			"EMPTY": {Value: "", NeedRemove: true},
			"FOO":   {Value: "   foo\nwith new line", NeedRemove: false},
			"HELLO": {Value: "\"hello\"", NeedRemove: false},
			"UNSET": {Value: "", NeedRemove: true},
		}
		env, err := ReadDir(filepath.Join("testdata", "env"))
		require.NoError(t, err)
		require.Equal(t, env, reqMap)
	})
}
