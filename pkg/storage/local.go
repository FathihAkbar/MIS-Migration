package storage

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"math/rand"
)

func SaveFile(file *multipart.FileHeader, uploadDir string) (string, error) {
	// Buat folder kalau belum ada
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		return "", err
	}

	// Generate nama file unik
	ext := filepath.Ext(file.Filename)
	randomStr := randomString(8)
	filename := fmt.Sprintf("%s_%s%s",
		time.Now().Format("20060102150405"),
		randomStr,
		ext,
	)

	// Simpan file
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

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
	path := filepath.Join(uploadDir, filename)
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