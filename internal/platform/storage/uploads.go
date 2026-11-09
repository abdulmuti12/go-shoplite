package storage

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type Files struct{ Dir string }

const maxUpload int64 = 75 * 1024 * 1024

func (f Files) Store(header *multipart.FileHeader, table, field string) (string, error) {
	if header.Size > maxUpload {
		return "", errors.New("file too large")
	}
	file, e := header.Open()
	if e != nil {
		return "", e
	}
	defer file.Close()
	buff := make([]byte, 512)
	n, e := file.Read(buff)
	if e != nil && e != io.EOF {
		return "", e
	}
	mime := http.DetectContentType(buff[:n])
	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp", "image/gif": "gif"}
	if (table == "catalogs" || table == "press_releases") && mime == "application/pdf" && ext == ".pdf" {
		allowed["application/pdf"] = "pdf"
	}
	validExt := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true, ".pdf": true}
	suffix, ok := allowed[mime]
	if !ok || !validExt[ext] {
		return "", errors.New("invalid upload MIME type or extension")
	}
	bytes := make([]byte, 16)
	if _, e = rand.Read(bytes); e != nil {
		return "", e
	}
	folder := table
	switch table {
	case "product":
		folder = "product"
	case "brands":
		folder = "brand"
	case "category":
		folder = "category"
	}
	targetFolder := filepath.Join(f.Dir, folder)
	if e = os.MkdirAll(targetFolder, 0750); e != nil {
		return "", e
	}
	filename := hex.EncodeToString(bytes) + "." + suffix
	path := filepath.Join(targetFolder, filename)
	out, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0640)
	if e != nil {
		return "", e
	}
	defer out.Close()
	if _, e = out.Write(buff[:n]); e != nil {
		_ = os.Remove(path)
		return "", e
	}
	if _, e = io.Copy(out, io.LimitReader(file, maxUpload)); e != nil {
		_ = os.Remove(path)
		return "", e
	}
	return folder + "/" + filename, nil
}
