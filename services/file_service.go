package services

import (
	"io"
	"os"
	"path/filepath"

	"github.com/penealfa/go-starter-api/config"
)

type FileService struct {
	config *config.Config
}

func NewFileService(cfg *config.Config) *FileService {
	return &FileService{config: cfg}
}

func (s *FileService) UploadFile(filename string, file io.Reader) (string, error) {
	if err := os.MkdirAll(s.config.UploadDir, os.ModePerm); err != nil {
		return "", err
	}
	path := filepath.Join(s.config.UploadDir, filename)
	out, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer out.Close()
	if _, err := io.Copy(out, file); err != nil {
		return "", err
	}
	return path, nil
}