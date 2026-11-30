//go:build unix

package search

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestALinkToAFolderIsNotSuggestedAsAFile(t *testing.T) {
	h, dir := projectWith(t, "data/table-z.csv", "real-z.txt")
	require.NoError(t, os.Symlink("data", filepath.Join(dir, "folder-z")))
	require.NoError(t, os.Symlink("real-z.txt", filepath.Join(dir, "file-z.txt")))

	status, paths := suggest(t, h, "-z")

	require.Equal(t, http.StatusOK, status)
	assert.ElementsMatch(t, []string{"data/table-z.csv", "real-z.txt", "file-z.txt"}, paths)
}
