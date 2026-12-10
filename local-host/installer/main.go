// BentoPDF Local Host one-click Windows installer.
// Original project: BentoPDF by Alam, https://github.com/alam00000/bentopdf
// License: AGPL-3.0. Per-user install, no admin rights, no Node needed:
// the payload already contains the launcher and the built BentoPDF files.
package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed payload.zip
var payload []byte

func installDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(base, "BentoPDFLocalHost")
}

func extract() error {
	dir := installDir()
	reader, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return err
	}
	for _, f := range reader.File {
		target := filepath.Join(dir, filepath.FromSlash(f.Name))
		if target != dir && !strings.HasPrefix(target, dir+string(os.PathSeparator)) {
			continue
		}
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(target, 0755)
			continue
		}
		_ = os.MkdirAll(filepath.Dir(target), 0755)
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(target)
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		_ = out.Close()
		_ = rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func main() {
	for _, a := range os.Args[1:] {
		if a == "--uninstall" {
			script := filepath.Join(installDir(), "local-host", "uninstall-windows.ps1")
			cmd := exec.Command("powershell", "-ExecutionPolicy", "Bypass", "-File", script)
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			_ = cmd.Run()
			return
		}
	}
	fmt.Println("Installing BentoPDF Local Host edition...")
	fmt.Println("Original: BentoPDF by Alam, AGPL-3.0.")
	if err := extract(); err != nil {
		fmt.Println("Install failed:", err)
		fmt.Println("Press Enter to close.")
		_, _ = fmt.Scanln()
		os.Exit(1)
	}
	// The PowerShell step shows the permission tab and makes shortcuts.
	// It needs no admin rights and no Node.js.
	script := filepath.Join(installDir(), "local-host", "install-windows.ps1")
	cmd := exec.Command("powershell", "-ExecutionPolicy", "Bypass", "-File", script)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Println("Files installed, but shortcut setup reported:", err)
		fmt.Println("Open BentoPDF-Local-Host.exe in", installDir())
	}
}
