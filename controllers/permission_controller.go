// controllers/permission_controller.go
package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/penealfa/go-starter-api/models"
	"github.com/penealfa/go-starter-api/services"
)

type PermissionController struct {
	permissionService *services.PermissionService
}

func NewPermissionController(permSvc *services.PermissionService) *PermissionController {
	return &PermissionController{permissionService: permSvc}
}

func (ctrl *PermissionController) CreatePermission(c *gin.Context) {
	var perm models.Permission
	if err := c.ShouldBindJSON(&perm); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	createdPerm, err := ctrl.permissionService.CreatePermission(&perm)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create permission")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create permission"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Permission created", "permission": createdPerm})
}

func (ctrl *PermissionController) GetPermission(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		log.Error().Err(err).Msg("Invalid permission ID")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	perm, err := ctrl.permissionService.GetPermissionByID(uint(id))
	if err != nil {
		log.Error().Err(err).Msg("Permission not found")
		c.JSON(http.StatusNotFound, gin.H{"error": "Permission not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"permission": perm})
}

func (ctrl *PermissionController) UpdatePermission(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		log.Error().Err(err).Msg("Invalid permission ID")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	var updatedPerm models.Permission
	if err := c.ShouldBindJSON(&updatedPerm); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	perm, err := ctrl.permissionService.UpdatePermission(uint(id), &updatedPerm)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update permission")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update permission"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Permission updated", "permission": perm})
}

func (ctrl *PermissionController) DeletePermission(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		log.Error().Err(err).Msg("Invalid permission ID")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	if err := ctrl.permissionService.DeletePermission(uint(id)); err != nil {
		log.Error().Err(err).Msg("Failed to delete permission")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete permission"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Permission deleted"})
}

func (ctrl *PermissionController) ListPermissions(c *gin.Context) {
	perms, err := ctrl.permissionService.ListPermissions()
	if err != nil {
		log.Error().Err(err).Msg("Failed to list permissions")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list permissions"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"permissions": perms})
}