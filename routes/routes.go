package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/penealfa/go-starter-api/controllers"
	"github.com/penealfa/go-starter-api/middlewares"
	"github.com/penealfa/go-starter-api/services"
)

var requiredPermissions = make(map[string]bool) // Use map for uniqueness

// Custom registration functions to collect permissions
func RegisterPOST(r gin.IRoutes, relativePath string, permission string, roleSvc *services.RoleService, handlers ...gin.HandlerFunc) {
	requiredPermissions[permission] = true
	handlers = append([]gin.HandlerFunc{middlewares.RequirePermission(permission, roleSvc)}, handlers...)
	r.POST(relativePath, handlers...)
}

func RegisterGET(r gin.IRoutes, relativePath string, permission string, roleSvc *services.RoleService, handlers ...gin.HandlerFunc) {
	requiredPermissions[permission] = true
	handlers = append([]gin.HandlerFunc{middlewares.RequirePermission(permission, roleSvc)}, handlers...)
	r.GET(relativePath, handlers...)
}

func RegisterPUT(r gin.IRoutes, relativePath string, permission string, roleSvc *services.RoleService, handlers ...gin.HandlerFunc) {
	requiredPermissions[permission] = true
	handlers = append([]gin.HandlerFunc{middlewares.RequirePermission(permission, roleSvc)}, handlers...)
	r.PUT(relativePath, handlers...)
}

func RegisterDELETE(r gin.IRoutes, relativePath string, permission string, roleSvc *services.RoleService, handlers ...gin.HandlerFunc) {
	requiredPermissions[permission] = true
	handlers = append([]gin.HandlerFunc{middlewares.RequirePermission(permission, roleSvc)}, handlers...)
	r.DELETE(relativePath, handlers...)
}

// GetCollectedPermissions returns the list for auto-creation
func GetCollectedPermissions() []string {
	perms := []string{}
	for p := range requiredPermissions {
		perms = append(perms, p)
	}
	return perms
}

func SetupRouter(userSvc *services.UserService, roleSvc *services.RoleService, permSvc *services.PermissionService, authSvc *services.AuthService, fileSvc *services.FileService) *gin.Engine {
	r := gin.Default()
	r.Use(middlewares.LoggerMiddleware())

	// Auth routes (no permissions)
	authCtrl := controllers.NewAuthController(authSvc)
	r.POST("/login", authCtrl.Login)
	r.POST("/refresh", authCtrl.Refresh)

	// Protected API group
	api := r.Group("/api")
	api.Use(middlewares.AuthMiddleware(authSvc))

	userCtrl := controllers.NewUserController(userSvc)
	RegisterPOST(api, "/users", "create.user", roleSvc, userCtrl.CreateUser)
	RegisterGET(api, "/users", "list.users", roleSvc, userCtrl.ListUsers)
	RegisterGET(api, "/users/:id", "read.user", roleSvc, userCtrl.GetUser)
	RegisterPUT(api, "/users/:id", "update.user", roleSvc, userCtrl.UpdateUser)
	RegisterDELETE(api, "/users/:id", "delete.user", roleSvc, userCtrl.DeleteUser)

	roleCtrl := controllers.NewRoleController(roleSvc)
	RegisterPOST(api, "/roles", "create.role", roleSvc, roleCtrl.CreateRole)
	RegisterGET(api, "/roles", "list.roles", roleSvc, roleCtrl.ListRoles)
	RegisterGET(api, "/roles/:id", "read.role", roleSvc, roleCtrl.GetRole)
	RegisterPUT(api, "/roles/:id", "update.role", roleSvc, roleCtrl.UpdateRole)
	RegisterDELETE(api, "/roles/:id", "delete.role", roleSvc, roleCtrl.DeleteRole)

	permCtrl := controllers.NewPermissionController(permSvc)
	RegisterPOST(api, "/permissions", "create.permission", roleSvc, permCtrl.CreatePermission)
	RegisterGET(api, "/permissions", "list.permissions", roleSvc, permCtrl.ListPermissions)
	RegisterGET(api, "/permissions/:id", "read.permission", roleSvc, permCtrl.GetPermission)
	RegisterPUT(api, "/permissions/:id", "update.permission", roleSvc, permCtrl.UpdatePermission)
	RegisterDELETE(api, "/permissions/:id", "delete.permission", roleSvc, permCtrl.DeletePermission)

	fileCtrl := controllers.NewFileController(fileSvc)
	RegisterPOST(api, "/files/upload", "upload.file", roleSvc, fileCtrl.UploadFile)

	return r
}
