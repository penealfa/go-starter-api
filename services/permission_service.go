package services

import (
	"errors"

	"github.com/penealfa/go-starter-api/models"
	"gorm.io/gorm"
)

type PermissionService struct {
	db *gorm.DB
}

func NewPermissionService(db *gorm.DB) *PermissionService {
	return &PermissionService{db: db}
}

func (s *PermissionService) CreatePermission(perm *models.Permission) (*models.Permission, error) {
	if err := s.db.Create(perm).Error; err != nil {
		return nil, err
	}
	return perm, nil
}

func (s *PermissionService) CreateIfNotExists(name string) error {
	var perm models.Permission
	if err := s.db.Where("name = ?", name).First(&perm).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			perm.Name = name
			return s.db.Create(&perm).Error
		}
		return err
	}
	return nil
}

func (s *PermissionService) GetPermissionByID(id uint) (*models.Permission, error) {
	var perm models.Permission
	if err := s.db.First(&perm, id).Error; err != nil {
		return nil, err
	}
	return &perm, nil
}

func (s *PermissionService) GetPermissionByName(name string) (*models.Permission, error) {
	var perm models.Permission
	if err := s.db.Where("name = ?", name).First(&perm).Error; err != nil {
		return nil, err
	}
	return &perm, nil
}

func (s *PermissionService) UpdatePermission(id uint, updatedPerm *models.Permission) (*models.Permission, error) {
	perm, err := s.GetPermissionByID(id)
	if err != nil {
		return nil, err
	}
	if updatedPerm.Name != "" {
		perm.Name = updatedPerm.Name
	}
	if err := s.db.Save(perm).Error; err != nil {
		return nil, err
	}
	return perm, nil
}

func (s *PermissionService) DeletePermission(id uint) error {
	return s.db.Delete(&models.Permission{}, id).Error
}

func (s *PermissionService) ListPermissions() ([]models.Permission, error) {
	var perms []models.Permission
	if err := s.db.Find(&perms).Error; err != nil {
		return nil, err
	}
	return perms, nil
}

func (s *PermissionService) GetAllPermissions() ([]models.Permission, error) {
	var perms []models.Permission
	if err := s.db.Find(&perms).Error; err != nil {
		return nil, err
	}
	return perms, nil
}