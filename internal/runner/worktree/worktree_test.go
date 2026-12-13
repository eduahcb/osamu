package worktree

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func newRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	run(t, repo, "init", "-q")
	run(t, repo, "config", "user.email", "teste@example.com")
	run(t, repo, "config", "user.name", "teste")
	run(t, repo, "commit", "-q", "--allow-empty", "-m", "inicial")
	return repo
}

func write(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func TestPrepareAndCommit(t *testing.T) {
	ctx := context.Background()
	repo, home := newRepo(t), t.TempDir()

	// Um hook que criaria um arquivo se fosse executado.
	marker := filepath.Join(t.TempDir(), "hook-rodou")
	write(t, filepath.Join(repo, ".githooks", "pre-commit"), "#!/bin/sh\ntouch "+marker+"\n", 0o755)
	run(t, repo, "config", "core.hooksPath", filepath.Join(repo, ".githooks"))

	tree, err := Prepare(ctx, home, repo, 7)
	if err != nil {
		t.Fatal(err)
	}
	if hash, err := tree.Commit(ctx, "nada"); err != nil || hash != "" {
		t.Errorf("sem mudança: hash = %q, err = %v", hash, err)
	}
	write(t, filepath.Join(tree.Path, "novo.txt"), "oi", 0o644)
	if hash, err := tree.Commit(ctx, "chore: novo"); err != nil || hash == "" {
		t.Fatalf("com mudança: hash = %q, err = %v", hash, err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("o hook do repositório foi executado")
	}
	if _, err := os.Stat(filepath.Join(repo, "novo.txt")); err == nil {
		t.Error("o diretório original foi alterado")
	}

	again, err := Prepare(ctx, home, repo, 7)
	if err != nil || again != tree {
		t.Errorf("reaproveitar: %+v, %v", again, err)
	}
	// Pasta apagada à mão: recria a partir da branch do card.
	if err := os.RemoveAll(tree.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := Prepare(ctx, home, repo, 7); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(tree.Path, "novo.txt")); err != nil {
		t.Error("o commit anterior do card se perdeu:", err)
	}
}

func TestRepoWithoutCommit(t *testing.T) {
	repo := t.TempDir()
	run(t, repo, "init", "-q")
	if _, err := Prepare(context.Background(), t.TempDir(), repo, 1); err == nil {
		t.Error("deveria exigir um commit")
	}
}
