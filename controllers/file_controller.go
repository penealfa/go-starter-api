package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/penealfa/go-starter-api/services"
)

type FileController struct {
	fileService *services.FileService
}

func NewFileController(fileSvc *services.FileService) *FileController {
	return &FileController{fileService: fileSvc}
}

func (ctrl *FileController) UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		log.Error().Err(err).Msg("Invalid file upload")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file"})
		return
	}
	src, err := file.Open()
	if err != nil {
		log.Error().Err(err).Msg("Failed to open file")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process file"})
		return
	}
	defer src.Close()
	path, err := ctrl.fileService.UploadFile(file.Filename, src)
	if err != nil {
		log.Error().Err(err).Msg("Failed to upload file")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload file"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "File uploaded", "path": path})
}