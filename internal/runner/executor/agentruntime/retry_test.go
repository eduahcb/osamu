package agentruntime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

func TestRetriesWhenRateLimited(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`[{"error":{"message":"Please retry in 0.01s."}}]`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer srv.Close()

	waits := 0
	err := Runtime{Client: Client{BaseURL: srv.URL}}.Run(context.Background(),
		executor.Task{Dir: t.TempDir(), Model: "m"},
		func(e executor.Event) {
			if e.Kind == executor.KindWaiting {
				waits++
			}
		})
	if err != nil || calls != 2 || waits != 1 {
		t.Errorf("err = %v, chamadas = %d, esperas = %d", err, calls, waits)
	}
}

func TestRetryDelay(t *testing.T) {
	if got := retryDelay(http.Header{"Retry-After": {"7"}}, nil); got != 7*time.Second {
		t.Errorf("cabeçalho = %s", got)
	}
	if got := retryDelay(http.Header{}, []byte("Please retry in 54.4s.")); got != 54400*time.Millisecond {
		t.Errorf("texto = %s", got)
	}
}
