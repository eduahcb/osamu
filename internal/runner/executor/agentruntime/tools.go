package agentruntime

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

const maxFileBytes = 100_000 // um arquivo enorme estouraria o contexto do modelo

// toolSpec é a descrição que o modelo recebe: é por ela que ele decide o que usar.
type toolSpec struct {
	Type     string `json:"type"`
	Function struct {
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Parameters  map[string]any `json:"parameters"`
	} `json:"function"`
}

type tool struct {
	permission executor.Tool
	spec       toolSpec
	run        func(root *os.Root, args toolArgs) (string, error)
}

type toolArgs struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Name    string `json:"name"`
	Skill   string `json:"skill"`
}

func newTool(permission executor.Tool, name, description string, params []string, run func(*os.Root, toolArgs) (string, error)) tool {
	props := map[string]any{}
	for _, p := range params {
		props[p] = map[string]any{"type": "string"}
	}
	t := tool{permission: permission, run: run}
	t.spec.Type = "function"
	t.spec.Function.Name = name
	t.spec.Function.Description = description
	t.spec.Function.Parameters = map[string]any{"type": "object", "properties": props, "required": params}
	return t
}

var allTools = []tool{
	newTool(executor.ToolRead, "list_files",
		"Lista os arquivos e pastas de um diretório do repositório. Use \".\" para a raiz.",
		[]string{"path"}, listFiles),
	newTool(executor.ToolRead, "read_file",
		"Lê o conteúdo de um arquivo de texto do repositório.",
		[]string{"path"}, readFile),
	newTool(executor.ToolEdit, "write_file",
		"Cria ou substitui um arquivo do repositório com o conteúdo completo informado.",
		[]string{"path", "content"}, writeFile),
}

// toolsFor devolve só as ferramentas que as permissões liberam.
func toolsFor(permissions []executor.Tool) (map[string]tool, error) {
	out := map[string]tool{}
	for _, p := range permissions {
		found := false
		for _, t := range allTools {
			if t.permission == p {
				out[t.spec.Function.Name] = t
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("the Agent Runtime does not support the %q permission yet", p)
		}
	}
	return out, nil
}

// errDenied marca o que o harness se recusa a fazer.
var errDenied = errors.New("access denied")

// checkPath protege arquivos que o modelo não deve ver nem alterar.
// Sair da pasta do repositório já é impedido pelo os.Root.
func checkPath(path string) error {
	for _, part := range strings.Split(filepath.ToSlash(filepath.Clean(path)), "/") {
		lower := strings.ToLower(part)
		if lower == ".git" || (strings.HasPrefix(lower, ".env") && lower != ".env.example") {
			return fmt.Errorf("%w: %s is protected", errDenied, part)
		}
	}
	if !filepath.IsLocal(path) {
		return fmt.Errorf("%w: use a relative path inside the repository", errDenied)
	}
	return nil
}

func listFiles(root *os.Root, a toolArgs) (string, error) {
	entries, err := fs.ReadDir(root.FS(), filepath.ToSlash(filepath.Clean(a.Path)))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, e := range entries {
		b.WriteString(e.Name())
		if e.IsDir() {
			b.WriteString("/")
		}
		b.WriteString("\n")
	}
	if b.Len() == 0 {
		return "(empty directory)", nil
	}
	return b.String(), nil
}

func readFile(root *os.Root, a toolArgs) (string, error) {
	f, err := root.Open(a.Path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxFileBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxFileBytes {
		return string(data[:maxFileBytes]) + "\n[file truncated]", nil
	}
	return string(data), nil
}

func writeFile(root *os.Root, a toolArgs) (string, error) {
	if dir := filepath.Dir(a.Path); dir != "." {
		if err := root.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
	}
	if err := root.WriteFile(a.Path, []byte(a.Content), 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("wrote %s (%d bytes)", a.Path, len(a.Content)), nil
}

// parseArgs converte o JSON de argumentos que o modelo escreveu.
func parseArgs(raw string) (toolArgs, map[string]any, error) {
	var args toolArgs
	var input map[string]any
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return args, nil, fmt.Errorf("arguments are not valid JSON: %w", err)
	}
	if err := json.Unmarshal([]byte(raw), &input); err != nil {
		return args, nil, err
	}
	return args, input, nil
}
