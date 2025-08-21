package repositories

import (
	"go-training/internal/models"
	"go-training/pkg/database"
)

type TeamRepository struct{}

func (r *TeamRepository) CreateTeam(team *models.Team) error {
	return database.DB.Create(team).Error
}

func (r *TeamRepository) GetTeamByID(id uint) (*models.Team, error) {
	var team models.Team
	err := database.DB.Preload("Managers").Preload("Members").First(&team, id).Error
	return &team, err
}

func (r *TeamRepository) AddMember(team *models.Team, user *models.User) error {
	return database.DB.Model(team).Association("Members").Append(user)
}

func (r *TeamRepository) RemoveMember(team *models.Team, user *models.User) error {
	return database.DB.Model(team).Association("Members").Delete(user)
}

func (r *TeamRepository) AddManager(team *models.Team, user *models.User) error {
	return database.DB.Model(team).Association("Managers").Append(user)
}

func (r *TeamRepository) RemoveManager(team *models.Team, user *models.User) error {
	return database.DB.Model(team).Association("Managers").Delete(user)
}
