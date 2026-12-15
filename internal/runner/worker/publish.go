package worker

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/eduahcb/osamu/internal/protocol"
	"github.com/eduahcb/osamu/internal/runner/worktree"
)

// publish envia a branch do card e abre o PR. Não há modelo envolvido.
func (w Worker) publish(ctx context.Context, job protocol.Job, emit func(protocol.Event)) protocol.Done {
	say := func(text string) { emit(protocol.Event{Kind: "message", Text: text}) }

	repo, err := w.repo(ctx, job)
	if err != nil {
		return protocol.Done{Error: err.Error()}
	}
	tree, err := worktree.Prepare(ctx, w.Home, repo, job.CardID)
	if err != nil {
		return protocol.Done{Error: err.Error()}
	}
	say("pushing branch " + tree.Branch)
	if err := tree.Push(ctx, job.CardID); err != nil {
		return protocol.Done{Error: err.Error()}
	}
	url, err := w.pullRequest(ctx, tree, job)
	if err != nil {
		return protocol.Done{Error: err.Error()}
	}
	say("pull request: " + url)
	return protocol.Done{PRURL: url, Result: url}
}

// pullRequest devolve o PR aberto da branch, ou cria um.
func (w Worker) pullRequest(ctx context.Context, tree worktree.Worktree, job protocol.Job) (string, error) {
	gh := func(args ...string) (string, error) {
		bin := w.GH
		if bin == "" {
			bin = "gh"
		}
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Dir = tree.Path
		cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1")
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("gh %s %s: %w: %s", args[0], args[1], err, strings.TrimSpace(stderr.String()))
		}
		return strings.TrimSpace(stdout.String()), nil
	}

	// Já existe um PR aberto? Então o push acima só o atualizou.
	url, err := gh("pr", "list", "--head", tree.Branch, "--state", "open", "--json", "url", "--jq", `.[0].url // ""`)
	if err != nil || url != "" {
		return url, err
	}
	body := fmt.Sprintf("%s\n\nCard %d, aberto pelo Osamu.", job.Description, job.CardID)
	out, err := gh("pr", "create", "--head", tree.Branch, "--title", oneLine(job.Title), "--body", strings.TrimSpace(body))
	if err != nil {
		return "", err
	}
	// O gh imprime o endereço do PR na última linha.
	lines := strings.Split(out, "\n")
	return lines[len(lines)-1], nil
}
