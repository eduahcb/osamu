package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/eduahcb/osamu/internal/protocol"
)

// O runner anuncia os modelos ao conectar e de novo quando o server pede.
func TestAnnouncesModelsOnConnectAndOnRequest(t *testing.T) {
	var calls atomic.Int32
	got := make(chan protocol.Message, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer ws.CloseNow()
		ctx := r.Context()
		read := func() {
			var m protocol.Message
			if err := wsjson.Read(ctx, ws, &m); err == nil {
				got <- m
			}
		}
		read()
		_ = wsjson.Write(ctx, ws, protocol.Message{Type: protocol.TypeModelsRequest})
		read()
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		_ = Client{
			URL: "ws" + strings.TrimPrefix(srv.URL, "http"),
			Models: func(context.Context) protocol.Models {
				n := calls.Add(1)
				if n == 1 {
					return protocol.Models{Executor: "runtime", Names: []string{"a", "b"}}
				}
				// Falhar ao listar vai no anúncio, e a lista nunca é nula no JSON.
				return protocol.Models{Executor: "runtime", Error: "provider returned 401"}
			},
			Handle: func(context.Context, protocol.Job, func(protocol.Event)) protocol.Done { return protocol.Done{} },
		}.Run(ctx)
	}()

	next := func() protocol.Models {
		t.Helper()
		select {
		case m := <-got:
			if m.Type != protocol.TypeModels || m.Models == nil {
				t.Fatalf("message = %+v", m)
			}
			return *m.Models
		case <-time.After(5 * time.Second):
			t.Fatal("the runner announced nothing")
			return protocol.Models{}
		}
	}
	if first := next(); first.Executor != "runtime" || len(first.Names) != 2 || first.Error != "" {
		t.Errorf("on connect = %+v", first)
	}
	if second := next(); second.Names == nil || len(second.Names) != 0 || second.Error != "provider returned 401" {
		t.Errorf("on request = %+v", second)
	}
}
