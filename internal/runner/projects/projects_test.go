package projects

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func clone(t *testing.T, origin string) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", origin}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	return dir
}

func TestAddAndFolder(t *testing.T) {
	ctx := context.Background()
	m := Map{Home: filepath.Join(t.TempDir(), "home")}
	folder := clone(t, "git@github.com:o/r.git")

	if _, err := m.Folder(ctx, "github.com/o/r"); err == nil || !strings.Contains(err.Error(), "osamu project add") {
		t.Fatalf("unknown project: %v", err)
	}

	origin, err := m.Add(ctx, folder)
	if err != nil || origin != "github.com/o/r" {
		t.Fatalf("Add = %q, %v", origin, err)
	}
	// O server manda a forma normalizada, e o clone tem a forma ssh: é o mesmo projeto.
	got, err := m.Folder(ctx, "github.com/o/r")
	if err != nil || got != folder {
		t.Fatalf("Folder = %q, %v", got, err)
	}
	info, err := os.Stat(m.path())
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("projects.json = %v, %v", info, err)
	}

	// Outro projeto convive com o primeiro.
	other := clone(t, "https://github.com/o/s")
	if _, err := m.Add(ctx, other); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.Folder(ctx, "github.com/o/r"); got != folder {
		t.Fatalf("the first project was lost: %q", got)
	}
}

func TestFolderRefusesAChangedOrigin(t *testing.T) {
	ctx := context.Background()
	m := Map{Home: t.TempDir()}
	folder := clone(t, "https://github.com/o/r")
	if _, err := m.Add(ctx, folder); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", folder, "remote", "set-url", "origin", "https://github.com/o/outro").CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	if _, err := m.Folder(ctx, "github.com/o/r"); err == nil || !strings.Contains(err.Error(), "github.com/o/outro") {
		t.Fatalf("a folder that now points elsewhere must be refused: %v", err)
	}

	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Folder(ctx, "github.com/o/r"); err == nil || !strings.Contains(err.Error(), "not usable") {
		t.Fatalf("a folder that is gone: %v", err)
	}
}

func TestAddRefusals(t *testing.T) {
	ctx := context.Background()
	m := Map{Home: t.TempDir()}
	if _, err := m.Add(ctx, t.TempDir()); err == nil {
		t.Fatal("a folder that is not a repository was accepted")
	}
	noOrigin := t.TempDir()
	if out, err := exec.Command("git", "-C", noOrigin, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	if _, err := m.Add(ctx, noOrigin); err == nil {
		t.Fatal("a repository without origin was accepted")
	}
	if err := os.WriteFile(m.path(), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Folder(ctx, "github.com/o/r"); err == nil {
		t.Fatal("a broken projects.json was accepted")
	}
}
