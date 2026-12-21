package app

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestSanitizeFilename(t *testing.T) {
	got := sanitizeFilename(`../../etc/passwd`)
	if got != "passwd" {
		t.Fatalf("got %q", got)
	}
	got = sanitizeFilename(`report %22q%22.txt`)
	if got != "report _q_.txt" {
		t.Fatalf("got %q", got)
	}
	got = sanitizeFilename("файл-测试-📝.txt")
	if got != "файл-测试-📝.txt" {
		t.Fatalf("got %q", got)
	}
}

func TestInspectUploadRejectsSpoofAndMalware(t *testing.T) {
	if _, _, err := inspectUpload("invoice.png", []byte("<html><script>alert(1)</script></html>")); err == nil {
		t.Fatal("expected spoofed png to be rejected")
	}
	if _, _, err := inspectUpload("notes.pdf", []byte("this is not a pdf")); err == nil {
		t.Fatal("expected fake pdf to be rejected")
	}
	eicar := []byte(`X5O!P%@AP[4\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*`)
	if _, _, err := inspectUpload("eicar.txt", eicar); err == nil {
		t.Fatal("expected eicar to be rejected")
	}
	if _, _, err := inspectUpload("page.html", []byte("<html></html>")); err == nil {
		t.Fatal("expected html to be rejected")
	}
	name, mime, err := inspectUpload("empty.txt", nil)
	if err != nil {
		t.Fatal(err)
	}
	if name != "empty.txt" || mime != "application/octet-stream" {
		t.Fatalf("got %s %s", name, mime)
	}
}

func TestInspectUploadAllowsPNGWithScriptLikeBytes(t *testing.T) {
	png := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
		0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41,
		0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
		0x00, 0x00, 0x03, 0x00, 0x01, 0x18, 0xdd, 0x8d,
		0xb0, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
		0x44, 0xae, 0x42, 0x60, 0x82,
	}
	png = append(png, []byte("<script>alert(1)</script><svg></svg>")...)
	name, mime, err := inspectUpload("photo.png", png)
	if err != nil {
		t.Fatal(err)
	}
	if name != "photo.png" || mime != "image/png" {
		t.Fatalf("got %s %s", name, mime)
	}
}

func TestChooseServeMIMEKeepsStoredAudio(t *testing.T) {
	ebml := []byte{0x1A, 0x45, 0xDF, 0xA3, 0x01, 0x00, 0x00, 0x00}
	if got := detectMIME(ebml); got != "video/webm" {
		t.Fatalf("EBML sniff got %s", got)
	}
	mime, inline := chooseServeMIME("audio/webm", ebml, true, false)
	if mime != "audio/webm" || !inline {
		t.Fatalf("stored audio/webm got %s inline=%v", mime, inline)
	}
	mime, inline = chooseServeMIME("video/webm", ebml, true, false)
	if mime != "video/webm" || !inline {
		t.Fatalf("stored video/webm got %s inline=%v", mime, inline)
	}
	mime, inline = chooseServeMIME("audio/webm", ebml, false, false)
	if mime != "audio/webm" || inline {
		t.Fatalf("download should keep audio/webm attachment, got %s inline=%v", mime, inline)
	}

	ogg := append([]byte("OggS"), make([]byte, 16)...)
	if got := detectMIME(ogg); got != "application/ogg" {
		t.Fatalf("Ogg sniff got %s", got)
	}
	mime, inline = chooseServeMIME("audio/ogg", ogg, true, false)
	if mime != "audio/ogg" || !inline {
		t.Fatalf("stored audio/ogg got %s inline=%v", mime, inline)
	}

	m4a := make([]byte, 16)
	copy(m4a[4:8], []byte("ftyp"))
	mime, inline = chooseServeMIME("audio/mp4", m4a, true, false)
	if mime != "audio/mp4" || !inline {
		t.Fatalf("stored audio/mp4 got %s inline=%v", mime, inline)
	}
	mime, inline = chooseServeMIME("audio/mpeg", []byte("ID3"), true, false)
	if mime != "audio/mpeg" || !inline {
		t.Fatalf("stored audio/mpeg got %s inline=%v", mime, inline)
	}
	wav := make([]byte, 12)
	copy(wav[0:4], []byte("RIFF"))
	copy(wav[8:12], []byte("WAVE"))
	mime, inline = chooseServeMIME("audio/wav", wav, true, false)
	if mime != "audio/wav" || !inline {
		t.Fatalf("stored audio/wav got %s inline=%v", mime, inline)
	}

	html := []byte("<html><script>alert(1)</script></html>")
	mime, inline = chooseServeMIME("audio/webm", html, true, false)
	if mime != "application/octet-stream" || inline {
		t.Fatalf("html disguised as audio got %s inline=%v", mime, inline)
	}
	mime, inline = chooseServeMIME("image/png", html, true, false)
	if mime != "application/octet-stream" || inline {
		t.Fatalf("html disguised as png got %s inline=%v", mime, inline)
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)
	mime, inline = chooseServeMIME("text/plain", svg, true, false)
	if mime != "application/octet-stream" || inline {
		t.Fatalf("svg got %s inline=%v", mime, inline)
	}
	mime, inline = chooseServeMIME("audio/mpeg", []byte("MZ\x90\x00"), true, false)
	if mime != "application/octet-stream" || inline {
		t.Fatalf("executable got %s inline=%v", mime, inline)
	}
	mime, inline = chooseServeMIME("image/png", []byte("\x7fELF"), true, false)
	if mime != "application/octet-stream" || inline {
		t.Fatalf("elf got %s inline=%v", mime, inline)
	}

	png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	mime, inline = chooseServeMIME("image/png", png, true, false)
	if mime != "image/png" || !inline {
		t.Fatalf("png got %s inline=%v", mime, inline)
	}
	mime, inline = chooseServeMIME("image/png", png, true, true)
	if mime != "image/jpeg" || !inline {
		t.Fatalf("thumb got %s inline=%v", mime, inline)
	}
	mime, inline = chooseServeMIME("image/png", html, true, true)
	if mime != "application/octet-stream" || inline {
		t.Fatalf("unsafe thumb got %s inline=%v", mime, inline)
	}
}

