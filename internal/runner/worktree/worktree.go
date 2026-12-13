// Package worktree dá a cada card uma cópia de trabalho própria, em uma branch própria.
// O diretório original do repositório não é alterado.
package worktree

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Worktree struct {
	Path   string
	Branch string
}

// git roda um comando com os hooks desligados: o agente edita arquivos, e um hook
// escrito por ele seria executado na sua máquina no momento do commit.
func git(ctx context.Context, dir string, args ...string) (string, error) {
	args = append([]string{"-C", dir, "-c", "core.hooksPath=" + os.DevNull}, args...)
	cmd := exec.CommandContext(ctx, "git", args...)
	// Sem isto, um push sem credencial ficaria esperando você digitar a senha.
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, fmt.Errorf("git %s: %w: %s", args[4], err, text)
	}
	return text, nil
}

// Prepare cria o worktree do card, ou reaproveita o que já existe.
func Prepare(ctx context.Context, home, repo string, cardID int64) (Worktree, error) {
	if _, err := git(ctx, repo, "rev-parse", "--verify", "HEAD"); err != nil {
		return Worktree{}, fmt.Errorf("%s must be a git repository with at least one commit: %w", repo, err)
	}
	// O hash do caminho separa repositórios diferentes com cards de mesmo número.
	sum := sha256.Sum256([]byte(repo))
	w := Worktree{
		Path:   filepath.Join(home, "worktrees", fmt.Sprintf("%x-card-%d", sum[:6], cardID)),
		Branch: fmt.Sprintf("osamu/card-%d", cardID),
	}
	if _, err := os.Stat(filepath.Join(w.Path, ".git")); err == nil {
		return w, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return Worktree{}, err
	}

	// Esquece worktrees cuja pasta foi apagada à mão.
	if _, err := git(ctx, repo, "worktree", "prune"); err != nil {
		return Worktree{}, err
	}
	args := []string{"worktree", "add", w.Path, w.Branch}
	if _, err := git(ctx, repo, "rev-parse", "--verify", "refs/heads/"+w.Branch); err != nil {
		args = []string{"worktree", "add", "-b", w.Branch, w.Path, "HEAD"}
	}
	if _, err := git(ctx, repo, args...); err != nil {
		return Worktree{}, err
	}
	return w, nil
}

const maxDiffBytes = 30_000 // um diff enorme estouraria o contexto

// Diff mostra o que a branch do card mudou em relação ao repositório.
func (w Worktree) Diff(ctx context.Context, repo string) (string, error) {
	head, err := git(ctx, repo, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	// Três pontos: só o que a branch fez desde que se separou.
	diff, err := git(ctx, w.Path, "diff", "--no-ext-diff", "--no-textconv", head+"...HEAD")
	if len(diff) > maxDiffBytes {
		diff = diff[:maxDiffBytes] + "\n[diff truncated]"
	}
	return diff, err
}

// Commit grava tudo o que mudou. Devolve "" se não havia mudança.
func (w Worktree) Commit(ctx context.Context, message string) (string, error) {
	if _, err := git(ctx, w.Path, "add", "-A"); err != nil {
		return "", err
	}
	if status, err := git(ctx, w.Path, "status", "--porcelain"); err != nil || status == "" {
		return "", err
	}
	if _, err := git(ctx, w.Path, "commit", "--no-gpg-sign", "-m", message); err != nil {
		return "", err
	}
	return git(ctx, w.Path, "rev-parse", "--short", "HEAD")
}
