package pkg

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	thin "github.com/codemodify/appkit-desktop-web-thin/pkg"
)

const WorkerFlag = "--worker"

// ErrCrashed is returned when the renderer worker exits due to a signal.
type ErrCrashed struct {
	Signal syscall.Signal
	Code   int
}

func (e *ErrCrashed) Error() string {
	return fmt.Sprintf("webview crashed: signal %s", e.Signal)
}

// WorkerConfigJSON encodes config for the --worker child process.
func WorkerConfigJSON(cfg thin.Config) (string, error) {
	if err := cfg.Validate(); err != nil {
		return "", err
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		return "", fmt.Errorf("encode worker config: %w", err)
	}
	return string(b), nil
}

// ParseWorkerConfig decodes config from a --worker JSON argument.
func ParseWorkerConfig(jsonArg string) (thin.Config, error) {
	var cfg thin.Config
	if err := json.Unmarshal([]byte(jsonArg), &cfg); err != nil {
		return thin.Config{}, fmt.Errorf("decode worker config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return thin.Config{}, err
	}
	return cfg, nil
}

// SignalFromExitCode maps a worker exit code to a signal when the child
// died from one (exit code = 128 + signal number on Unix).
func SignalFromExitCode(code int) (syscall.Signal, bool) {
	if code < 128 {
		return 0, false
	}
	sig := syscall.Signal(code - 128)
	return sig, true
}

func runSupervisor(cfg thin.Config, renderer Renderer) error {
	payload, err := WorkerConfigJSON(cfg)
	if err != nil {
		return err
	}

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable: %w", err)
	}

	cmd := exec.Command(exe, WorkerFlag, string(renderer), payload)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
				return &ErrCrashed{Signal: status.Signal(), Code: exitErr.ExitCode()}
			}
			if sig, ok := SignalFromExitCode(exitErr.ExitCode()); ok {
				return &ErrCrashed{Signal: sig, Code: exitErr.ExitCode()}
			}
			if exitErr.ExitCode() != 0 {
				return fmt.Errorf("renderer worker exited with code %d", exitErr.ExitCode())
			}
		}
		return err
	}
	return nil
}