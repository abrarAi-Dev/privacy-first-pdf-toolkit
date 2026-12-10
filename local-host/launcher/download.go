package main

// Slim installer first-run download.
// Original project: BentoPDF by Alam, https://github.com/alam00000/bentopdf
// License: AGPL-3.0. Components are downloaded only after the person allows
// local hosting, verified by SHA-256, and stored in local app data.

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type component struct {
	Name string
	URL  string
	SHA  string
	Size int64
	Kind string // zip, tgz, file
	Dest string // relative to staging dist; empty means dist root
	Only string // optional single file inside a tgz, relative to package/
}

var components = []component{
	{"BentoPDF dist 2.8.12", "https://github.com/alam00000/bentopdf/releases/download/v2.8.12/dist-2.8.12.zip", "70e72fe14f4e49cebc439bbc57a2769ce2a5f589760f8bd1c199a02f22fc3598", 143511650, "zip", "", ""},
	{"PyMuPDF WASM 0.11.16", "https://registry.npmjs.org/@bentopdf/pymupdf-wasm/-/pymupdf-wasm-0.11.16.tgz", "cd093f8824761031cae51a5f4f7b47e34030e7a000e09030b7871a11a52e73a0", 40422880, "tgz", "wasm/pymupdf", ""},
	{"Ghostscript WASM 0.1.1", "https://registry.npmjs.org/@bentopdf/gs-wasm/-/gs-wasm-0.1.1.tgz", "b6f60fa98798d422f9eee421134c158bb8840fb705b6f3e1a29bf1f9dcd983f3", 11108131, "tgz", "wasm/gs", ""},
	{"CoherentPDF 2.5.5", "https://registry.npmjs.org/coherentpdf/-/coherentpdf-2.5.5.tgz", "5ab11947165b4e19111931f30593528f73253c09732f5f3deb4608fd524574de", 4385871, "tgz", "wasm/cpdf", ""},
	{"Tesseract worker 7.0.0", "https://registry.npmjs.org/tesseract.js/-/tesseract.js-7.0.0.tgz", "9a93bf51c3387f945d10a24bf8b3a4bf2e45c7c7161b8242aafbaf9d3c4b606a", 616435, "tgz", "wasm/ocr", "dist/worker.min.js"},
	{"Tesseract core 7.0.0", "https://registry.npmjs.org/tesseract.js-core/-/tesseract.js-core-7.0.0.tgz", "ba584355515eaff877552022853c0e71f2cb70466e759d1d6940484929718ee0", 16935308, "tgz", "wasm/ocr/core", ""},
	{"English OCR data", "https://cdn.jsdelivr.net/npm/@tesseract.js-data/eng/4.0.0_best_int/eng.traineddata.gz", "45b4cb346724ac1774f1c36f42f182b887bcdb28ebe63e6fff90ac41f3fcff91", 2952873, "file", "wasm/ocr/lang-data/eng.traineddata.gz", ""},
}

type downloadState struct {
	State     string `json:"state"` // idle, downloading, ready, error
	Message   string `json:"message"`
	BytesDone int64  `json:"bytesDone"`
	BytesAll  int64  `json:"bytesTotal"`
	Error     string `json:"error,omitempty"`
}

var dlMu sync.Mutex
var installMu sync.Mutex // one install (download or import) at a time
var dl = downloadState{State: "idle", Message: "Components not downloaded yet."}

func downloadSnapshot() downloadState {
	dlMu.Lock()
	defer dlMu.Unlock()
	if componentsReady() && dl.State != "downloading" {
		return downloadState{State: "ready", Message: "Downloaded components are ready. BentoPDF can run locally offline.", BytesDone: dl.BytesAll, BytesAll: dl.BytesAll}
	}
	return dl
}

func setDownload(s downloadState) {
	dlMu.Lock()
	dl = s
	dlMu.Unlock()
}

func downloadedDistDir() string { return filepath.Join(dataDir, "dist") }

func componentsReady() bool {
	checks := []string{
		"index.html",
		filepath.Join("wasm", "pymupdf", "package.json"),
		filepath.Join("wasm", "gs", "package.json"),
		filepath.Join("wasm", "cpdf", "package.json"),
		filepath.Join("wasm", "ocr", "worker.min.js"),
		filepath.Join("wasm", "ocr", "core", "package.json"),
		filepath.Join("wasm", "ocr", "lang-data", "eng.traineddata.gz"),
	}
	for _, c := range checks {
		if _, err := os.Stat(filepath.Join(distDir, c)); err != nil {
			return false
		}
	}
	return true
}

func startDownload() {
	dlMu.Lock()
	if dl.State == "downloading" {
		dlMu.Unlock()
		return
	}
	var total int64
	for _, c := range components {
		total += c.Size
	}
	dl = downloadState{State: "downloading", Message: "Downloading BentoPDF components for offline local use...", BytesAll: total}
	dlMu.Unlock()
	go func() {
		if err := downloadComponents(total); err != nil {
			setDownload(downloadState{State: "error", Message: "Download did not finish. Check your internet connection, then press Retry download in Settings. BentoPDF is not offline-ready yet.", BytesAll: total, Error: err.Error()})
			return
		}
		setDownload(downloadState{State: "ready", Message: "Download complete. BentoPDF can now run locally offline.", BytesDone: total, BytesAll: total})
	}()
}

