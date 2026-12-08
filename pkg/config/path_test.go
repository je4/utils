package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFullPath(t *testing.T) {
	cwd, err := os.Getwd()
	require.NoError(t, err)
	home, err := os.UserHomeDir()
	require.NoError(t, err)

	t.Run("empty string returns current working directory", func(t *testing.T) {
		res, err := FullPath("")
		require.NoError(t, err)
		assert.Equal(t, filepath.ToSlash(cwd), res)
	})

	t.Run("whitespace string returns current working directory", func(t *testing.T) {
		res, err := FullPath("   ")
		require.NoError(t, err)
		assert.Equal(t, filepath.ToSlash(cwd), res)
	})

	t.Run("tilde alone expands to home directory", func(t *testing.T) {
		res, err := FullPath("~")
		require.NoError(t, err)
		assert.Equal(t, filepath.ToSlash(home), res)
	})

	t.Run("tilde with slash expands to home subpath", func(t *testing.T) {
		res, err := FullPath("~/my_configs")
		require.NoError(t, err)
		expected := filepath.ToSlash(filepath.Join(home, "my_configs"))
		assert.Equal(t, expected, res)
	})

	t.Run("tilde with backslash expands to home subpath", func(t *testing.T) {
		res, err := FullPath(`~\my_configs`)
		require.NoError(t, err)
		expected := filepath.ToSlash(filepath.Join(home, "my_configs"))
		assert.Equal(t, expected, res)
	})

	t.Run("relative path resolves against cwd", func(t *testing.T) {
		res, err := FullPath("sub/folder")
		require.NoError(t, err)
		expected := filepath.ToSlash(filepath.Join(cwd, "sub/folder"))
		assert.Equal(t, expected, res)
	})

	t.Run("dot relative path resolves to cwd", func(t *testing.T) {
		res, err := FullPath(".")
		require.NoError(t, err)
		assert.Equal(t, filepath.ToSlash(cwd), res)
	})

	t.Run("absolute forward slash path", func(t *testing.T) {
		res, err := FullPath("/var/log/app")
		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(res, "/") || strings.Contains(res, ":/"))
	})
}

func TestPath_TextMarshaling(t *testing.T) {
	os.Setenv("TEST_PATH_ENV", "env_dir")
	defer os.Unsetenv("TEST_PATH_ENV")

	var p Path
	err := p.UnmarshalText([]byte("./%%TEST_PATH_ENV%%/sub"))
	require.NoError(t, err)

	cwd, err := os.Getwd()
	require.NoError(t, err)
	expected := filepath.ToSlash(filepath.Join(cwd, "env_dir/sub"))
	assert.Equal(t, Path(expected), p)
	assert.Equal(t, expected, p.String())
	assert.Equal(t, expected, p.Value())
	assert.Equal(t, filepath.FromSlash(expected), p.Filepath())

	textBytes, err := p.MarshalText()
	require.NoError(t, err)
	assert.Equal(t, expected, string(textBytes))
}
