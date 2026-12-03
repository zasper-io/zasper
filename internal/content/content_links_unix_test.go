//go:build unix

package content

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zasper-io/zasper/internal/models"
)

func TestSavingALinkedFileKeepsTheLink(t *testing.T) {
	project, projectDir := testProject(t)
	target := filepath.Join(projectDir, "real.txt")
	link := filepath.Join(projectDir, "link.txt")
	require.NoError(t, os.WriteFile(target, []byte("before"), 0o644))
	require.NoError(t, os.Symlink("real.txt", link))

	_, err := project.UpdateContent("link.txt", "file", "text", "after")
	require.NoError(t, err)

	info, err := os.Lstat(link)
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink, "the link was replaced by a regular file")
	written, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, "after", string(written))
}

func TestALinkOutOfTheProjectIsSavedThrough(t *testing.T) {
	project, projectDir := testProject(t)
	outside := filepath.Join(t.TempDir(), "outside.txt")
	require.NoError(t, os.WriteFile(outside, []byte("before"), 0o644))
	link := filepath.Join(projectDir, "link.txt")
	require.NoError(t, os.Symlink(outside, link))

	_, err := project.UpdateContent("link.txt", "file", "text", "after")
	require.NoError(t, err)

	info, err := os.Lstat(link)
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink, "the link was replaced by a regular file")
	written, err := os.ReadFile(outside)
	require.NoError(t, err)
	assert.Equal(t, "after", string(written))
}

// projectWithLinks lays out a project holding `data/table.csv`, `inside` linked to `data`, and
// `outside` linked to a folder elsewhere holding `secret.txt`. It answers the project, its directory
// and the outside folder.
func projectWithLinks(t *testing.T) (Project, string, string) {
	t.Helper()
	project, projectDir := testProject(t)
	require.NoError(t, os.Mkdir(filepath.Join(projectDir, "data"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "data", "table.csv"), []byte("a,b"), 0o644))
	require.NoError(t, os.Symlink("data", filepath.Join(projectDir, "inside")))

	elsewhere := filepath.Join(t.TempDir(), "elsewhere")
	require.NoError(t, os.Mkdir(elsewhere, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(elsewhere, "secret.txt"), []byte("private"), 0o644))
	require.NoError(t, os.Symlink(elsewhere, filepath.Join(projectDir, "outside")))
	return project, projectDir, elsewhere
}

func listing(t *testing.T, project Project, path string) map[string]models.ContentModel {
	t.Helper()
	model, err := project.GetContent(path, "directory", "")
	require.NoError(t, err)
	entries := map[string]models.ContentModel{}
	for _, entry := range model.Content.([]models.ContentModel) {
		entries[entry.Name] = entry
	}
	return entries
}

func TestALinkToAFolderIsListedAsAFolder(t *testing.T) {
	project, projectDir, elsewhere := projectWithLinks(t)
	require.NoError(t, os.Symlink("gone", filepath.Join(projectDir, "broken")))

	entries := listing(t, project, "")

	assert.Equal(t, "directory", entries["inside"].ContentType)
	assert.Equal(t, "data", entries["inside"].Link)
	assert.Equal(t, "directory", entries["outside"].ContentType)
	assert.Equal(t, elsewhere, entries["outside"].Link)
	assert.Equal(t, "file", entries["broken"].ContentType, "a broken link points at nothing")
	assert.Empty(t, entries["data"].Link)
}

func TestALinkToAFolderInsideTheProjectOpens(t *testing.T) {
	project, _, _ := projectWithLinks(t)

	entries := listing(t, project, "inside")

	assert.Equal(t, "inside/table.csv", entries["table.csv"].Path)
}

func TestALinkToAFolderOutsideTheProjectOpens(t *testing.T) {
	project, _, _ := projectWithLinks(t)

	entries := listing(t, project, "outside")

	assert.Equal(t, "outside/secret.txt", entries["secret.txt"].Path)
	model, err := project.GetContent("outside/secret.txt", "file", "")
	require.NoError(t, err)
	assert.Equal(t, "private", model.Content)
}

func TestALinkToAFolderOutsideTheProjectIsWrittenThrough(t *testing.T) {
	project, projectDir, elsewhere := projectWithLinks(t)
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "notes.txt"), []byte("n"), 0o644))

	created, err := project.createContent(ContentPayload{ParentDir: "outside", ContentType: "file"})
	require.NoError(t, err)
	_, err = project.uploadContent("outside", "new/upload.txt", false, strings.NewReader("u"))
	require.NoError(t, err)
	_, err = project.UpdateContent("outside/secret.txt", "file", "text", "saved")
	require.NoError(t, err)
	require.NoError(t, project.moveContent("notes.txt", "outside/notes.txt"))

	assert.FileExists(t, filepath.Join(elsewhere, created.Name))
	assert.FileExists(t, filepath.Join(elsewhere, "new", "upload.txt"))
	assert.FileExists(t, filepath.Join(elsewhere, "notes.txt"))
	written, err := os.ReadFile(filepath.Join(elsewhere, "secret.txt"))
	require.NoError(t, err)
	assert.Equal(t, "saved", string(written))
}

