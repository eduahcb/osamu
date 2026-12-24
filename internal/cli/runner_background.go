package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

// connectedMarker abre a linha que o runner escreve ao conectar. Quem o liga em segundo
// plano espera por ela no log; mude os dois juntos.
const connectedMarker = "runner is connected to "

const maxLogSize = 5 << 20

var (
	// Trocáveis pelos testes: o binário que vira o runner e quanto esperar pela conexão.
	runnerExe      = os.Executable
	connectTimeout = 10 * time.Second
	// hangup manda o SIGHUP ao runner, que recarrega os provedores.
	hangup = func(pid int) error { return syscall.Kill(pid, syscall.SIGHUP) }
)

func pidPath(home string) string { return filepath.Join(home, "runner.pid") }
func logPath(home string) string { return filepath.Join(home, "runner.log") }

// runningPID devolve o pid do runner em segundo plano, se ele está de pé. Um arquivo de pid
// que sobrou (a máquina reiniciou, o processo caiu) é apagado, e o pid só vale se o processo
// for mesmo um `osamu runner --foreground`: o número pode ter sido reaproveitado.
func runningPID(home string) (int, bool) {
	data, err := os.ReadFile(pidPath(home))
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err == nil && pid > 0 && isOurRunner(pid) {
		return pid, true
	}
	_ = os.Remove(pidPath(home))
	return 0, false
}

// reloadRunner avisa o runner em segundo plano, se há um, de que os provedores mudaram: ele
// recarrega sem reiniciar. Sem runner, não diz nada. Devolve se avisou.
func reloadRunner(s streams, quiet bool) bool {
	home, err := Home()
	if err != nil {
		return false
	}
	pid, ok := runningPID(home)
	if !ok {
		return false
	}
	if err := hangup(pid); err != nil {
		fmt.Fprintf(s.err, "warning: could not tell the runner (pid %d) to reload: %v. Restart it with `osamu runner stop` and `osamu runner`.\n", pid, err)
		return false
	}
	if !quiet {
		fmt.Fprintln(s.out, "The runner reloaded the providers.")
	}
	return true
}

func isOurRunner(pid int) bool {
	if err := syscall.Kill(pid, 0); err != nil && !errors.Is(err, syscall.EPERM) {
		return false
	}
	out, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "command=").Output()
	command := string(out)
	return err == nil && strings.Contains(command, " runner ") && strings.Contains(command, "--foreground")
}

// startInBackground liga o runner em outro processo, espera ele conectar e devolve o terminal.
func startInBackground(ctx context.Context, s streams, creds Credentials, f agentFlags) error {
	home, err := Home()
	if err != nil {
		return err
	}
	if pid, ok := runningPID(home); ok {
		return fmt.Errorf("the runner is already running (pid %d): see `osamu runner status`, or `osamu runner stop` to restart it", pid)
	}
	exe, err := runnerExe()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return err
	}
	if info, err := os.Stat(logPath(home)); err == nil && info.Size() > maxLogSize {
		_ = os.Rename(logPath(home), logPath(home)+".1")
	}
	logFile, err := os.OpenFile(logPath(home), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer logFile.Close()
	start, _ := logFile.Seek(0, io.SeekEnd)

	args := []string{"runner", "--foreground", "--max-turns", strconv.Itoa(f.maxTurns), "--timeout", f.timeout.String()}
	if f.engine != "" {
		args = append(args, "--executor", f.engine) // sem a flag, o processo segue a configuração
	}
	if f.model != "" {
		args = append(args, "--model", f.model)
	}
	if f.envFile != "" {
		args = append(args, "--env-file", f.envFile)
	}
	cmd := exec.Command(exe, args...)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // não morre com o terminal
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not start the runner: %w", err)
	}
	pid := cmd.Process.Pid
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	if err := os.WriteFile(pidPath(home), []byte(strconv.Itoa(pid)+"\n"), 0o600); err != nil {
		_ = cmd.Process.Kill()
		return err
	}
	fail := func(err error) error {
		_ = os.Remove(pidPath(home))
		return err
	}

	deadline := time.NewTimer(connectTimeout)
	defer deadline.Stop()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			text := logSince(home, start)
			if strings.Contains(text, connectedMarker) {
				fmt.Fprintf(s.out, "runner is connected to %s (pid %d)\n  logs: osamu runner logs    stop: osamu runner stop\n", creds.Server, pid)
				return nil
			}
			// A primeira tentativa que falha já basta: quem liga o runner quer saber agora, e não
			// depois de uma fila de tentativas. (O modo --foreground é que insiste em reconectar.)
			if strings.Contains(text, notConnectedMarker) {
				stopChild(cmd, exited)
				return fail(fmt.Errorf("could not connect to %s: %s (is the server running?)", creds.Server, whyNotConnected(text)))
			}
		case <-exited:
			// A última linha do log é o motivo: chave recusada, configuração errada...
			return fail(fmt.Errorf("the runner stopped before connecting: %s", lastLine(logSince(home, start))))
		case <-deadline.C:
			stopChild(cmd, exited)
			return fail(fmt.Errorf("could not connect to %s in %s: is the server running? (see `osamu runner logs`)", creds.Server, connectTimeout))
		case <-ctx.Done():
			_ = cmd.Process.Kill()
			return fail(ctx.Err())
		}
	}
}

