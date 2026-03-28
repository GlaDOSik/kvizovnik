package repository

import (
	"github.com/ludek/kvizovnik/internal/models"
	"gorm.io/gorm"
)

type FolderRepository struct {
	db *gorm.DB
}

func NewFolderRepository(db *gorm.DB) *FolderRepository {
	return &FolderRepository{db: db}
}

func (r *FolderRepository) Create(folder *models.Folder) error {
	return r.db.Create(folder).Error
}

func (r *FolderRepository) GetByID(id uint) (*models.Folder, error) {
	var folder models.Folder
	err := r.db.Preload("Children").Preload("Medias").First(&folder, id).Error
	return &folder, err
}

func (r *FolderRepository) GetRoots() ([]models.Folder, error) {
	var folders []models.Folder
	err := r.db.Where("parent_id IS NULL").Find(&folders).Error
	return folders, err
}

func (r *FolderRepository) GetAll() ([]models.Folder, error) {
	var folders []models.Folder
	err := r.db.Find(&folders).Error
	return folders, err
}

func (r *FolderRepository) Update(folder *models.Folder) error {
	return r.db.Save(folder).Error
}

func (r *FolderRepository) Delete(id uint) error {
	return r.db.Delete(&models.Folder{}, id).Error
}

// GetSubtreeFolderIDs returns the given folder ID plus all descendant folder IDs.
func (r *FolderRepository) GetSubtreeFolderIDs(id uint) ([]uint, error) {
	ids := []uint{id}
	queue := []uint{id}
	for len(queue) > 0 {
		var children []models.Folder
		if err := r.db.Select("id").Where("parent_id IN ?", queue).Find(&children).Error; err != nil {
			return nil, err
		}
		queue = queue[:0]
		for _, c := range children {
			ids = append(ids, c.ID)
			queue = append(queue, c.ID)
		}
	}
	return ids, nil
}

type MediaRepository struct {
	db *gorm.DB
}

func NewMediaRepository(db *gorm.DB) *MediaRepository {
	return &MediaRepository{db: db}
}

func (r *MediaRepository) Create(media *models.Media) error {
	return r.db.Create(media).Error
}

func (r *MediaRepository) GetByID(id uint) (*models.Media, error) {
	var media models.Media
	err := r.db.First(&media, id).Error
	return &media, err
}

func (r *MediaRepository) GetByFolder(folderID uint) ([]models.Media, error) {
	var medias []models.Media
	err := r.db.Where("folder_id = ?", folderID).Find(&medias).Error
	return medias, err
}

func (r *MediaRepository) Delete(id uint) error {
	return r.db.Delete(&models.Media{}, id).Error
}
