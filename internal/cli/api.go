package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ErrRejected: o server não aceitou a chave (errada, vencida ou revogada).
var ErrRejected = errors.New("the server rejected your API key: run `osamu login` with a new key")

// apiClient fala com a API do server usando a chave.
type apiClient struct {
	creds Credentials
	http  *http.Client
}

func newAPI(c Credentials) *apiClient {
	return &apiClient{creds: c, http: &http.Client{Timeout: 30 * time.Second}}
}

// do envia a requisição e lê a resposta JSON em out (se não for nulo).
// O status vai junto para quem precisa distinguir, como o 409.
func (a *apiClient) do(ctx context.Context, method, path string, body, out any) (int, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.creds.Server+"/api"+path, reader)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+a.creds.Key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("cannot reach %s: %w", a.creds.Server, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return resp.StatusCode, ErrRejected
	}
	if resp.StatusCode >= 300 {
		var problem struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&problem)
		if problem.Error == "" {
			problem.Error = resp.Status
		}
		return resp.StatusCode, &apiError{Status: resp.StatusCode, Message: problem.Error}
	}
	if out != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return resp.StatusCode, fmt.Errorf("unexpected response from the server: %w", err)
		}
	}
	return resp.StatusCode, nil
}

// Do deixa o MCP usar o cliente sem conhecer o tipo.
func (a *apiClient) Do(ctx context.Context, method, path string, body, out any) (int, error) {
	return a.do(ctx, method, path, body, out)
}

type apiError struct {
	Status  int
	Message string
}

func (e *apiError) Error() string { return e.Message }

// me devolve quem é o dono da chave.
type me struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (a *apiClient) me(ctx context.Context) (me, error) {
	var out me
	_, err := a.do(ctx, http.MethodGet, "/me", nil, &out)
	return out, err
}
