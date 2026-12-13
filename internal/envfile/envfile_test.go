package envfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	content := "# comentário\nOSAMU_T_NOVA=\"valor\"\nOSAMU_T_DEFINIDA=arquivo\nsem-igual\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OSAMU_T_DEFINIDA", "terminal")
	t.Setenv("OSAMU_T_NOVA", "")
	if err := os.Unsetenv("OSAMU_T_NOVA"); err != nil {
		t.Fatal(err)
	}

	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("OSAMU_T_NOVA"); got != "valor" {
		t.Errorf("nova = %q", got)
	}
	if got := os.Getenv("OSAMU_T_DEFINIDA"); got != "terminal" {
		t.Errorf("o terminal deve ter prioridade: %q", got)
	}
}

func TestLoadMissingAndUnreadable(t *testing.T) {
	if err := Load(filepath.Join(t.TempDir(), "nada")); err != nil {
		t.Errorf("arquivo ausente: %v", err)
	}
	if err := Load(t.TempDir()); err == nil {
		t.Error("um diretório deveria dar erro")
	}
}
