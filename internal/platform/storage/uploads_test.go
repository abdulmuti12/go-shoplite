package storage

import (
	"bytes"
	"mime/multipart"
	"net/textproto"
	"os"
	"path/filepath"
	"testing"
)

func TestRejectExecutable(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	writer := multipart.NewWriter(&b)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", `form-data; name="image1"; filename="evil.php"`)
	header.Set("Content-Type", "application/octet-stream")
	part, e := writer.CreatePart(header)
	if e != nil {
		t.Fatal(e)
	}
	_, _ = part.Write([]byte("<?php echo 1;"))
	_ = writer.Close()
	reader := multipart.NewReader(&b, writer.Boundary())
	form, e := reader.ReadForm(1 << 20)
	if e != nil {
		t.Fatal(e)
	}
	defer form.RemoveAll()
	if _, e = (Files{Dir: dir}).Store(form.File["image1"][0], "product", "image1"); e == nil {
		t.Fatal("executable upload accepted")
	}
	if _, e = os.Stat(filepath.Join(dir, "product")); e == nil {
		t.Fatal("unexpected file creation")
	}
}
