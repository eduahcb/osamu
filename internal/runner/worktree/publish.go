package worktree

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Push envia a branch do card ao remoto "origin", depois de conferir o que vai junto.
func (w Worktree) Push(ctx context.Context, cardID int64) error {
	if _, err := git(ctx, w.Path, "remote", "get-url", "origin"); err != nil {
		return errors.New(`the repository has no "origin" remote`)
	}
	// Tudo o que a branch tem e o remoto ainda não conhece.
	unsent := []string{w.Branch, "--not", "--remotes=origin"}
	subjects, err := git(ctx, w.Path, append([]string{"log", "--format=%s"}, unsent...)...)
	if err != nil {
		return err
	}
	// A branch nasce do seu HEAD: um commit seu ainda não enviado iria junto.
	mine := fmt.Sprintf("(osamu card %d, run ", cardID)
	for _, subject := range strings.Split(subjects, "\n") {
		if subject != "" && !strings.Contains(subject, mine) {
			return fmt.Errorf("the branch carries a commit that is not on origin and was not made for this card (%q): push it yourself first", subject)
		}
	}
	// Um workflow escrito pelo agente rodaria no GitHub com os segredos do repositório.
	args := append([]string{"log", "--format=", "--name-only"}, unsent...)
	files, err := git(ctx, w.Path, append(args, "--", ".github")...)
	if err != nil {
		return err
	}
	if files != "" {
		return fmt.Errorf("the branch changes files in .github/ (%s): review and push it yourself", strings.Join(strings.Fields(files), ", "))
	}
	_, err = git(ctx, w.Path, "push", "--set-upstream", "origin", w.Branch)
	return err
}
