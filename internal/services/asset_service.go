package services

import (
	"errors"
	"go-training/internal/models"
	"go-training/internal/repositories"
)

type AssetService struct {
	folderRepo repositories.FolderRepository
	noteRepo   repositories.NoteRepository
}

func NewAssetService() *AssetService {
	return &AssetService{
		folderRepo: repositories.FolderRepository{},
		noteRepo:   repositories.NoteRepository{},
	}
}

// Folder
func (s *AssetService) CreateFolder(name string, ownerID uint) (*models.Folder, error) {
	folder := &models.Folder{
		Name:    name,
		OwnerID: ownerID,
	}
	err := s.folderRepo.CreateFolder(folder)
	return folder, err
}

func (s *AssetService) GetFolderByID(id uint) (*models.Folder, error) {
	return s.folderRepo.GetFolderByID(id)
}

func (s *AssetService) UpdateFolder(id, ownerID uint, name string) (*models.Folder, error) {
	folder, err := s.folderRepo.GetFolderByID(id)
	if err != nil {
		return nil, err
	}
	if folder.OwnerID != ownerID {
		return nil, errors.New("you are not allowed to update this folder")
	}
	folder.Name = name
	err = s.folderRepo.UpdateFolder(folder)
	return folder, err
}

func (s *AssetService) DeleteFolder(id, ownerID uint) error {
	// Check if the folder belongs to the user
	folder, err := s.folderRepo.GetFolderByID(id)
	if err != nil {
		return err
	}
	if folder.OwnerID != ownerID {
		return errors.New("you are not allowed to delete this folder")
	}
	return s.folderRepo.DeleteFolder(id)
}

// Note
func (s *AssetService) CreateNote(title, body string, folderID, ownerID uint) (*models.Note, error) {
	note := &models.Note{
		Title:    title,
		Body:     body,
		FolderID: folderID,
		OwnerID:  ownerID,
	}
	err := s.noteRepo.CreateNote(note)
	return note, err
}

func (s *AssetService) GetNoteByID(id uint) (*models.Note, error) {
	return s.noteRepo.GetNoteByID(id)
}

func (s *AssetService) UpdateNote(id uint, title, body string) (*models.Note, error) {
	note, err := s.noteRepo.GetNoteByID(id)
	if err != nil {
		return nil, err
	}
	note.Title = title
	note.Body = body
	err = s.noteRepo.UpdateNote(note)
	return note, err
}

func (s *AssetService) DeleteNote(id uint) error {
	return s.noteRepo.DeleteNote(id)
}