func TestALinkToAFolderInsideTheProjectIsWrittenThrough(t *testing.T) {
	project, projectDir, _ := projectWithLinks(t)

	created, err := project.createContent(ContentPayload{ParentDir: "inside", ContentType: "file"})
	require.NoError(t, err)

	assert.FileExists(t, filepath.Join(projectDir, "data", created.Name))
}

func TestDeletingOrRenamingALinkToAFolderLeavesTheFolder(t *testing.T) {
	project, projectDir, elsewhere := projectWithLinks(t)

	require.NoError(t, project.moveContent("outside", "renamed"))
	require.NoError(t, project.deleteFile("renamed"))
	require.NoError(t, project.deleteFile("inside"))

	assert.FileExists(t, filepath.Join(elsewhere, "secret.txt"))
	assert.FileExists(t, filepath.Join(projectDir, "data", "table.csv"))
	assert.NoFileExists(t, filepath.Join(projectDir, "renamed"))
}

func TestAnEditThroughALinkKeepsTheLink(t *testing.T) {
	project, projectDir := testProject(t)
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "real.txt"), []byte("before"), 0o644))
	require.NoError(t, os.Symlink("real.txt", filepath.Join(projectDir, "link.txt")))

	_, err := project.applyFileEdits(FileEdits{Path: "link.txt", Edits: []TextEdit{
		{Start: Position{Line: 0, Character: 0}, End: Position{Line: 0, Character: 6}, NewText: "after"},
	}})
	require.NoError(t, err)

	info, err := os.Lstat(filepath.Join(projectDir, "link.txt"))
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink, "the link was replaced by a regular file")
	written, err := os.ReadFile(filepath.Join(projectDir, "real.txt"))
	require.NoError(t, err)
	assert.Equal(t, "after", string(written))
}

func TestAFileIsReadThroughALinkWhereverItPoints(t *testing.T) {
	project, projectDir, elsewhere := projectWithLinks(t)
	require.NoError(t, os.Symlink(filepath.Join("data", "table.csv"), filepath.Join(projectDir, "table.csv")))
	require.NoError(t, os.Symlink(filepath.Join(elsewhere, "secret.txt"), filepath.Join(projectDir, "secret.txt")))

	for path, want := range map[string]string{"table.csv": "a,b", "inside/table.csv": "a,b", "secret.txt": "private"} {
		model, err := project.GetContent(path, "file", "")
		require.NoError(t, err, path)
		assert.Equal(t, want, model.Content, path)
	}
}

func TestAFileOpenThroughALinkHearsOfChangesToTheFile(t *testing.T) {
	_, projectDir, _ := projectWithLinks(t)
	require.NoError(t, os.Symlink(filepath.Join("data", "table.csv"), filepath.Join(projectDir, "table.csv")))
	watch := newProjectWatch(projectDir)
	subscriber := subscribe(t, watch)
	watch.want(subscriber, []string{"inside/table.csv", "table.csv"})
	settle(subscriber)
	watch.take(subscriber)

	target := filepath.Join(projectDir, "data", "table.csv")
	require.True(t, hears(subscriber, target, 5*time.Second))
	settle(subscriber)

	reported := changes(t, watch, subscriber)
	data, err := os.ReadFile(target)
	require.NoError(t, err)
	for _, path := range []string{"inside/table.csv", "table.csv"} {
		require.Contains(t, reported, path)
		assert.Equal(t, contentHash(data), *reported[path], path)
	}
}

func TestAFileOpenThroughALinkOutOfTheProjectHearsOfChangesToIt(t *testing.T) {
	_, projectDir, elsewhere := projectWithLinks(t)
	watch := newProjectWatch(projectDir)
	subscriber := subscribe(t, watch)
	watch.want(subscriber, []string{"outside/secret.txt"})
	settle(subscriber)
	watch.take(subscriber)

	target := filepath.Join(elsewhere, "secret.txt")
	require.True(t, hears(subscriber, target, 5*time.Second))
	settle(subscriber)

	reported := changes(t, watch, subscriber)
	require.Contains(t, reported, "outside/secret.txt")
	data, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, contentHash(data), *reported["outside/secret.txt"])
}
