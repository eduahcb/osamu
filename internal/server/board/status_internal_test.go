package board

import (
	"testing"

	"github.com/eduahcb/osamu/internal/server/store/db"
)

func TestStatusOf(t *testing.T) {
	cases := []struct {
		name string
		run  *db.Run
		want string
	}{
		{"never ran", nil, StatusIdle},
		{"queued", &db.Run{Status: "queued"}, StatusQueued},
		{"running", &db.Run{Status: "running"}, StatusRunning},
		{"waiting for approval", &db.Run{Status: "succeeded", Review: "pending"}, StatusInReview},
		{"approved", &db.Run{Status: "succeeded", Review: "approved"}, StatusSucceeded},
		{"changes requested", &db.Run{Status: "succeeded", Review: "rejected"}, StatusSucceeded},
		{"no review", &db.Run{Status: "succeeded"}, StatusSucceeded},
		{"failed", &db.Run{Status: "failed", Error: "boom"}, StatusFailed},
		{"canceled", &db.Run{Status: "canceled"}, StatusCanceled},
		// Só execução que terminou bem espera revisão.
		{"failed with a stale review", &db.Run{Status: "failed", Review: "pending"}, StatusFailed},
	}
	for _, c := range cases {
		if got := statusOf(c.run); got != c.want {
			t.Errorf("%s: statusOf = %q, quero %q", c.name, got, c.want)
		}
	}
}

func TestWithStatusKeepsTheErrorOnlyWhenTheRunFailed(t *testing.T) {
	failed := withStatus(db.Card{ID: 1}, &db.Run{ID: 9, Status: "failed", Error: "boom"})
	if failed.Error != "boom" || failed.LastRunID == nil || *failed.LastRunID != 9 {
		t.Errorf("failed = %+v", failed)
	}
	if ok := withStatus(db.Card{ID: 1}, &db.Run{ID: 9, Status: "succeeded", Error: "old"}); ok.Error != "" {
		t.Errorf("succeeded run kept an error: %q", ok.Error)
	}
	if idle := withStatus(db.Card{ID: 1}, nil); idle.LastRunID != nil || idle.Error != "" {
		t.Errorf("idle = %+v", idle)
	}
}
