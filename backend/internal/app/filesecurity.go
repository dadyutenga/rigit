package app

import (
	"bytes"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	maxUploadBytes    = 100 << 20
	multipartOverhead = 1 << 20
	maxRequestBytes   = maxUploadBytes + multipartOverhead
	defaultQuotaBytes = 5 << 30
	eicarSignature    = `X5O!P%@AP[4\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*`
)

var blockedExt = map[string]struct{}{
	"exe": {}, "bat": {}, "cmd": {}, "com": {}, "msi": {}, "scr": {}, "dll": {}, "so": {}, "sh": {},
	"html": {}, "htm": {}, "xhtml": {}, "svg": {}, "js": {}, "mjs": {}, "php": {}, "asp": {}, "aspx": {},
	"jsp": {}, "cgi": {}, "ps1": {}, "vbs": {}, "wsf": {}, "jar": {}, "apk": {}, "iso": {},
}

var extensionMIME = map[string]string{
	"png":  "image/png",
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"gif":  "image/gif",
	"webp": "image/webp",
	"pdf":  "application/pdf",
	"zip":  "application/zip",
	"gz":   "application/gzip",
	"mp4":  "video/mp4",
	"webm": "video/webm",
	"weba": "audio/webm",
	"mp3":  "audio/mpeg",
	"wav":  "audio/wav",
	"ogg":  "audio/ogg",
	"m4a":  "audio/mp4",
}

type fileScanner struct {
	clamdAddr string
	enabled   bool
}

func newFileScanner(clamdAddr string, enabled bool) *fileScanner {
	return &fileScanner{clamdAddr: strings.TrimSpace(clamdAddr), enabled: enabled}
}

func sanitizeFilename(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = filepath.Base(name)
	if decoded, err := url.PathUnescape(name); err == nil {
		name = filepath.Base(strings.ReplaceAll(decoded, "\\", "/"))
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case r < 32 || r == 127:
			continue
		case strings.ContainsRune(`<>:"|?*`, r):
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	name = strings.TrimSpace(b.String())
	name = strings.Trim(name, ".")
	if name == "" || name == "." || name == ".." {
		return "file"
	}
	if utf8.RuneCountInString(name) > 180 {
		runes := []rune(name)
		name = string(runes[:180])
	}
	return name
}

func detectMIME(data []byte) string {
	switch {
	case len(data) == 0:
		return "application/octet-stream"
	case bytes.HasPrefix(data, []byte("%PDF")):
		return "application/pdf"
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case bytes.HasPrefix(data, []byte("\xff\xd8\xff")):
		return "image/jpeg"
	case bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a")):
		return "image/gif"
	case len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return "image/webp"
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		return "application/zip"
	case bytes.HasPrefix(data, []byte("\x1f\x8b")):
		return "application/gzip"
	}
	detected := http.DetectContentType(data)
	if strings.HasPrefix(detected, "text/plain") && looksLikeHTML(data) {
		return "text/html; charset=utf-8"
	}
	return detected
}

func isSafeBinaryMIME(mime string) bool {
	switch mime {
	case "image/png", "image/jpeg", "image/gif", "image/webp",
		"application/pdf", "application/zip", "application/gzip",
		"video/mp4", "video/webm", "audio/mpeg", "audio/wav", "audio/ogg",
		"audio/webm", "audio/mp4":
		return true
	default:
		return false
	}
}

func looksLikeHTML(data []byte) bool {
	sample := textSample(data, 4096)
	return strings.HasPrefix(sample, "<!doctype html") || strings.HasPrefix(sample, "<html") || strings.Contains(sample, "<script")
}

func looksLikeSVG(data []byte) bool {
	return strings.Contains(textSample(data, 2048), "<svg")
}

func textSample(data []byte, limit int) string {
	if len(data) > limit {
		data = data[:limit]
	}
	return strings.ToLower(strings.TrimSpace(string(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))))
}

func isExecutable(data []byte) bool {
	return bytes.HasPrefix(data, []byte("MZ")) ||
		bytes.HasPrefix(data, []byte("\x7fELF")) ||
		bytes.HasPrefix(data, []byte("\xfe\xed\xfa\xce")) ||
		bytes.HasPrefix(data, []byte("\xfe\xed\xfa\xcf")) ||
		bytes.HasPrefix(data, []byte("\xce\xfa\xed\xfe")) ||
		bytes.HasPrefix(data, []byte("\xcf\xfa\xed\xfe"))
}

