// Package cli é o comando "osamu": login, configuração, projetos e o runner.
// Todo comando funciona sem tela, e os que devolvem dados aceitam --json.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Home é a pasta do Osamu nesta máquina: OSAMU_HOME ou ~/.osamu.
func Home() (string, error) {
	if h := os.Getenv("OSAMU_HOME"); h != "" {
		return h, nil
	}
	user, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(user, ".osamu"), nil
}

// DefaultServer é o endereço do server local.
const DefaultServer = "http://localhost:8080"

// ErrNotLoggedIn: não há chave guardada.
var ErrNotLoggedIn = errors.New("you are not logged in: run `osamu login`")

// Credentials é o que o login guarda: onde está o server e a chave de API.
type Credentials struct {
	Server string `json:"server"`
	Key    string `json:"key"`
}

// writePrivate grava um arquivo que só você lê (0600), dentro de uma pasta só sua (0700).
func writePrivate(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// Grava em um arquivo ao lado e renomeia: nunca fica um arquivo pela metade.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		return err
	}
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func readJSON(path string, into any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, into); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	return nil
}

func credentialsPath() (string, error) {
	home, err := Home()
	return filepath.Join(home, "credentials"), err
}

// LoadCredentials lê a chave guardada pelo login.
func LoadCredentials() (Credentials, error) {
	path, err := credentialsPath()
	if err != nil {
		return Credentials{}, err
	}
	var c Credentials
	if err := readJSON(path, &c); errors.Is(err, os.ErrNotExist) {
		return Credentials{}, ErrNotLoggedIn
	} else if err != nil {
		return Credentials{}, err
	}
	if c.Key == "" || c.Server == "" {
		return Credentials{}, ErrNotLoggedIn
	}
	return c, nil
}

// SaveCredentials guarda a chave com permissão 0600.
func SaveCredentials(c Credentials) error {
	path, err := credentialsPath()
	if err != nil {
		return err
	}
	return writePrivate(path, c)
}

// RemoveCredentials apaga a chave guardada. Sem chave não é erro.
func RemoveCredentials() (removed bool, err error) {
	path, err := credentialsPath()
	if err != nil {
		return false, err
	}
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// cleanServer confere o endereço do server e tira a barra final.
func cleanServer(raw string) (string, error) {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("invalid server address %q: use http://host:port or https://host", raw)
	}
	return raw, nil
}

// runnerURL é o endereço do WebSocket do runner a partir do endereço do server.
func runnerURL(server string) string {
	return "ws" + strings.TrimPrefix(server, "http") + "/api/runner/ws"
}

// Settings é a configuração do runner, em ~/.osamu/config.json: os provedores de modelos que ele
// sabe usar, com as chaves, e qual é o padrão. As chaves ficam só nesta máquina.
type Settings struct {
	Providers []Provider `json:"providers,omitempty"`
	Default   string     `json:"default,omitempty"`

	// O formato antigo, de um provedor só. É lido para migrar e nunca gravado.
	LegacyBaseURL  string `json:"base_url,omitempty"`
	LegacyAPIKey   string `json:"api_key,omitempty"`
	LegacyModel    string `json:"model,omitempty"`
	LegacyExecutor string `json:"executor,omitempty"`
}

func settingsPath() (string, error) {
	home, err := Home()
	return filepath.Join(home, "config.json"), err
}

// LoadSettings lê a configuração. Sem arquivo, está tudo vazio.
func LoadSettings() (Settings, error) {
	path, err := settingsPath()
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if err := readJSON(path, &s); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Settings{}, err
	}
	// O arquivo antigo passa a ser lido como a lista; a próxima gravação já sai no formato novo.
	s.migrate()
	return s, nil
}

// SaveSettings guarda a configuração com permissão 0600: ela tem as chaves dos modelos.
func SaveSettings(s Settings) error {
	s.migrate()
	path, err := settingsPath()
	if err != nil {
		return err
	}
	return writePrivate(path, s)
}
