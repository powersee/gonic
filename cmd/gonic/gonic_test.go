package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateOptionalPath(t *testing.T) {
	t.Parallel()
	got, err := validateOptionalPath("")
	require.NoError(t, err)
	require.Empty(t, got)

	dir := t.TempDir()
	got, err = validateOptionalPath(dir)
	require.NoError(t, err)
	require.Equal(t, dir, got)

	_, err = validateOptionalPath(filepath.Join(dir, "missing"))
	require.Error(t, err)

	// Music and cache paths must still be nonempty.
	_, err = validatePath("")
	require.Error(t, err)
}
