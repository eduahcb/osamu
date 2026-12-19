package worker

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/eduahcb/osamu/internal/protocol"
	"github.com/eduahcb/osamu/internal/runner/worktree"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// setup cria um repositório com um "origin" local, um worktree do card e um "gh" de mentira.
func setup(t *testing.T) (w Worker, repo, origin string, tree worktree.Worktree) {
	t.Helper()
	repo, origin = t.TempDir(), t.TempDir()
	git(t, origin, "init", "-q", "--bare")
	git(t, repo, "init", "-q")
	git(t, repo, "config", "user.name", "t")
	git(t, repo, "config", "user.email", "t@example.com")
	git(t, repo, "commit", "-q", "--allow-empty", "-m", "inicial")
	git(t, repo, "remote", "add", "origin", origin)
	git(t, repo, "push", "-q", "origin", "HEAD:main")

	gh := filepath.Join(t.TempDir(), "gh")
	script := "#!/bin/sh\necho \"$@\" >> \"$0.log\"\n[ \"$2\" = create ] && echo https://github.com/o/r/pull/1\nexit 0\n"
	if err := os.WriteFile(gh, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	w = Worker{Home: t.TempDir(), GH: gh, Timeout: time.Minute,
		Folder: func(context.Context, string) (string, error) { return repo, nil }}
	tree, err := worktree.Prepare(context.Background(), w.Home, repo, 7)
	if err != nil {
		t.Fatal(err)
	}
	return w, repo, origin, tree
}

func commit(t *testing.T, tree worktree.Worktree, path, message string) {
	t.Helper()
	full := filepath.Join(tree.Path, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := tree.Commit(context.Background(), message); err != nil {
		t.Fatal(err)
	}
}

func publish(w Worker, repo string) protocol.Done {
	job := protocol.Job{Kind: protocol.KindPublish, CardID: 7, Origin: "github.com/o/r", Title: "um\ntitulo"}
	return w.Run(context.Background(), job, func(protocol.Event) {})
}

func TestPublish(t *testing.T) {
	w, repo, origin, tree := setup(t)
	commit(t, tree, "novo.txt", "chore: x (osamu card 7, run 1)")

	done := publish(w, repo)
	if done.Error != "" || done.PRURL != "https://github.com/o/r/pull/1" {
		t.Fatalf("done = %+v", done)
	}
	git(t, origin, "rev-parse", "--verify", "refs/heads/osamu/card-7")
	log, err := os.ReadFile(w.GH + ".log")
	if err != nil || !strings.Contains(string(log), "pr create --head osamu/card-7 --title um titulo") {
		t.Errorf("chamadas ao gh = %s, %v", log, err)
	}
}

func TestPublishRefusals(t *testing.T) {
	cases := map[string]struct {
		prepare func(t *testing.T, repo string, tree worktree.Worktree)
		want    string
	}{
		"workflow": {func(t *testing.T, _ string, tree worktree.Worktree) {
			commit(t, tree, ".github/workflows/x.yml", "chore: x (osamu card 7, run 1)")
		}, ".github"},
		"commit de outra origem": {func(t *testing.T, _ string, tree worktree.Worktree) {
			commit(t, tree, "a.txt", "trabalho local")
		}, "not on origin"},
		"sem remoto": {func(t *testing.T, repo string, _ worktree.Worktree) {
			git(t, repo, "remote", "remove", "origin")
		}, "origin"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			w, repo, origin, tree := setup(t)
			c.prepare(t, repo, tree)
			done := publish(w, repo)
			if !strings.Contains(done.Error, c.want) || done.PRURL != "" {
				t.Errorf("done = %+v", done)
			}
			if out := git(t, origin, "branch", "--list", "osamu/*"); out != "" {
				t.Errorf("a branch foi enviada: %s", out)
			}
		})
	}
}

func TestJobWithoutALocalFolderFailsWithTheReason(t *testing.T) {
	w := Worker{Home: t.TempDir(), Timeout: time.Minute, DefaultModel: "m",
		Folder: func(context.Context, string) (string, error) {
			return "", errors.New("no local folder for github.com/o/r")
		}}
	for _, kind := range []string{"", protocol.KindPublish} {
		done := w.Run(context.Background(), protocol.Job{Kind: kind, CardID: 1, Origin: "github.com/o/r"}, func(protocol.Event) {})
		if !strings.Contains(done.Error, "no local folder") {
			t.Errorf("kind %q: done = %+v", kind, done)
		}
	}
	// Um runner sem mapa de projetos também explica o que falta.
	done := Worker{Timeout: time.Minute, DefaultModel: "m"}.Run(context.Background(), protocol.Job{CardID: 1}, func(protocol.Event) {})
	if !strings.Contains(done.Error, "no projects configured") {
		t.Errorf("done = %+v", done)
	}
}
