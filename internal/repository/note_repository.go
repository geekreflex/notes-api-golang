package repository

import (
	"github.com/geekreflex/notes-api/internal/models"
	"gorm.io/gorm"
)

type NoteRepository struct {
	db *gorm.DB
}

func NewNoteRepository(db *gorm.DB) *NoteRepository {
	return &NoteRepository{db: db}
}

func (r *NoteRepository) GetAll(userID uint) ([]models.Note, error) {
	var notes []models.Note
	result := r.db.Where("user_id = ?", userID).Order("created_at desc").Find(&notes)
	return notes, result.Error
}

func (r *NoteRepository) GetByID(id uint, userID uint) (*models.Note, error) {
	var note models.Note
	result := r.db.Where("id = ? AND user_id = ?", id, userID).First(&note, id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &note, nil
}

func (r *NoteRepository) Create(note *models.Note) error {
	return r.db.Create(note).Error
}

func (r *NoteRepository) Update(note *models.Note) error {
	return r.db.Save(note).Error
}

func (r *NoteRepository) Delete(id uint, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Note{}).Error
}
