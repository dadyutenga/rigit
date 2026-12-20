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
