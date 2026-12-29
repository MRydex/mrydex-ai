package installer

// Downloads and compressed files, with the standard library: no curl, tar or unzip from the system.

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

// PowerShell single quotes: a path with an apostrophe (user O'Brien) does not break the command.
func psQuote(text string) string { return "'" + strings.ReplaceAll(text, "'", "''") + "'" }

var httpClient = &http.Client{Timeout: commandTimeout}

// localPath is the file of a `file://` URL (a release copied to a folder: no network), or "" if it is not one.
func localPath(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme != "file" {
		return ""
	}
	local := parsed.Path
	if runtime.GOOS == "windows" {
		// file:///C:/carpeta
		local = strings.TrimPrefix(local, "/")
	}
	return filepath.FromSlash(local)
}

// fetchTo downloads a URL to a file. It honors HTTPS_PROXY and NO_PROXY.
func fetchTo(url, outFile string) error {
	if local := localPath(url); local != "" {
		content, err := os.ReadFile(local)
		if err != nil {
			return err
		}
		return os.WriteFile(outFile, content, 0o644)
	}
	response, err := httpClient.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errors.New(response.Status)
	}
	file, err := os.Create(outFile)
	if err != nil {
		return err
	}
	if _, err := io.Copy(file, response.Body); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// Downloads a file. If it fails (system proxy this process does not see), tries curl, wget and PowerShell:
// one existing is enough.
func download(url, outFile string) bool {
	if fetchTo(url, outFile) == nil {
		return true
	}
	if localPath(url) != "" {
		return false
	}
	return runCommand("curl", "-LsSf", url, "-o", outFile).ok ||
		runCommand("wget", "-q", "-O", outFile, url).ok ||
		runCommand("powershell", "-NoProfile", "-Command", "Invoke-WebRequest -UseBasicParsing -Uri "+psQuote(url)+" -OutFile "+psQuote(outFile)).ok
}

// Extracts a file from a .tar.gz by its name, wherever it is in the folder. nil if it is not there.
func extractFromTarGz(archivePath, fileName string) []byte {
	file, err := os.Open(archivePath)
	if err != nil {
		return nil
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		return nil
	}
	reader := tar.NewReader(unzipped)
	for {
		header, err := reader.Next()
		if err != nil {
			return nil
		}
		if header.Typeflag == tar.TypeReg && path.Base(header.Name) == fileName {
			content, err := io.ReadAll(reader)
			if err != nil {
				return nil
			}
			return content
		}
	}
}

// Unzips a .zip into destDir. An entry that points outside the folder (`../`) or a link is not extracted.
func extractZip(archivePath, destDir string) bool {
	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return false
	}
	defer reader.Close()
	for _, entry := range reader.File {
		if !filepath.IsLocal(filepath.FromSlash(entry.Name)) || entry.Mode()&os.ModeSymlink != 0 {
			continue
		}
		target := filepath.Join(destDir, filepath.FromSlash(entry.Name))
		if entry.FileInfo().IsDir() {
			if os.MkdirAll(target, 0o755) != nil {
				return false
			}
			continue
		}
		if os.MkdirAll(filepath.Dir(target), 0o755) != nil || extractZipEntry(entry, target) != nil {
			return false
		}
	}
	return true
}

func extractZipEntry(entry *zip.File, target string) error {
	source, err := entry.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(file, source); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// checksumOf is the published SHA-256 of a file in a `sha256sum` list (`<hash>  <name>` or `<hash> *<name>`).
func checksumOf(sums, name string) string {
	for _, line := range splitLines(sums) {
		fields := strings.Fields(line)
		if len(fields) == 2 && (fields[1] == name || fields[1] == "*"+name) {
			return fields[0]
		}
	}
	return ""
}

// checksumMatches says whether the file has the SHA-256 that the sumsPath list publishes.
func checksumMatches(name, archivePath, sumsPath string) bool {
	sums, err := os.ReadFile(sumsPath)
	if err != nil {
		return false
	}
	content, err := os.ReadFile(archivePath)
	if err != nil {
		return false
	}
	expected := checksumOf(string(sums), name)
	return expected != "" && hashOf(content) == expected
}
