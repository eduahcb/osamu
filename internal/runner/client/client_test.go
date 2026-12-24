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

// announcements liga o client a um server que só conta os anúncios que chegam.
func announcements(t *testing.T, c Client) <-chan protocol.Models {
	t.Helper()
	got := make(chan protocol.Models, 16)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer ws.CloseNow()
		for {
			var m protocol.Message
			if err := wsjson.Read(r.Context(), ws, &m); err != nil {
				return
			}
			if m.Models != nil {
				got <- *m.Models
			}
		}
	}))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	c.URL = "ws" + strings.TrimPrefix(srv.URL, "http")
	c.Handle = func(context.Context, protocol.Job, func(protocol.Event)) protocol.Done { return protocol.Done{} }
	go func() { _ = c.Run(ctx) }()
	return got
}

func waitModels(t *testing.T, got <-chan protocol.Models) protocol.Models {
	t.Helper()
	select {
	case m := <-got:
		return m
	case <-time.After(5 * time.Second):
		t.Fatal("the runner announced nothing")
		return protocol.Models{}
	}
}

// Conectado, o runner anuncia de novo de tempos em tempos, sem ninguém pedir.
func TestAnnouncesPeriodically(t *testing.T) {
	var calls atomic.Int32
	got := announcements(t, Client{
		AnnounceEvery: 20 * time.Millisecond,
		Models: func(context.Context) protocol.Models {
			return protocol.Models{Executor: "runtime", Names: []string{"n" + string(rune('0'+calls.Add(1)%10))}}
		},
	})
	for range 3 {
		m := waitModels(t, got)
		if m.Providers == nil {
			t.Errorf("providers must not be null in the announce: %+v", m)
		}
	}
}

// Quando o runner recarrega os provedores, ele pede o anúncio na hora, sem esperar o intervalo.
func TestAnnouncesOnDemand(t *testing.T) {
	reload := make(chan struct{})
	var calls atomic.Int32
	got := announcements(t, Client{
		Reannounce: reload,
		Models: func(context.Context) protocol.Models {
			return protocol.Models{Default: map[int32]string{1: "before", 2: "after"}[calls.Add(1)]}
		},
	})
	if m := waitModels(t, got); m.Default != "before" {
		t.Fatalf("on connect = %+v", m)
	}
	reload <- struct{}{}
	if m := waitModels(t, got); m.Default != "after" {
		t.Fatalf("on demand = %+v", m)
	}
}
