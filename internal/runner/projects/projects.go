// Package projects guarda, em cada runner, em qual pasta está o clone de cada
// projeto. O server só conhece a URL do origin; a pasta é desta máquina.
package projects

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/eduahcb/osamu/internal/gitorigin"
)

// File é o arquivo do mapa, dentro do OSAMU_HOME.
const File = "projects.json"

// Map liga a URL normalizada do origin à pasta do clone.
type Map struct {
	// Home é o OSAMU_HOME (~/.osamu).
	Home string
}

func (m Map) path() string { return filepath.Join(m.Home, File) }

func (m Map) load() (map[string]string, error) {
	data, err := os.ReadFile(m.path())
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("read %s: %w", m.path(), err)
	}
	return out, nil
}

// RawOrigin lê a URL do "origin" do repositório na pasta, como está no git.
func RawOrigin(ctx context.Context, folder string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", folder, "remote", "get-url", "origin").Output()
	if err != nil {
		return "", fmt.Errorf("%s must be a git repository with an origin remote", folder)
	}
	return strings.TrimSpace(string(out)), nil
}

// OriginOf lê o "origin" do repositório na pasta e o normaliza.
func OriginOf(ctx context.Context, folder string) (string, error) {
	raw, err := RawOrigin(ctx, folder)
	if err != nil {
		return "", err
	}
	return gitorigin.Normalize(raw)
}

// Add registra a pasta (um clone) sob o origin que ela mesma tem.
func (m Map) Add(ctx context.Context, folder string) (origin string, err error) {
	abs, err := filepath.Abs(folder)
	if err != nil {
		return "", err
	}
	if origin, err = OriginOf(ctx, abs); err != nil {
		return "", err
	}
	all, err := m.load()
	if err != nil {
		return "", err
	}
	all[origin] = abs
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(m.Home, 0o700); err != nil {
		return "", err
	}
	return origin, os.WriteFile(m.path(), data, 0o600)
}

// Folder acha o clone do origin e confere que a pasta ainda tem esse origin.
// O arquivo é lido a cada chamada: um projeto novo vale sem reiniciar o runner.
func (m Map) Folder(ctx context.Context, origin string) (string, error) {
	all, err := m.load()
	if err != nil {
		return "", err
	}
	folder, ok := all[origin]
	if !ok {
		return "", fmt.Errorf("no local folder for %s: run `osamu project add` inside its clone (%s)", origin, m.path())
	}
	got, err := OriginOf(ctx, folder)
	if err != nil {
		return "", fmt.Errorf("the folder registered for %s is not usable: %w", origin, err)
	}
	if got != origin {
		return "", fmt.Errorf("the folder %s now points to %s, not %s", folder, got, origin)
	}
	return folder, nil
}
