package agentruntime

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

const (
	maxRetries = 5
	maxWait    = 2 * time.Minute // acima disso é cota diária, e esperar não adianta
)

// retryableError é uma recusa passageira: limite por minuto ou provedor sobrecarregado.
type retryableError struct {
	status, body string
	wait         time.Duration // 0 se o provedor não informou
}

func (e *retryableError) Error() string {
	return fmt.Sprintf("provider returned %s: %s", e.status, e.body)
}

// O Gemini escreve o tempo no texto do erro; outros usam o cabeçalho Retry-After.
var retryIn = regexp.MustCompile(`retry in ([0-9.]+)s`)

func retryDelay(header http.Header, body []byte) time.Duration {
	if s, err := strconv.Atoi(header.Get("Retry-After")); err == nil && s >= 0 {
		return time.Duration(s) * time.Second
	}
	if m := retryIn.FindSubmatch(body); m != nil {
		if s, err := strconv.ParseFloat(string(m[1]), 64); err == nil {
			return time.Duration(s * float64(time.Second))
		}
	}
	return 0
}

// chat chama o modelo e, se o provedor pedir calma, espera e tenta de novo.
func (r Runtime) chat(ctx context.Context, model string, messages []any, tools []toolSpec, emit func(executor.Event)) (reply, error) {
	backoff := 5 * time.Second
	for attempt := 1; ; attempt++ {
		res, err := r.Client.chat(ctx, model, messages, tools)
		var limited *retryableError
		if !errors.As(err, &limited) {
			return res, err
		}
		wait := limited.wait
		if wait == 0 { // sem indicação: espera cada vez mais
			wait, backoff = backoff, backoff*2
		}
		if attempt > maxRetries || wait > maxWait {
			return reply{}, err
		}
		wait += 500 * time.Millisecond // folga para o relógio do provedor

		emit(executor.Event{Kind: executor.KindWaiting, Text: fmt.Sprintf(
			"%s; retrying in %s (attempt %d of %d)", limited.status, wait.Round(time.Second), attempt, maxRetries)})
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return reply{}, ctx.Err()
		}
	}
}
