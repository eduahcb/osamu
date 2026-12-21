package board

import "github.com/eduahcb/osamu/internal/server/store/db"

// Estados de um card, derivados da execução mais recente. O card em si não guarda
// estado: ele está na coluna, e o que acontece com ele é o que a última execução diz.
const (
	StatusIdle      = "idle"      // nunca rodou
	StatusQueued    = "queued"    // na fila, esperando o runner
	StatusRunning   = "running"   // o agente está trabalhando
	StatusInReview  = "in_review" // terminou e espera aprovação
	StatusSucceeded = "succeeded"
	StatusFailed    = "failed"
	StatusCanceled  = "canceled"
)

// Card é o card com o estado calculado. O JSON é o do db.Card mais os campos novos,
// então quem já lê o card não precisa mudar.
type Card struct {
	db.Card
	Status    string `json:"status"`
	Error     string `json:"error"`       // por que a última execução falhou; vazio se não falhou
	LastRunID *int64 `json:"last_run_id"` // null se o card nunca rodou
}

func withStatus(card db.Card, last *db.Run) Card {
	out := Card{Card: card, Status: statusOf(last)}
	if last != nil {
		out.LastRunID = &last.ID
		if last.Status == "failed" {
			out.Error = last.Error
		}
	}
	return out
}

// statusOf traduz a última execução. Uma execução que terminou com revisão pendente
// ainda não acabou para quem trabalha no card: falta a aprovação.
func statusOf(last *db.Run) string {
	switch {
	case last == nil:
		return StatusIdle
	case last.Status == "succeeded" && last.Review == "pending":
		return StatusInReview
	}
	switch last.Status {
	case "queued":
		return StatusQueued
	case "running":
		return StatusRunning
	case "failed":
		return StatusFailed
	case "canceled":
		return StatusCanceled
	}
	return StatusSucceeded
}
