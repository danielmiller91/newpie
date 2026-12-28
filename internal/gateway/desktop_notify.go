package gateway

import (
	"context"
	"errors"
	"html"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/yetone/magpie/internal/proc"
)

var runDesktopNotifyCommand = func(cmd *exec.Cmd) error { return cmd.Run() }

func ShowDesktopOSNotification(title, body string) error {
	return showOSNotification(title, body)
}

func showOSNotification(title, body string) error {
	title, body = NotifyWords(title, body)
	if title == "" && body == "" {
		return errors.New("notification title or body is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd, err := desktopNotifyCommand(ctx, runtime.GOOS, title, body)
	if err != nil {
		return err
	}
	return runDesktopNotifyCommand(cmd)
}

func NotifyWords(title, body string) (string, string) {
	return notifyText(title, 256), notifyText(body, 1024)
}

func notifyText(s string, n int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\x00", ""))
	if len(s) > n {
		s = s[:n]
	}
	return strings.ToValidUTF8(s, "")
}

const (
	notifyTitleEnv = "MAGPIE_NOTIFY_TITLE"
	notifyBodyEnv  = "MAGPIE_NOTIFY_BODY"
)

func desktopNotifyCommand(ctx context.Context, goos, title, body string) (*exec.Cmd, error) {
	switch goos {
	case "darwin":
		script := `on run argv
display notification (item 2 of argv) with title (item 1 of argv)
end run`
		return proc.CommandContext(ctx, "/usr/bin/osascript", "-e", script, "--", title, body), nil
	case "linux":
		bin, err := proc.LookPath("notify-send")
		if err != nil {
			return nil, err
		}
		return proc.CommandContext(ctx, bin, "--", title, html.EscapeString(body)), nil
	case "windows":
		ps := `Add-Type -AssemblyName System.Windows.Forms; $n = New-Object System.Windows.Forms.NotifyIcon; $n.Icon = [System.Drawing.SystemIcons]::Information; $n.BalloonTipTitle = $env:` + notifyTitleEnv + `; $n.BalloonTipText = $env:` + notifyBodyEnv + ` + ' '; $n.Visible = $true; $n.ShowBalloonTip(4000); Start-Sleep -Milliseconds 4200; $n.Dispose()`
		cmd := proc.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", ps)
		cmd.Env = append(os.Environ(), notifyTitleEnv+"="+title, notifyBodyEnv+"="+body)
		return cmd, nil
	default:
		return nil, errors.New("notifications unavailable on " + goos)
	}
}
