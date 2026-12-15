package gitorigin

import (
	"errors"
	"testing"
)

func TestNormalize(t *testing.T) {
	same := []string{
		"git@github.com:o/r.git",
		"git@github.com:o/r",
		"https://github.com/o/r",
		"https://github.com/o/r.git",
		"https://github.com/o/r/",
		"https://github.com/o/r.git/",
		"HTTPS://GitHub.COM/o/r",
		"https://user:token@github.com/o/r.git",
		"ssh://git@github.com/o/r.git",
		"ssh://git@github.com:22/o/r.git",
		"http://github.com/o/r",
		"github.com:o/r.git",
		"  https://github.com/o/r\n",
	}
	for _, in := range same {
		got, err := Normalize(in)
		if err != nil || got != "github.com/o/r" {
			t.Errorf("Normalize(%q) = %q, %v; want github.com/o/r", in, got, err)
		}
	}

	other := map[string]string{
		"https://gitlab.com/group/sub/proj.git": "gitlab.com/group/sub/proj",
		"git@gitlab.com:group/sub/proj.git":     "gitlab.com/group/sub/proj",
		// O caminho mantém as maiúsculas: só o host é case-insensitive.
		"https://github.com/Owner/Repo": "github.com/Owner/Repo",
		// Repositório no disco, como o "GitHub" dos testes.
		"/tmp/osamu-origin/":           "/tmp/osamu-origin",
		"file:///tmp/osamu-origin.git": "/tmp/osamu-origin.git",
		"/tmp/a/../osamu-origin":       "/tmp/osamu-origin",
	}
	for in, want := range other {
		got, err := Normalize(in)
		if err != nil || got != want {
			t.Errorf("Normalize(%q) = %q, %v; want %q", in, got, err, want)
		}
	}

	if a, _ := Normalize("https://github.com/Owner/Repo"); a == "github.com/owner/repo" {
		t.Error("the path must keep its case")
	}
}

func TestNormalizeRejects(t *testing.T) {
	for _, in := range []string{"", "  ", "relativo/pasta", "github.com", "https://github.com", "https://github.com/",
		"git@github.com:", "/", "https://", "has space/x", "https://github.com/o r"} {
		if got, err := Normalize(in); !errors.Is(err, ErrInvalid) {
			t.Errorf("Normalize(%q) = %q, %v; want ErrInvalid", in, got, err)
		}
	}
}

func TestName(t *testing.T) {
	for in, want := range map[string]string{"github.com/o/r": "r", "gitlab.com/g/s/p": "p", "/tmp/x/repo": "repo"} {
		if got := Name(in); got != want {
			t.Errorf("Name(%q) = %q, want %q", in, got, want)
		}
	}
}
