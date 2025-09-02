# Create folders
mkdir cmd, config, controllers, middlewares, migrations, models, routes, services, uploads

# Create files
ni cmd\main.go -Force
ni config\config.go -Force

ni controllers\auth_controller.go -Force
ni controllers\file_controller.go -Force
ni controllers\permission_controller.go -Force
ni controllers\role_controller.go -Force
ni controllers\user_controller.go -Force

ni middlewares\auth_middleware.go -Force
ni middlewares\logger_middleware.go -Force
ni middlewares\permission_middleware.go -Force

ni migrations\000001_create_users_table.up.sql -Force
ni migrations\000001_create_users_table.down.sql -Force
ni migrations\000002_create_roles_table.up.sql -Force
ni migrations\000002_create_roles_table.down.sql -Force
ni migrations\000003_create_permissions_table.up.sql -Force
ni migrations\000003_create_permissions_table.down.sql -Force
ni migrations\000004_create_role_permissions_table.up.sql -Force
ni migrations\000004_create_role_permissions_table.down.sql -Force

ni models\permission.go -Force
ni models\role.go -Force
ni models\user.go -Force

ni routes\routes.go -Force

ni services\auth_service.go -Force
ni services\file_service.go -Force
ni services\permission_service.go -Force
ni services\role_service.go -Force
ni services\user_service.go -Force

ni .env -Force
ni .gitignore -Force
ni Dockerfile -Force
ni Makefile -Force
ni docker-compose.yml -Force
ni go.mod -Force
ni go.sum -Force
ni README.md -Force
