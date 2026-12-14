package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSaveJSONReplacesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	require.NoError(t, SaveJSON(path, map[string]int{"port": 8080}))
	before, err := os.Stat(path)
	require.NoError(t, err)

	require.NoError(t, SaveJSON(path, map[string]int{"port": 80}))
	after, err := os.Stat(path)
	require.NoError(t, err)
	require.False(t, os.SameFile(before, after), "must replace the file instead of truncating it")
	if runtime.GOOS != "windows" {
		require.Equal(t, os.FileMode(0o600), before.Mode().Perm())
		require.Equal(t, os.FileMode(0o600), after.Mode().Perm())
	}
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "{\n    \"port\": 80\n}", string(got))
}

func TestSaveJSONMarshalError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	const original = `{"port": 8080}`
	require.NoError(t, os.WriteFile(path, []byte(original), 0o600))

	var unsupported *json.UnsupportedTypeError
	require.ErrorAs(t, SaveJSON(path, make(chan int)), &unsupported)
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, original, string(got))

	missing := filepath.Join(dir, "missing.json")
	require.ErrorAs(t, SaveJSON(missing, make(chan int)), &unsupported)
	require.NoFileExists(t, missing)
}

func TestSaveJSONMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "config.json")
	require.ErrorIs(t, SaveJSON(path, 42), os.ErrNotExist)
}

func TestSaveJSONRenameErrorRemovesTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	require.NoError(t, os.Mkdir(path, 0o700))

	var renameErr *os.LinkError
	require.ErrorAs(t, SaveJSON(path, 42), &renameErr)
	require.DirExists(t, path)
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
}
