package cli

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestMain deixa o binário de teste fazer o papel do `osamu`: o runner em segundo plano
// é um processo novo, e aqui esse processo é o próprio teste, chamado com OSAMU_TEST_CLI=1.
func TestMain(m *testing.M) {
	if os.Getenv("OSAMU_TEST_CLI") == "1" {
		if err := Execute(os.Stdin, os.Stdout, os.Stderr, os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// asOsamu faz o runner em segundo plano rodar este binário de teste, e o encerra no fim.
func asOsamu(t *testing.T, wait time.Duration) {
	t.Helper()
	t.Setenv("OSAMU_TEST_CLI", "1")
	oldExe, oldWait := runnerExe, connectTimeout
	runnerExe, connectTimeout = func() (string, error) { return os.Args[0], nil }, wait
	t.Cleanup(func() {
		runnerExe, connectTimeout = oldExe, oldWait
		osamu(t, "", "runner", "stop")
	})
}

func TestRunnerInTheBackground(t *testing.T) {
	home := isolate(t)
	srv := loggedIn(t)
	asOsamu(t, 10*time.Second)

	// Conecta, avisa e devolve o terminal.
	start := time.Now()
	out, _, err := osamu(t, "", "runner")
	if err != nil || !strings.Contains(out, "runner is connected to "+srv.URL) {
		t.Fatalf("runner = %q, %v", out, err)
	}
	if time.Since(start) > 8*time.Second {
		t.Fatal("the runner held the terminal")
	}
	pid, ok := runningPID(home)
	if !ok || !strings.Contains(out, fmt.Sprintf("pid %d", pid)) {
		t.Fatalf("pid file: %d %v, out %q", pid, ok, out)
	}

	out, _, _ = osamu(t, "", "runner", "status")
	if !strings.Contains(out, "runner is running") || !strings.Contains(out, srv.URL) {
		t.Fatalf("status = %q", out)
	}
	out, _, _ = osamu(t, "", "runner", "status", "--json")
	if status := jsonOf[struct {
		Running bool
		Pid     int
	}](t, out); !status.Running || status.Pid != pid {
		t.Fatalf("status --json = %q", out)
	}

	// O log do processo tem a conexão (e é só do dono).
	out, _, _ = osamu(t, "", "runner", "logs")
	if !strings.Contains(out, "runner is connected to "+srv.URL) {
		t.Fatalf("logs = %q", out)
	}
	if info, err := os.Stat(logPath(home)); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("log mode = %v, %v", info, err)
	}
	if out, _, _ = osamu(t, "", "runner", "logs", "-n", "0"); strings.TrimSpace(out) != "" {
		t.Fatalf("logs -n 0 = %q", out)
	}

	// Um segundo não sobe.
	if _, _, err := osamu(t, "", "runner"); err == nil || !strings.Contains(err.Error(), "already running") {
		t.Fatalf("a second runner: %v", err)
	}

	// stop encerra de verdade.
	out, _, err = osamu(t, "", "runner", "stop")
	if err != nil || !strings.Contains(out, "runner stopped") {
		t.Fatalf("stop = %q, %v", out, err)
	}
	if syscall.Kill(pid, 0) == nil && isOurRunner(pid) {
		t.Fatal("the process is still running")
	}
	if _, err := os.Stat(pidPath(home)); err == nil {
		t.Fatal("the pid file stayed")
	}
	if out, _, _ = osamu(t, "", "runner", "status"); !strings.Contains(out, "runner is not running") {
		t.Fatalf("status after stop = %q", out)
	}
	if out, _, _ = osamu(t, "", "runner", "stop"); !strings.Contains(out, "runner is not running") {
		t.Fatalf("stop again = %q", out)
	}
}

func TestRunnerBackgroundSaysWhyItCouldNotConnect(t *testing.T) {
	home := isolate(t)
	srv := loggedIn(t)
	asOsamu(t, 1500*time.Millisecond)

	// Server fora do ar: falha com o motivo, em vez de ficar tentando em silêncio.
	srv.Close()
	start := time.Now()
	_, _, err := osamu(t, "", "runner")
	if err == nil || !strings.Contains(err.Error(), "could not connect to "+srv.URL+": connection refused") {
		t.Fatalf("server down: %v", err)
	}
	if time.Since(start) > 1200*time.Millisecond {
		t.Fatalf("it waited %s: a refused connection must fail at once", time.Since(start))
	}
	if _, ok := runningPID(home); ok {
		t.Fatal("a runner stayed behind")
	}
}

func TestRunnerBackgroundWithARejectedKey(t *testing.T) {
	home := isolate(t)
	srv := newFakeServer(t)
	if err := SaveCredentials(Credentials{Server: srv.URL, Key: "osu_revogada"}); err != nil {
		t.Fatal(err)
	}
	asOsamu(t, 10*time.Second)

	start := time.Now()
	_, _, err := osamu(t, "", "runner")
	if err == nil || !strings.Contains(err.Error(), "osamu login") {
		t.Fatalf("rejected key: %v", err)
	}
	if time.Since(start) > 8*time.Second {
		t.Fatal("it waited for the timeout instead of seeing the process exit")
	}
	if _, ok := runningPID(home); ok {
		t.Fatal("a runner stayed behind")
	}
}

func TestStalePidFileIsIgnored(t *testing.T) {
	home := isolate(t)
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	// O pid do próprio teste não é um runner: o arquivo é lixo e não pode levar um SIGTERM.
	if err := os.WriteFile(pidPath(home), []byte(fmt.Sprint(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, _, err := osamu(t, "", "runner", "stop"); err != nil || !strings.Contains(out, "not running") {
		t.Fatalf("stop = %q, %v", out, err)
	}
	if _, err := os.Stat(pidPath(home)); err == nil {
		t.Fatal("the stale pid file stayed")
	}
}

func TestRunnerLogsWithoutALog(t *testing.T) {
	isolate(t)
	if out, _, err := osamu(t, "", "runner", "logs"); err != nil || !strings.Contains(out, "no runner log yet") {
		t.Fatalf("logs = %q, %v", out, err)
	}
}
