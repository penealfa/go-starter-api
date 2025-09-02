package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/penealfa/go-starter-api/config"
	"github.com/penealfa/go-starter-api/models"
	"github.com/penealfa/go-starter-api/routes"
	"github.com/penealfa/go-starter-api/services"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg := config.LoadConfig()

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}

	// AutoMigrate models instead of SQL files
	if err := db.AutoMigrate(&models.User{}, &models.Role{}, &models.Permission{}); err != nil {
		log.Fatal().Err(err).Msg("Failed to auto-migrate models")
	}

	// Services
	userSvc := services.NewUserService(db)
	roleSvc := services.NewRoleService(db)
	permSvc := services.NewPermissionService(db)
	authSvc := services.NewAuthService(db, cfg, userSvc)
	fileSvc := services.NewFileService(cfg)

	// Setup router to collect permissions
	r := routes.SetupRouter(userSvc, roleSvc, permSvc, authSvc, fileSvc)

	// Auto-create collected permissions
	perms := routes.GetCollectedPermissions()
	for _, p := range perms {
		if err := permSvc.CreateIfNotExists(p); err != nil {
			log.Fatal().Err(err).Msgf("Failed to auto-create permission %s", p)
		}
	}

	// Seed admin role and assign all permissions (dynamically every startup)
	adminRole, err := roleSvc.GetRoleByName("admin")
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		adminRole = &models.Role{Name: "admin"}
		if _, err := roleSvc.CreateRole(adminRole); err != nil {
			log.Fatal().Err(err).Msg("Failed to create admin role")
		}
	}
	// Always update with all current permissions
	allPerms, err := permSvc.GetAllPermissions()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to get all permissions")
	}
	if err := roleSvc.AssignPermissionsToRole(adminRole.ID, allPerms); err != nil {
		log.Fatal().Err(err).Msg("Failed to assign permissions to admin role")
	}

	// Seed admin user if not exists
	adminUser, err := userSvc.GetUserByUsername("admin")
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("adminpassword"), bcrypt.DefaultCost) // Change password in prod
		if err != nil {
			log.Fatal().Err(err).Msg("Failed to hash admin password")
		}
		adminUser = &models.User{
			Username:     "admin",
			Email:        "admin@example.com",
			PasswordHash: string(hashedPassword),
			RoleID:       adminRole.ID,
		}
		if _, err := userSvc.CreateUser(adminUser); err != nil {
			log.Fatal().Err(err).Msg("Failed to create admin user")
		}
	}

	log.Info().Msgf("Starting server on :%s", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}