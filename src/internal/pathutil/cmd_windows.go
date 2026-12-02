//go:build windows

package pathutil

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

func hideCmdWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

func revealFile(exe string) error {
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CmdLine: fmt.Sprintf(`explorer.exe /select,"%s"`, exe),
	}
	return cmd.Start()
}

func pickFolderPlatform() (string, error) {
	ps := `[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; ` +
		`Add-Type -AssemblyName System.Windows.Forms; ` +
		`Add-Type -AssemblyName System.Drawing; ` +
		`Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class WinTop { ` +
		`[StructLayout(LayoutKind.Sequential)] public struct FLASHWINFO { public uint cbSize; public IntPtr hwnd; public uint dwFlags; public uint uCount; public uint dwTimeout; } ` +
		`[DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hWnd); ` +
		`[DllImport("user32.dll")] public static extern IntPtr GetActiveWindow(); ` +
		`[DllImport("user32.dll")] public static extern bool FlashWindowEx(ref FLASHWINFO pwfi); ` +
		`public static void Flash(IntPtr h) { FLASHWINFO f = new FLASHWINFO(); f.cbSize = (uint)Marshal.SizeOf(f); f.hwnd = h; f.dwFlags = 3; f.uCount = 5; f.dwTimeout = 150; FlashWindowEx(ref f); } }'; ` +
		`$owner = New-Object System.Windows.Forms.Form; ` +
		`$owner.TopMost = $true; $owner.StartPosition = 'CenterScreen'; $owner.ShowInTaskbar = $false; $owner.FormBorderStyle = 'None'; $owner.Size = New-Object System.Drawing.Size(1,1); $owner.Opacity = 0; ` +
		`$timer = New-Object System.Windows.Forms.Timer; $timer.Interval = 120; ` +
		`$timer.Add_Tick({ $timer.Stop(); $h = [WinTop]::GetActiveWindow(); if ($h -ne [IntPtr]::Zero) { [WinTop]::SetForegroundWindow($h); [WinTop]::Flash($h) } }); ` +
		`$timer.Start(); ` +
		`$d = New-Object System.Windows.Forms.FolderBrowserDialog; $d.ShowNewFolderButton = $true; ` +
		`if ($d.ShowDialog($owner) -eq [System.Windows.Forms.DialogResult]::OK) { Write-Output $d.SelectedPath }; ` +
		`$timer.Dispose(); $owner.Dispose()`

	cmd := exec.Command("powershell", "-NoProfile", "-STA", "-WindowStyle", "Hidden", "-Command", ps)
	hideCmdWindow(cmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}
