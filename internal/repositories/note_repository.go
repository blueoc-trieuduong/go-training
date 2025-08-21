package repositories

import (
	"go-training/internal/models"
	"go-training/pkg/database"
)

type NoteRepository struct{}

func (r *NoteRepository) CreateNote(note *models.Note) error {
	return database.DB.Create(note).Error
}

func (r *NoteRepository) GetNoteByID(id uint) (*models.Note, error) {
	var note models.Note
	err := database.DB.First(&note, id).Error
	return &note, err
}

func (r *NoteRepository) UpdateNote(note *models.Note) error {
	return database.DB.Save(note).Error
}

func (r *NoteRepository) DeleteNote(id uint) error {
	return database.DB.Delete(&models.Note{}, id).Error
}
