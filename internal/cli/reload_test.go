package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/eduahcb/osamu/internal/runner/providers"
)

// fakeHangup troca o envio do SIGHUP por um registro dos pids avisados.
func fakeHangup(t *testing.T) *[]int {
	t.Helper()
	var pids []int
	old := hangup
	hangup = func(pid int) error { pids = append(pids, pid); return nil }
	t.Cleanup(func() { hangup = old })
	return &pids
}

// Com um runner em segundo plano, os comandos que mudam os provedores o avisam; sem runner, ficam quietos.
func TestProviderCommandsTellTheRunningRunnerToReload(t *testing.T) {
	home := isolate(t)
	loggedIn(t)
	asOsamu(t, 10*time.Second)
	pids := fakeHangup(t)
	const reloaded = "The runner reloaded the providers."

	// Sem runner: nada a avisar e nenhuma linha a mais.
	out, _, err := osamu(t, "", "provider", "add", "claude", "--type", "claude-code")
	if err != nil || strings.Contains(out, "reloaded") || len(*pids) != 0 {
		t.Fatalf("without a runner: %q, %v, signaled %v", out, err, *pids)
	}

	if _, _, err := osamu(t, "", "runner"); err != nil {
		t.Fatal(err)
	}
	pid, ok := runningPID(home)
	if !ok {
		t.Fatal("the runner is not running")
	}
	for _, args := range [][]string{
		{"provider", "add", "other", "--type", "claude-code"},
		{"provider", "default", "other"},
		{"provider", "remove", "other"},
		{"config", "set", "model", "m"},
	} {
		before := len(*pids)
		out, _, err := osamu(t, "", args...)
		if err != nil || !strings.Contains(out, reloaded) || len(*pids) != before+1 || (*pids)[before] != pid {
			t.Errorf("%v: %q, %v, signaled %v (want pid %d)", args, out, err, *pids, pid)
		}
	}

	// Com --json a saída continua sendo só o JSON, e o runner é avisado do mesmo jeito.
	before := len(*pids)
	out, _, err = osamu(t, "", "provider", "add", "json-one", "--type", "claude-code", "--json")
	if err != nil || strings.Contains(out, "reloaded") || len(*pids) != before+1 {
		t.Errorf("--json: %q, %v, signaled %v", out, err, *pids)
	}

	// Um erro ao avisar não desfaz o que foi salvo: só um aviso.
	hangup = func(int) error { return errors.New("operation not permitted") }
	var o, e bytes.Buffer
	if err := Execute(strings.NewReader(""), &o, &e, []string{"provider", "default", "claude"}); err != nil || !strings.Contains(e.String(), "could not tell the runner") {
		t.Errorf("failed signal: %v, stderr %q", err, e.String())
	}
}

// O runner de verdade recebe o SIGHUP, recarrega e continua de pé.
func TestTheRunnerSurvivesAndReloadsOnSIGHUP(t *testing.T) {
	home := isolate(t)
	loggedIn(t)
	asOsamu(t, 10*time.Second)
	if _, _, err := osamu(t, "", "runner"); err != nil {
		t.Fatal(err)
	}
	pid, _ := runningPID(home)
	if _, _, err := osamu(t, "", "provider", "add", "claude", "--type", "claude-code"); err != nil {
		t.Fatal(err)
	}
	waitLog(t, "runner: reloaded 1 provider")
	if again, ok := runningPID(home); !ok || again != pid {
		t.Fatalf("the runner died or changed: %d %v (was %d)", again, ok, pid)
	}
}

func TestReloadOnHangupSwapsTheProvidersAndAnnouncesAgain(t *testing.T) {
	reg := providers.New(providers.Set{Providers: []providers.Provider{{Name: "old", Type: providers.TypeClaude}}}, 1)
	hup := make(chan os.Signal)
	announced := make(chan struct{}, 4)
	var log bytes.Buffer
	fail := false
	load := func() (providers.Set, error) {
		if fail {
			return providers.Set{}, errors.New("config.json is broken")
		}
		return providers.Set{Providers: []providers.Provider{{Name: "new", Type: providers.TypeClaude}, {Name: "new2", Type: providers.TypeClaude}}}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		reloadOnHangup(ctx, hup, reg, load, func() { announced <- struct{}{} }, &log)
	}()
	wait := func() {
		t.Helper()
		select {
		case <-announced:
		case <-time.After(5 * time.Second):
			t.Fatal("no announce after the signal")
		}
	}

	hup <- os.Interrupt // qualquer sinal: o canal só diz que chegou um
	wait()
	if c, err := reg.Choose("", ""); err != nil || c.Provider != "new" {
		t.Errorf("after reload: %+v, %v", c, err)
	}
	if _, err := reg.Choose("old", ""); err == nil {
		t.Error("the old provider must be gone")
	}

	// Config ilegível: segue com o que tinha, avisa no log, não anuncia.
	fail = true
	hup <- os.Interrupt
	hup <- os.Interrupt // o segundo só volta depois de o primeiro ser tratado
	select {
	case <-announced:
		t.Error("announced after a failed reload")
	default:
	}
	if c, err := reg.Choose("", ""); err != nil || c.Provider != "new" {
		t.Errorf("after a failed reload: %+v, %v", c, err)
	}
	cancel()
	<-done
	if text := log.String(); !strings.Contains(text, "reloaded 2 providers") || !strings.Contains(text, "keeping the old ones") {
		t.Errorf("log = %q", text)
	}
}
