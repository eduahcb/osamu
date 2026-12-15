package cli

import "github.com/eduahcb/osamu/internal/runner/executor"

func executorEvent(kind, text string) executor.Event {
	return executor.Event{Kind: executor.Kind(kind), Text: text}
}
