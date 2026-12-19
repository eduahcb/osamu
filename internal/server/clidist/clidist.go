// Package clidist entrega a CLI `osamu` pelo próprio server: o install.sh, os
// arquivos de cada plataforma e a lista do que existe. Os binários não ficam no
// código: vêm de uma pasta (a saída do goreleaser), que o deploy preenche.
package clidist

import (
	_ "embed"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

//go:embed install.sh
var script string

// Os arquivos que o goreleaser gera (.goreleaser.yaml) e que o server aceita servir.
var archives = []string{
	"osamu_darwin_arm64.tar.gz",
	"osamu_darwin_amd64.tar.gz",
	"osamu_linux_arm64.tar.gz",
	"osamu_linux_amd64.tar.gz",
}

const checksums = "checksums.txt"

// Dist serve a CLI. Sem Dir, nada é servido além do install.sh.
type Dist struct {
	Dir       string // pasta com os arquivos; vazio = sem builds
	PublicURL string // endereço do server, escrito dentro do install.sh
	WebURL    string // endereço da tela; a CLI o usa para mostrar onde criar a chave de API
}

// Handler responde às rotas da CLI e passa o resto para next.
func (d *Dist) Handler(next http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /install.sh", d.installScript)
	mux.HandleFunc("GET /downloads/{file}", d.download)
	mux.HandleFunc("GET /api/cli", d.list)
	mux.Handle("/", next)
	return mux
}

func (d *Dist) installScript(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/x-shellscript; charset=utf-8")
	_, _ = w.Write([]byte(strings.ReplaceAll(script, "__OSAMU_SERVER__", strings.TrimRight(d.PublicURL, "/"))))
}

// File é um arquivo disponível para baixar.
type File struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// Listing é a resposta de GET /api/cli: só o que existe na pasta.
type Listing struct {
	Files     []File `json:"files"`
	Checksums bool   `json:"checksums"`
	WebURL    string `json:"web_url"`
}

func (d *Dist) list(w http.ResponseWriter, _ *http.Request) {
	out := Listing{Files: []File{}, WebURL: strings.TrimRight(d.WebURL, "/")}
	for _, name := range archives {
		if info, err := d.stat(name); err == nil {
			out.Files = append(out.Files, File{Name: name, Size: info.Size()})
		}
	}
	_, err := d.stat(checksums)
	out.Checksums = err == nil
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (d *Dist) download(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if name != checksums && !isArchive(name) {
		http.NotFound(w, r)
		return
	}
	info, err := d.stat(name)
	if err != nil {
		http.Error(w, "this server has no CLI build named "+name, http.StatusNotFound)
		return
	}
	f, err := os.Open(filepath.Join(d.Dir, name))
	if err != nil {
		http.Error(w, "this server has no CLI build named "+name, http.StatusNotFound)
		return
	}
	defer f.Close()
	if name == checksums {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	} else {
		w.Header().Set("Content-Type", "application/gzip")
	}
	http.ServeContent(w, r, name, info.ModTime(), f)
}

// stat só olha para os nomes da lista, e nunca para fora da pasta.
func (d *Dist) stat(name string) (fs.FileInfo, error) {
	if d.Dir == "" || (name != checksums && !isArchive(name)) {
		return nil, errors.New("not available")
	}
	info, err := os.Stat(filepath.Join(d.Dir, name))
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a file")
	}
	return info, nil
}

func isArchive(name string) bool {
	for _, a := range archives {
		if a == name {
			return true
		}
	}
	return false
}
