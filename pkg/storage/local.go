package storage

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"math/rand"
)

func SaveFile(file *multipart.FileHeader, uploadDir string) (string, error) {
	// Buat folder kalau belum ada
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		return "", err
	}

	// Validasi content type dari 512 byte pertama
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	buf := make([]byte, 512)
	n, err := src.Read(buf)
	if err != nil && err != io.EOF {
		return "", err
	}
	contentType := http.DetectContentType(buf[:n])
	allowedTypes := []string{"image/jpeg", "image/png", "image/webp"}
	allowed := false
	for _, t := range allowedTypes {
		if strings.HasPrefix(contentType, t) {
			allowed = true
			break
		}
	}
	if !allowed {
		return "", fmt.Errorf("tipe file tidak didukung: %s", contentType)
	}

	// Generate nama file unik
	ext := strings.ToLower(filepath.Ext(file.Filename))
	filename := fmt.Sprintf("%s_%s%s",
		time.Now().Format("20060102150405"),
		randomString(8),
		ext,
	)

	// Reset reader ke awal
	src.Seek(0, io.SeekStart)

	// Simpan file
	dst, err := os.Create(filepath.Join(uploadDir, filename))
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}

	return filename, nil
}

func DeleteFile(uploadDir, filename string) {
	if filename == "" {
		return
	}
	// filepath.Base untuk mencegah path traversal §5.3
	safeName := filepath.Base(filename)
	path := filepath.Join(uploadDir, safeName)
	os.Remove(path)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}