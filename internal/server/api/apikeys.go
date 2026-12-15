package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/eduahcb/osamu/internal/server/auth"
)

// sessionUser é o usuário de uma rota que só aceita a sessão: quem tem uma
// chave de API não cria nem revoga chaves.
func sessionUser(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	user, _ := userFrom(r.Context())
	if viaKey(r.Context()) {
		respond(w, http.StatusForbidden, map[string]string{"error": "api keys are managed from the web session"})
		return user, false
	}
	return user, true
}

type createKeyRequest struct {
	Name string `json:"name"`
	// ExpiresInDays nulo ou zero é "nunca vence".
	ExpiresInDays *int `json:"expires_in_days"`
}

// createdKey é a única resposta que traz a chave inteira.
type createdKey struct {
	auth.APIKey
	Key string `json:"key"`
}

func (a *Auth) createKey(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	var in createKeyRequest
	if err := decode(w, r, &in); err != nil {
		reply(w, 0, nil, err)
		return
	}
	var expires *time.Time
	if d := in.ExpiresInDays; d != nil && *d != 0 {
		if *d < 0 || *d > 3650 {
			reply(w, 0, nil, fmt.Errorf("%w: expires_in_days must be between 1 and 3650", auth.ErrInvalid))
			return
		}
		t := time.Now().AddDate(0, 0, *d)
		expires = &t
	}
	key, secret, err := a.Service.CreateKey(r.Context(), user.ID, in.Name, expires)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	reply(w, http.StatusCreated, createdKey{APIKey: key, Key: secret}, nil)
}

func (a *Auth) listKeys(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	keys, err := a.Service.ListKeys(r.Context(), user.ID)
	reply(w, http.StatusOK, keys, err)
}

func (a *Auth) revokeKey(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	id, err := pathID(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	reply(w, http.StatusNoContent, nil, a.Service.RevokeKey(r.Context(), user.ID, id))
}
