package installer

// Descargas y archivos comprimidos, con la biblioteca estándar: sin curl, tar ni unzip del sistema.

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

// Comillas simples de PowerShell: una ruta con apóstrofo (usuario O'Brien) no corta el comando.
func psQuote(text string) string { return "'" + strings.ReplaceAll(text, "'", "''") + "'" }

var httpClient = &http.Client{Timeout: commandTimeout}

// localPath es el archivo de una URL `file://` (un release copiado a una carpeta: sin red), o "" si no lo es.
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

// fetchTo baja una URL a un archivo. Respeta HTTPS_PROXY y NO_PROXY.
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

// Baja un archivo. Si falla (proxy del sistema que este proceso no ve), prueba curl, wget y PowerShell:
// alcanza con que uno exista.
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

// Extrae un archivo de un .tar.gz por su nombre, esté en la carpeta que esté. nil si no está.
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

// Descomprime un .zip en destDir. Una entrada que apunta fuera de la carpeta (`../`) o un enlace no se extraen.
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

// checksumOf es el SHA-256 publicado de un archivo en una lista `sha256sum` (`<hash>  <nombre>` o `<hash> *<nombre>`).
func checksumOf(sums, name string) string {
	for _, line := range splitLines(sums) {
		fields := strings.Fields(line)
		if len(fields) == 2 && (fields[1] == name || fields[1] == "*"+name) {
			return fields[0]
		}
	}
	return ""
}

// checksumMatches dice si el archivo tiene el SHA-256 que publica la lista de sumsPath.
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
