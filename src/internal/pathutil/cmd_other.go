//go:build !windows

package pathutil

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func hideCmdWindow(cmd *exec.Cmd) {}

func revealFile(exe string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", "-R", exe).Start()
	}
	return exec.Command("xdg-open", filepath.Dir(exe)).Start()
}

func pickFolderPlatform() (string, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("osascript", "-e", `tell application "System Events" to activate`, "-e", `POSIX path of (choose folder)`)
	} else if _, err := exec.LookPath("zenity"); err == nil {
		cmd = exec.Command("zenity", "--file-selection", "--directory")
	} else if _, err := exec.LookPath("kdialog"); err == nil {
		cmd = exec.Command("kdialog", "--getexistingdirectory")
	} else {
		return "", fmt.Errorf("no folder picker tool found (zenity or kdialog required)")
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		// 用户取消选择时返回空路径而非报错
		return "", nil
	}
	return strings.TrimSpace(out.String()), nil
}
