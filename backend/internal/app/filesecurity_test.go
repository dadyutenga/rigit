package app

import "testing"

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

func TestSafeServeType(t *testing.T) {
	mime, inline := safeServeType("text/html", true)
	if mime != "application/octet-stream" || inline {
		t.Fatalf("html should download, got %s inline=%v", mime, inline)
	}
	mime, inline = safeServeType("image/png", true)
	if mime != "image/png" || !inline {
		t.Fatalf("png preview should stay inline, got %s inline=%v", mime, inline)
	}
}
