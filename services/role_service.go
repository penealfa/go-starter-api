package services

import (
	"github.com/penealfa/go-starter-api/models"
	"gorm.io/gorm"
)

type RoleService struct {
	db *gorm.DB
}

func NewRoleService(db *gorm.DB) *RoleService {
	return &RoleService{db: db}
}

func (s *RoleService) CreateRole(role *models.Role) (*models.Role, error) {
	if err := s.db.Create(role).Error; err != nil {
		return nil, err
	}
	return role, nil
}

func (s *RoleService) GetRoleByID(id uint) (*models.Role, error) {
	var role models.Role
	if err := s.db.Preload("Permissions").First(&role, id).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (s *RoleService) GetRoleByName(name string) (*models.Role, error) {
	var role models.Role
	if err := s.db.Preload("Permissions").Where("name = ?", name).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (s *RoleService) UpdateRole(id uint, updatedRole *models.Role) (*models.Role, error) {
	role, err := s.GetRoleByID(id)
	if err != nil {
		return nil, err
	}
	if updatedRole.Name != "" {
		role.Name = updatedRole.Name
	}
	if len(updatedRole.Permissions) > 0 {
		s.db.Model(role).Association("Permissions").Replace(updatedRole.Permissions)
	}
	if err := s.db.Save(role).Error; err != nil {
		return nil, err
	}
	return role, nil
}

func (s *RoleService) AssignPermissionsToRole(roleID uint, permissions []models.Permission) error {
	role, err := s.GetRoleByID(roleID)
	if err != nil {
		return err
	}
	return s.db.Model(role).Association("Permissions").Replace(permissions)
}

func (s *RoleService) DeleteRole(id uint) error {
	return s.db.Delete(&models.Role{}, id).Error
}

func (s *RoleService) ListRoles() ([]models.Role, error) {
	var roles []models.Role
	if err := s.db.Preload("Permissions").Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}