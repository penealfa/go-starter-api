package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/penealfa/go-starter-api/services"
)

func RequirePermission(permission string, roleSvc *services.RoleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleID := c.GetUint("roleID")
		role, err := roleSvc.GetRoleByID(roleID)
		if err != nil {
			log.Error().Err(err).Msg("Failed to fetch role")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			c.Abort()
			return
		}
		hasPerm := false
		for _, p := range role.Permissions {
			if p.Name == permission {
				hasPerm = true
				break
			}
		}
		if !hasPerm {
			log.Warn().Msgf("Insufficient permissions for %s", permission)
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			c.Abort()
			return
		}
		c.Next()
	}
}