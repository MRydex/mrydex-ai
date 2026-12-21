//go:build windows

package hooks

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// command arma el proceso. Un `.cmd` o `.bat` (un shim de node, por ejemplo) solo corre a través de cmd.exe,
// que vuelve a interpretar la línea: cada argumento va entre comillas y, si alguno trae un carácter que
// cmd.exe expande o que cierra las comillas, no se corre nada (nil).
func command(ctx context.Context, program string, args ...string) *exec.Cmd {
	ext := strings.ToLower(filepath.Ext(program))
	if ext != ".cmd" && ext != ".bat" {
		return exec.CommandContext(ctx, program, args...)
	}
	systemRoot := os.Getenv("SystemRoot")
	if systemRoot == "" {
		return nil
	}
	shell := filepath.Join(systemRoot, "System32", "cmd.exe")
	var line strings.Builder
	for i, arg := range append([]string{program}, args...) {
		if strings.ContainsAny(arg, "\"%!^\r\n") || strings.HasSuffix(arg, `\`) {
			return nil
		}
		if i > 0 {
			line.WriteByte(' ')
		}
		line.WriteString(`"` + arg + `"`)
	}
	cmd := exec.CommandContext(ctx, shell)
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `"` + shell + `" /d /s /c "` + line.String() + `"`}
	return cmd
}
