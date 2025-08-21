package repositories

import (
	"go-training/internal/models"
	"go-training/pkg/database"
)

type FolderRepository struct{}

func (r *FolderRepository) CreateFolder(folder *models.Folder) error {
	return database.DB.Create(folder).Error
}

func (r *FolderRepository) GetFolderByID(id uint) (*models.Folder, error) {
	var folder models.Folder
	err := database.DB.Preload("Notes").First(&folder, id).Error
	return &folder, err
}

func (r *FolderRepository) UpdateFolder(folder *models.Folder) error {
	return database.DB.Save(folder).Error
}

func (r *FolderRepository) DeleteFolder(id uint) error {
	return database.DB.Delete(&models.Folder{}, id).Error
}
