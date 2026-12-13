// Package hub mantém a conexão WebSocket com o runner.
package hub

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net/http"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/eduahcb/osamu/internal/protocol"
	"github.com/eduahcb/osamu/internal/server/orchestrator"
)

type conn struct{ ws *websocket.Conn }

func (c conn) Send(ctx context.Context, msg protocol.Message) error {
	return wsjson.Write(ctx, c.ws, msg)
}

func (c conn) Receive(ctx context.Context) (protocol.Message, error) {
	var msg protocol.Message
	err := wsjson.Read(ctx, c.ws, &msg)
	return msg, err
}

// Handler aceita o runner. app é o contexto do server: cancelá-lo encerra a conexão.
func Handler(app context.Context, o *orchestrator.Orchestrator, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			http.Error(w, "invalid runner token", http.StatusUnauthorized)
			return
		}
		// Accept recusa, por padrão, páginas web de outra origem.
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			slog.Warn("runner rejected", "error", err)
			return
		}
		defer ws.CloseNow()
		ws.SetReadLimit(4 << 20)

		slog.Info("runner connected")
		err = o.Serve(app, conn{ws})
		slog.Info("runner disconnected", "reason", err)
		if err != nil {
			_ = ws.Close(websocket.StatusPolicyViolation, truncate(err.Error(), 100))
		}
	})
}

// O motivo do fechamento tem tamanho máximo no protocolo WebSocket.
func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