// notConnectedMarker é o que o cliente do runner registra quando uma tentativa falha.
const notConnectedMarker = "not connected, retrying"

func stopChild(cmd *exec.Cmd, exited <-chan struct{}) {
	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-exited:
	case <-time.After(2 * time.Second):
		_ = cmd.Process.Kill()
	}
}

// whyNotConnected tira do log o motivo da falha, sem o resto da linha.
func whyNotConnected(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if !strings.Contains(line, notConnectedMarker) {
			continue
		}
		if strings.Contains(line, "connection refused") {
			return "connection refused"
		}
		if _, quoted, ok := strings.Cut(line, "error="); ok {
			if reason, err := strconv.Unquote(quoted); err == nil {
				return reason
			}
			return quoted
		}
	}
	return "see `osamu runner logs`"
}

// logSince lê o que o log ganhou desde a posição dada.
func logSince(home string, from int64) string {
	f, err := os.Open(logPath(home))
	if err != nil {
		return ""
	}
	defer f.Close()
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return ""
	}
	data, _ := io.ReadAll(f)
	return string(data)
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
		return last
	}
	return "see `osamu runner logs`"
}

func runnerStopCmd(s streams) *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the background runner",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			home, err := Home()
			if err != nil {
				return err
			}
			return stopRunner(s, home)
		},
	}
}

// stopRunner encerra o runner em segundo plano, se houver um, e espera ele sair.
func stopRunner(s streams, home string) error {
	pid, ok := runningPID(home)
	if !ok {
		fmt.Fprintln(s.out, "runner is not running")
		return nil
	}
	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
		return fmt.Errorf("could not stop the runner (pid %d): %w", pid, err)
	}
	// Uma execução em andamento é cancelada antes de ele sair.
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if !isOurRunner(pid) {
			_ = os.Remove(pidPath(home))
			fmt.Fprintf(s.out, "runner stopped (pid %d)\n", pid)
			return nil
		}
	}
	return fmt.Errorf("the runner (pid %d) did not stop in 15s: `kill -9 %d` ends it", pid, pid)
}

func runnerStatusCmd(s streams) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Tell whether the runner is running in the background",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			home, err := Home()
			if err != nil {
				return err
			}
			pid, running := runningPID(home)
			server := ""
			if creds, err := LoadCredentials(); err == nil {
				server = creds.Server
			}
			var since *time.Time
			if info, err := os.Stat(pidPath(home)); running && err == nil {
				t := info.ModTime()
				since = &t
			}
			if asJSON {
				return s.json(map[string]any{"running": running, "pid": pid, "server": server, "since": since})
			}
			if !running {
				fmt.Fprintln(s.out, "runner is not running")
				return nil
			}
			fmt.Fprintf(s.out, "runner is running (pid %d, since %s)\n  server: %s\n", pid, since.Format("2006-01-02 15:04"), server)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

func runnerLogsCmd(s streams) *cobra.Command {
	var lines int
	var follow bool
	cmd := &cobra.Command{
		Use:   "logs",
		Short: "Show the background runner's log",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			home, err := Home()
			if err != nil {
				return err
			}
			data, err := os.ReadFile(logPath(home))
			if errors.Is(err, os.ErrNotExist) {
				fmt.Fprintln(s.out, "no runner log yet: start the runner with `osamu runner`")
				return nil
			}
			if err != nil {
				return err
			}
			all := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
			if lines >= 0 && len(all) > lines {
				all = all[len(all)-lines:]
			}
			if len(data) > 0 {
				fmt.Fprintln(s.out, strings.Join(all, "\n"))
			}
			if !follow {
				return nil
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return followLog(ctx, s.out, logPath(home), int64(len(data)))
		},
	}
	cmd.Flags().IntVarP(&lines, "lines", "n", 50, "how many lines from the end to show")
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "keep showing new lines as they arrive (Ctrl+C quits)")
	return cmd
}

// followLog imprime o que o arquivo ganha depois da posição, até o contexto acabar.
func followLog(ctx context.Context, w io.Writer, path string, pos int64) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(250 * time.Millisecond):
		}
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		if info, err := f.Stat(); err == nil && info.Size() < pos {
			pos = 0 // o log foi trocado (rotação)
		}
		_, _ = f.Seek(pos, io.SeekStart)
		n, _ := io.Copy(w, bufio.NewReader(f))
		pos += n
		f.Close()
	}
}
