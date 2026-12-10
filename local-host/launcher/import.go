package main

// Offline component-pack import (v0.3.0).
// Original project: BentoPDF by Alam, https://github.com/alam00000/bentopdf
// License: AGPL-3.0.
//
// A person with no internet on this PC can bring the component pack on a
// USB stick: either one BentoPDF-Components zip, its .part-00, .part-01...
// pieces selected together, or the seven component files themselves.
// Every file is checked against the same pinned SHA-256 list used for the
// one-time download, so a wrong or damaged pack is rejected, never run.

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// componentFileName is the file name each pinned component has inside the pack.
func componentFileName(c component) string { return filepath.Base(c.URL) }

func sha256File(path string) (string, error) {
	in, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer in.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, in); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// importComponents installs from local files already saved under dir.
// names maps a saved file path to the name the person picked.
func importComponents(saved map[string]string) error {
	// Case 1: split parts (.part-00, .part-01, ...) join into one pack zip.
	var partPaths []string
	for path, name := range saved {
		if strings.Contains(name, ".part-") {
			partPaths = append(partPaths, path)
		}
	}
	if len(partPaths) > 0 {
		sort.Slice(partPaths, func(i, j int) bool { return saved[partPaths[i]] < saved[partPaths[j]] })
		joined := filepath.Join(dataDir, "temp", "component-pack.zip")
		out, err := os.Create(joined)
		if err != nil {
			return err
		}
		for _, p := range partPaths {
			in, err := os.Open(p)
			if err != nil {
				out.Close()
				return err
			}
			_, err = io.Copy(out, in)
			in.Close()
			if err != nil {
				out.Close()
				return err
			}
		}
		if err := out.Close(); err != nil {
			return err
		}
		return importPackZip(joined)
	}

	// Case 2: one pack zip.
	for path, name := range saved {
		if strings.HasSuffix(strings.ToLower(name), ".zip") && len(saved) == 1 {
			// A single dist zip alone is not a full pack; importPackZip
			// will say which files are missing.
			return importPackZip(path)
		}
	}

	// Case 3: the seven component files picked together.
	byName := map[string]string{}
	for path, name := range saved {
		byName[filepath.Base(name)] = path
	}
	paths := make([]string, len(components))
	for i, c := range components {
		p, ok := byName[componentFileName(c)]
		if !ok {
			return fmt.Errorf("missing %s. Pick the component pack zip, all its .part pieces, or all seven component files", componentFileName(c))
		}
		paths[i] = p
	}
	return verifyAndInstall(paths)
}

// importPackZip extracts the seven known files from a pack zip (any folder
// depth), verifies checksums, and installs. Unknown entries are ignored.
func importPackZip(packPath string) error {
	reader, err := zip.OpenReader(packPath)
	if err != nil {
		return fmt.Errorf("that file is not a readable component pack zip (if you have .part pieces, select all of them together)")
	}
	defer reader.Close()
	dir := filepath.Join(dataDir, "temp", "pack")
	_ = os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	wanted := map[string]int{}
	for i, c := range components {
		wanted[componentFileName(c)] = i
	}
	paths := make([]string, len(components))
	for _, f := range reader.File {
		i, ok := wanted[filepath.Base(f.Name)]
		if !ok || f.FileInfo().IsDir() {
			continue
		}
		target := filepath.Join(dir, componentFileName(components[i]))
		rc, err := f.Open()
		if err != nil {
			return err
		}
		err = writeFile(target, rc, 0644)
		rc.Close()
		if err != nil {
			return err
		}
		paths[i] = target
	}
	for i, c := range components {
		if paths[i] == "" {
			return fmt.Errorf("pack is missing %s", componentFileName(c))
		}
	}
	return verifyAndInstall(paths)
}

func verifyAndInstall(paths []string) error {
	for i, c := range components {
		sum, err := sha256File(paths[i])
		if err != nil {
			return err
		}
		if sum != c.SHA {
			return fmt.Errorf("%s failed its SHA-256 check, so nothing was installed. Download or copy the pack again", componentFileName(c))
		}
	}
	staging := filepath.Join(dataDir, "dist-staging")
	_ = os.RemoveAll(staging)
	if err := os.MkdirAll(staging, 0755); err != nil {
		return err
	}
	return installAll(paths, staging)
}

// handleImport accepts the Settings file-picker upload. Files stream to
// local temp storage; nothing leaves this PC.
func handleImport(w http.ResponseWriter, r *http.Request) {
	s := loadSettings()
	if s.LocalHost == nil || !*s.LocalHost {
		sendJSON(w, 403, map[string]interface{}{"ok": false, "error": "Allow local host first, then import the component pack."})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 320<<20) // pack is about 220 MB
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		sendJSON(w, 400, map[string]interface{}{"ok": false, "error": "Upload did not arrive complete. Try again, or select all .part pieces together."})
		return
	}
	dir := filepath.Join(dataDir, "temp", "import")
	_ = os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		sendJSON(w, 500, map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}
	saved := map[string]string{}
	for _, headers := range r.MultipartForm.File {
		for _, h := range headers {
			src, err := h.Open()
			if err != nil {
				sendJSON(w, 400, map[string]interface{}{"ok": false, "error": err.Error()})
				return
			}
			target := filepath.Join(dir, filepath.Base(h.Filename))
			err = writeFile(target, src, 0644)
			src.Close()
			if err != nil {
				sendJSON(w, 500, map[string]interface{}{"ok": false, "error": err.Error()})
				return
			}
			saved[target] = filepath.Base(h.Filename)
		}
	}
	if len(saved) == 0 {
		sendJSON(w, 400, map[string]interface{}{"ok": false, "error": "No file picked."})
		return
	}
	setDownload(downloadState{State: "downloading", Message: "Importing component pack from this PC (no internet needed)..."})
	if err := importComponents(saved); err != nil {
		setDownload(downloadState{State: "error", Message: "Component pack import did not finish. BentoPDF is not offline-ready yet.", Error: err.Error()})
		sendJSON(w, 400, map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}
	setDownload(downloadState{State: "ready", Message: "Component pack imported. BentoPDF can now run locally offline."})
	sendJSON(w, 200, map[string]interface{}{"ok": true, "componentsReady": componentsReady(),
		"note": "Imported and checksum-verified. BentoPDF can run locally offline now."})
}