func downloadComponents(total int64) error {
	downloadDir := filepath.Join(dataDir, "downloads")
	staging := filepath.Join(dataDir, "dist-staging")
	_ = os.RemoveAll(staging)
	if err := os.MkdirAll(downloadDir, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(staging, 0755); err != nil {
		return err
	}
	var done int64
	client := &http.Client{Timeout: 30 * time.Minute}
	paths := make([]string, len(components))
	for i, c := range components {
		setDownload(downloadState{State: "downloading", Message: "Downloading " + c.Name + "...", BytesDone: done, BytesAll: total})
		path := filepath.Join(downloadDir, filepath.Base(c.URL))
		if err := fetchVerified(client, c, path); err != nil {
			return fmt.Errorf("%s: %w", c.Name, err)
		}
		paths[i] = path
		done += c.Size
	}
	return installAll(paths, staging)
}

// installAll installs verified component files (same order as components)
// into staging, checks the result, then swaps it in as the live dist.
func installAll(paths []string, staging string) error {
	installMu.Lock()
	defer installMu.Unlock()
	for i, c := range components {
		if err := installComponent(c, paths[i], staging); err != nil {
			return fmt.Errorf("%s: %w", c.Name, err)
		}
	}
	// Verify the staged tree before replacing the live dist folder.
	oldDist := distDir
	distDir = staging
	ready := componentsReady()
	distDir = oldDist
	if !ready {
		return fmt.Errorf("downloaded files did not pass the ready check")
	}
	target := downloadedDistDir()
	backup := filepath.Join(dataDir, "dist-previous")
	_ = os.RemoveAll(backup)
	if _, err := os.Stat(target); err == nil {
		_ = os.Rename(target, backup)
	}
	if err := os.Rename(staging, target); err != nil {
		_ = os.Rename(backup, target)
		return err
	}
	_ = os.RemoveAll(backup)
	distDir = target
	return nil
}

func fetchVerified(client *http.Client, c component, path string) error {
	if data, err := os.ReadFile(path); err == nil {
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) == c.SHA {
			return nil
		}
	}
	req, err := http.NewRequest(http.MethodGet, c.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "bentopdf-local-host-slim")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with HTTP %d", res.StatusCode)
	}
	tmp := path + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(out, hash), res.Body)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if got := hex.EncodeToString(hash.Sum(nil)); got != c.SHA {
		_ = os.Remove(tmp)
		return fmt.Errorf("checksum mismatch")
	}
	return os.Rename(tmp, path)
}

func safeJoin(base, name string) (string, error) {
	target := filepath.Join(base, filepath.FromSlash(name))
	if target != base && !strings.HasPrefix(target, base+string(os.PathSeparator)) {
		return "", fmt.Errorf("unsafe path %q", name)
	}
	return target, nil
}

func writeFile(target string, r io.Reader, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, r)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func installComponent(c component, path, staging string) error {
	switch c.Kind {
	case "file":
		target, err := safeJoin(staging, c.Dest)
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		return writeFile(target, in, 0644)
	case "zip":
		reader, err := zip.OpenReader(path)
		if err != nil {
			return err
		}
		defer reader.Close()
		for _, f := range reader.File {
			target, err := safeJoin(staging, f.Name)
			if err != nil {
				return err
			}
			if f.FileInfo().IsDir() {
				if err := os.MkdirAll(target, 0755); err != nil {
					return err
				}
				continue
			}
			rc, err := f.Open()
			if err != nil {
				return err
			}
			err = writeFile(target, rc, 0644)
			_ = rc.Close()
			if err != nil {
				return err
			}
		}
		return nil
	case "tgz":
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		gz, err := gzip.NewReader(in)
		if err != nil {
			return err
		}
		defer gz.Close()
		destBase, err := safeJoin(staging, c.Dest)
		if err != nil {
			return err
		}
		tr := tar.NewReader(gz)
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return err
			}
			name := strings.TrimPrefix(hdr.Name, "package/")
			if name == hdr.Name || name == "" {
				continue
			}
			if c.Only != "" && name != c.Only {
				continue
			}
			outName := name
			if c.Only != "" {
				outName = filepath.Base(name)
			}
			target, err := safeJoin(destBase, outName)
			if err != nil {
				return err
			}
			if hdr.Typeflag == tar.TypeDir {
				if err := os.MkdirAll(target, 0755); err != nil {
					return err
				}
				continue
			}
			if hdr.Typeflag != tar.TypeReg {
				continue // skip links and special files
			}
			if err := writeFile(target, tr, 0644); err != nil {
				return err
			}
		}
	}
	return fmt.Errorf("unknown component kind %q", c.Kind)
}
