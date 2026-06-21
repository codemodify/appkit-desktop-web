package pkg

import (
	"errors"
	"syscall"
	"testing"

	thin "github.com/codemodify/appkit-desktop-web-thin/pkg"
)

func TestWorkerConfigJSONRoundTrip(t *testing.T) {
	in := thin.Config{
		URL:    "https://example.com",
		Title:  "Example",
		Width:  800,
		Height: 600,
		Debug:  true,
	}

	payload, err := WorkerConfigJSON(in)
	if err != nil {
		t.Fatalf("WorkerConfigJSON() error = %v", err)
	}

	out, err := ParseWorkerConfig(payload)
	if err != nil {
		t.Fatalf("ParseWorkerConfig() error = %v", err)
	}
	if out != in {
		t.Fatalf("round trip = %+v, want %+v", out, in)
	}
}

func TestWorkerConfigJSONTrayRoundTrip(t *testing.T) {
	in := thin.Config{
		URL:            "https://example.com",
		Title:          "Example",
		Width:          thin.DefaultWidth,
		Height:         thin.DefaultHeight,
		Tray:           true,
		MinimizeToTray: thin.BoolPtr(true),
		CloseToTray:    thin.BoolPtr(true),
		TrayIcon:       "/tmp/icon.png",
	}

	payload, err := WorkerConfigJSON(in)
	if err != nil {
		t.Fatalf("WorkerConfigJSON() error = %v", err)
	}

	out, err := ParseWorkerConfig(payload)
	if err != nil {
		t.Fatalf("ParseWorkerConfig() error = %v", err)
	}
	if out.URL != in.URL || out.Title != in.Title || out.Tray != in.Tray || out.TrayIcon != in.TrayIcon {
		t.Fatalf("round trip = %+v, want %+v", out, in)
	}
	outMin, outClose := out.TrayBehavior()
	inMin, inClose := in.TrayBehavior()
	if outMin != inMin || outClose != inClose {
		t.Fatalf("tray behavior = (%v,%v), want (%v,%v)", outMin, outClose, inMin, inClose)
	}
}

func TestSignalFromExitCode(t *testing.T) {
	sig, ok := SignalFromExitCode(128 + int(syscall.SIGSEGV))
	if !ok {
		t.Fatal("SignalFromExitCode() ok = false")
	}
	if sig != syscall.SIGSEGV {
		t.Fatalf("signal = %v, want SIGSEGV", sig)
	}

	_, ok = SignalFromExitCode(1)
	if ok {
		t.Fatal("SignalFromExitCode(1) ok = true, want false")
	}
}

func TestErrCrashedMessage(t *testing.T) {
	err := &ErrCrashed{Signal: syscall.SIGSEGV, Code: 139}
	if got := err.Error(); got != "webview crashed: signal segmentation fault" {
		t.Fatalf("Error() = %q", got)
	}
}

func TestErrCrashedType(t *testing.T) {
	err := &ErrCrashed{Signal: syscall.SIGABRT}
	var crashed *ErrCrashed
	if !errors.As(err, &crashed) {
		t.Fatal("errors.As() = false, want true")
	}
}