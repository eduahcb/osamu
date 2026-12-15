// Package gitorigin dá uma forma única à URL do "origin" de um repositório.
// É por ela que o server e o runner concordam sobre qual projeto é qual:
// git@github.com:o/r.git e https://github.com/o/r são o mesmo repositório.
package gitorigin

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

// ErrInvalid: não dá para tirar um repositório desta URL.
var ErrInvalid = errors.New("invalid git origin")

// Normalize devolve a forma canônica: "host/dono/repo", com o host em minúsculas,
// sem esquema, usuário, porta, ".git" nem barra no fim. O caminho mantém as
// maiúsculas, porque alguns servidores as diferenciam.
//
// Também aceita um repositório no disco (/caminho ou file://), que é como os
// testes simulam o GitHub. Nesse caso a forma canônica é o caminho limpo.
func Normalize(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("%w: empty", ErrInvalid)
	}
	if strings.ContainsAny(raw, " \t\r\n") {
		return "", fmt.Errorf("%w: %q has spaces", ErrInvalid, raw)
	}

	var host, repoPath string
	switch {
	case strings.HasPrefix(raw, "/"):
		return cleanLocal(raw)
	case strings.Contains(raw, "://"):
		u, err := url.Parse(raw)
		if err != nil {
			return "", fmt.Errorf("%w: %q", ErrInvalid, raw)
		}
		if u.Scheme == "file" {
			return cleanLocal(u.Path)
		}
		host, repoPath = u.Hostname(), u.Path
	default:
		// A forma "usuario@host:dono/repo" do ssh.
		rest := raw
		if _, after, ok := strings.Cut(rest, "@"); ok {
			rest = after
		}
		var ok bool
		host, repoPath, ok = strings.Cut(rest, ":")
		if !ok {
			return "", fmt.Errorf("%w: %q is not a repository URL", ErrInvalid, raw)
		}
	}

	host = strings.ToLower(host)
	repoPath = strings.TrimSuffix(path.Clean("/"+repoPath), ".git")
	repoPath = strings.Trim(repoPath, "/")
	if host == "" {
		return "", fmt.Errorf("%w: %q has no host", ErrInvalid, raw)
	}
	if repoPath == "" {
		return "", fmt.Errorf("%w: %q has no repository", ErrInvalid, raw)
	}
	return host + "/" + repoPath, nil
}

func cleanLocal(p string) (string, error) {
	p = filepath.Clean(p)
	if p == "/" {
		return "", fmt.Errorf("%w: %q", ErrInvalid, p)
	}
	return p, nil
}

// Name é o nome do repositório: o último pedaço do caminho.
func Name(normalized string) string {
	return path.Base(normalized)
}
