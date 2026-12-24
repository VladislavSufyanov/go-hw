package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunCmd(t *testing.T) {
	t.Run("not zero exit code", func(t *testing.T) {
		code, err := RunCmd([]string{"sh", "-c", "exit 20"}, Environment{})
		require.NoError(t, err)
		require.Equal(t, 20, code)
	})

	t.Run("executable file not found", func(t *testing.T) {
		code, err := RunCmd([]string{"not-found-command"}, Environment{})
		require.Error(t, err)
		require.Equal(t, 0, code)
	})

	t.Run("envs", func(t *testing.T) {
		t.Setenv("FOO", "FOOVALUE")
		t.Setenv("UNSET", "1234GV")
		code, err := RunCmd(
			[]string{
				"sh",
				"-c",
				"[ \"$BAR\" = \"Value\" ] && [ \"$FOO\" = \"NOTFOOVALUE\" ] && [ \"$UNSET\" = \"\" ]",
			},
			Environment{
				"BAR":   EnvValue{Value: "Value", NeedRemove: false},
				"FOO":   EnvValue{Value: "NOTFOOVALUE", NeedRemove: false},
				"UNSET": EnvValue{Value: "", NeedRemove: true},
			},
		)
		require.NoError(t, err)
		require.Equal(t, 0, code)
	})
}