func TestSafeServeType(t *testing.T) {
	mime, inline := safeServeType("text/html", true)
	if mime != "application/octet-stream" || inline {
		t.Fatalf("html should download, got %s inline=%v", mime, inline)
	}
	mime, inline = safeServeType("image/png", true)
	if mime != "image/png" || !inline {
		t.Fatalf("png preview should stay inline, got %s inline=%v", mime, inline)
	}
	mime, inline = safeServeType("audio/webm", true)
	if mime != "audio/webm" || !inline {
		t.Fatalf("audio/webm should stay inline, got %s inline=%v", mime, inline)
	}
	mime, inline = safeServeType("audio/mp4", true)
	if mime != "audio/mp4" || !inline {
		t.Fatalf("audio/mp4 should stay inline, got %s inline=%v", mime, inline)
	}
}

func TestVoiceContainerMIMEAndKind(t *testing.T) {
	ebml := []byte{0x1A, 0x45, 0xDF, 0xA3, 0x01, 0x00, 0x00, 0x00}
	name, mime, err := inspectUpload("clip.weba", ebml)
	if err != nil {
		t.Fatal(err)
	}
	if name != "clip.weba" || mime != "audio/webm" || fileKind(uploadExt(name), mime) != "audio" {
		t.Fatalf("weba got %s %s kind %s", name, mime, fileKind(uploadExt(name), mime))
	}

	name, mime, err = inspectUpload("clip.webm", ebml)
	if err != nil {
		t.Fatal(err)
	}
	if mime != "video/webm" || fileKind(uploadExt(name), mime) != "video" {
		t.Fatalf("webm got %s kind %s", mime, fileKind(uploadExt(name), mime))
	}

	ogg := append([]byte("OggS"), make([]byte, 16)...)
	name, mime, err = inspectUpload("clip.ogg", ogg)
	if err != nil {
		t.Fatal(err)
	}
	if mime != "audio/ogg" || fileKind(uploadExt(name), mime) != "audio" {
		t.Fatalf("ogg got %s kind %s", mime, fileKind(uploadExt(name), mime))
	}

	m4a := make([]byte, 16)
	copy(m4a[4:8], []byte("ftyp"))
	copy(m4a[8:12], []byte("M4A "))
	name, mime, err = inspectUpload("clip.m4a", m4a)
	if err != nil {
		t.Fatal(err)
	}
	if mime != "audio/mp4" || fileKind(uploadExt(name), mime) != "audio" {
		t.Fatalf("m4a got %s kind %s", mime, fileKind(uploadExt(name), mime))
	}

	mp4 := make([]byte, 16)
	copy(mp4[4:8], []byte("ftyp"))
	copy(mp4[8:12], []byte("isom"))
	name, mime, err = inspectUpload("clip.mp4", mp4)
	if err != nil {
		t.Fatal(err)
	}
	if mime != "video/mp4" || fileKind(uploadExt(name), mime) != "video" {
		t.Fatalf("mp4 got %s kind %s", mime, fileKind(uploadExt(name), mime))
	}

	if fileKind("webm", "audio/webm") != "audio" || fileKind("mp4", "audio/mp4") != "audio" {
		t.Fatal("stored audio mime must win over webm and mp4 extensions")
	}

	if _, _, err := inspectUpload("page.weba", []byte("<html><script>alert(1)</script></html>")); err == nil {
		t.Fatal("expected html renamed to .weba to be rejected")
	}
}

func TestInspectUploadStripsMIMEParameters(t *testing.T) {
	_, mime, err := inspectUpload("note.txt", []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if mime != "text/plain" || strings.Contains(mime, ";") {
		t.Fatalf("got %s", mime)
	}
}

func TestClampDurationSeconds(t *testing.T) {
	if got := clampDurationSeconds(0); got != 1 {
		t.Fatalf("0 => %d", got)
	}
	if got := clampDurationSeconds(5000); got != 900 {
		t.Fatalf("5000 => %d", got)
	}
}

func TestVoiceNoteTitle(t *testing.T) {
	now := time.Date(2026, time.December, 22, 0, 17, 0, 0, time.UTC)
	if got := voiceNoteTitle(now); got != "Voice note · 22 Dec 00:17" {
		t.Fatalf("got %q", got)
	}
	if got := voiceNoteTitleFrom("   ", now); got != "Voice note · 22 Dec 00:17" {
		t.Fatalf("blank title got %q", got)
	}
	capped := voiceNoteTitleFrom(strings.Repeat("a", 300), now)
	if utf8.RuneCountInString(capped) != 250 {
		t.Fatalf("capped len %d", utf8.RuneCountInString(capped))
	}
}

func uploadExt(name string) string {
	return strings.ToLower(strings.TrimPrefix(name[strings.LastIndex(name, "."):], "."))
}
