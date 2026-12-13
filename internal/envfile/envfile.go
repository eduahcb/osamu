// Package envfile carrega um arquivo .env, usado pelo server e pelo runner.
package envfile

import (
	"errors"
	"os"
	"strings"
)

// Load lê linhas CHAVE=valor. Variáveis já definidas no terminal têm prioridade,
// e um arquivo ausente não é erro.
func Load(path string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.HasPrefix(key, "#") {
			continue
		}
		if _, set := os.LookupEnv(key); !set {
			if err := os.Setenv(key, strings.Trim(value, `"'`)); err != nil {
				return err
			}
		}
	}
	return nil
}
