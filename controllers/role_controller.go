package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/penealfa/go-starter-api/models"
	"github.com/penealfa/go-starter-api/services"
)

type RoleController struct {
	roleService *services.RoleService
}

func NewRoleController(roleSvc *services.RoleService) *RoleController {
	return &RoleController{roleService: roleSvc}
}

func (ctrl *RoleController) CreateRole(c *gin.Context) {
	var role models.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	createdRole, err := ctrl.roleService.CreateRole(&role)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create role")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create role"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Role created", "role": createdRole})
}

func (ctrl *RoleController) GetRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		log.Error().Err(err).Msg("Invalid role ID")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	role, err := ctrl.roleService.GetRoleByID(uint(id))
	if err != nil {
		log.Error().Err(err).Msg("Role not found")
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"role": role})
}

func (ctrl *RoleController) UpdateRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		log.Error().Err(err).Msg("Invalid role ID")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	var updatedRole models.Role
	if err := c.ShouldBindJSON(&updatedRole); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	role, err := ctrl.roleService.UpdateRole(uint(id), &updatedRole)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update role")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update role"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Role updated", "role": role})
}

func (ctrl *RoleController) DeleteRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		log.Error().Err(err).Msg("Invalid role ID")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	if err := ctrl.roleService.DeleteRole(uint(id)); err != nil {
		log.Error().Err(err).Msg("Failed to delete role")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete role"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Role deleted"})
}

func (ctrl *RoleController) ListRoles(c *gin.Context) {
	roles, err := ctrl.roleService.ListRoles()
	if err != nil {
		log.Error().Err(err).Msg("Failed to list roles")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list roles"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"roles": roles})
}