// mimeForContainer decides audio vs video from magic bytes and the extension.
// The browser Content-Type is ignored.
func mimeForContainer(ext string, data []byte) (string, bool) {
	switch {
	case bytes.HasPrefix(data, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		switch ext {
		case "weba":
			return "audio/webm", true
		case "webm":
			return "video/webm", true
		}
	case bytes.HasPrefix(data, []byte("OggS")):
		if ext == "ogg" {
			return "audio/ogg", true
		}
	case len(data) >= 8 && bytes.Equal(data[4:8], []byte("ftyp")):
		switch ext {
		case "m4a":
			return "audio/mp4", true
		case "mp4":
			return "video/mp4", true
		}
	}
	return "", false
}

func stripMIMEParams(mime string) string {
	mime = strings.TrimSpace(strings.Split(mime, ";")[0])
	return strings.ToLower(strings.TrimSpace(mime))
}

func inspectUpload(filename string, data []byte) (string, string, error) {
	name := sanitizeFilename(filename)
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if _, blocked := blockedExt[ext]; blocked {
		return "", "", fmt.Errorf("%s files are not allowed", ext)
	}
	if int64(len(data)) > maxUploadBytes {
		return "", "", fmt.Errorf("file is larger than the 100 MiB limit")
	}
	if bytes.Contains(data, []byte(eicarSignature)) {
		return "", "", fmt.Errorf("file failed malware scanning")
	}
	if isExecutable(data) {
		return "", "", fmt.Errorf("executable files are not allowed")
	}
	mime := detectMIME(data)
	if media, ok := mimeForContainer(ext, data); ok {
		mime = media
	}
	mime = stripMIMEParams(mime)
	if mime == "" {
		mime = "application/octet-stream"
	}
	if !isSafeBinaryMIME(mime) && (strings.HasPrefix(mime, "text/html") || looksLikeHTML(data) || looksLikeSVG(data) || strings.Contains(mime, "javascript")) {
		return "", "", fmt.Errorf("scriptable files are not allowed")
	}
	if expected, ok := extensionMIME[ext]; ok && mime != expected && !(ext == "jpg" && mime == "image/jpeg") {
		return "", "", fmt.Errorf("file content does not match the .%s extension", ext)
	}
	return name, mime, nil
}

func safeServeType(mime string, inline bool) (string, bool) {
	mime = stripMIMEParams(mime)
	switch mime {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "application/pdf",
		"video/mp4", "video/webm", "audio/mpeg", "audio/wav", "audio/ogg", "audio/webm", "audio/mp4", "text/plain":
		return mime, inline
	default:
		return "application/octet-stream", false
	}
}

// sniffUnsafe reports content that must never be served inline, even when the
// stored type is on the safe list. Known container sniffs such as video/webm
// for an EBML header, or application/ogg for an Ogg page, are not unsafe:
// they must not replace a stored audio type.
func sniffUnsafe(data []byte) bool {
	if isExecutable(data) {
		return true
	}
	sniffed := stripMIMEParams(detectMIME(data))
	switch {
	case strings.HasPrefix(sniffed, "text/html"),
		sniffed == "application/xhtml+xml",
		sniffed == "image/svg+xml",
		strings.Contains(sniffed, "javascript"),
		sniffed == "application/x-msdownload",
		sniffed == "application/x-msdos-program",
		sniffed == "application/x-executable",
		sniffed == "application/x-dosexec",
		sniffed == "application/x-elf",
		sniffed == "application/x-sharedlib",
		sniffed == "application/x-mach-binary":
		return true
	}
	if strings.HasPrefix(sniffed, "text/") || strings.Contains(sniffed, "xml") {
		if looksLikeHTML(data) || looksLikeSVG(data) {
			return true
		}
	}
	return false
}

// chooseServeMIME serves the stored type when it is safe to inline.
// The byte sniff only blocks executables, HTML, and other active content.
// An EBML header sniffed as video/webm does not reclassify stored audio/webm.
func chooseServeMIME(storedMIME string, header []byte, inline, thumb bool) (string, bool) {
	if sniffUnsafe(header) {
		return "application/octet-stream", false
	}
	if thumb {
		return "image/jpeg", inline
	}
	return safeServeType(storedMIME, inline)
}

func contentDisposition(inline bool, name string) string {
	disposition := "attachment"
	if inline {
		disposition = "inline"
	}
	ascii := strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII || r < 32 || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, name)
	if ascii == "" {
		ascii = "file"
	}
	return fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, disposition, ascii, url.PathEscape(name))
}

func (s *fileScanner) scan(data []byte) error {
	if s == nil || !s.enabled {
		return nil
	}
	if s.clamdAddr == "" {
		return fmt.Errorf("malware scanner is unavailable")
	}
	conn, err := net.DialTimeout("tcp", s.clamdAddr, 3*time.Second)
	if err != nil {
		return fmt.Errorf("malware scanner is unavailable")
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	if _, err := conn.Write([]byte("zINSTREAM\x00")); err != nil {
		return fmt.Errorf("malware scanner is unavailable")
	}
	for offset := 0; offset < len(data); {
		end := offset + 8192
		if end > len(data) {
			end = len(data)
		}
		chunk := data[offset:end]
		header := []byte{byte(len(chunk) >> 24), byte(len(chunk) >> 16), byte(len(chunk) >> 8), byte(len(chunk))}
		if _, err := conn.Write(header); err != nil {
			return fmt.Errorf("malware scanner is unavailable")
		}
		if _, err := conn.Write(chunk); err != nil {
			return fmt.Errorf("malware scanner is unavailable")
		}
		offset = end
	}
	if _, err := conn.Write([]byte{0, 0, 0, 0}); err != nil {
		return fmt.Errorf("malware scanner is unavailable")
	}
	buf := make([]byte, 256)
	n, err := conn.Read(buf)
	if err != nil && n == 0 {
		return fmt.Errorf("malware scanner is unavailable")
	}
	reply := strings.ToLower(string(buf[:n]))
	if strings.Contains(reply, "found") {
		return fmt.Errorf("file failed malware scanning")
	}
	if !strings.Contains(reply, "ok") {
		return fmt.Errorf("malware scanner is unavailable")
	}
	return nil
}
