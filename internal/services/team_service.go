package services

import (
	"errors"
	"go-training/internal/models"
	"go-training/internal/repositories"
	"go-training/pkg/database"
)

type TeamService struct {
	teamRepo repositories.TeamRepository
	userRepo repositories.UserRepository
}

func NewTeamService() *TeamService {
	return &TeamService{
		teamRepo: repositories.TeamRepository{},
		userRepo: repositories.UserRepository{},
	}
}

func (s *TeamService) CreateTeam(ownerID uint, teamName string, managerIDs []uint, memberIDs []uint) (*models.Team, error) {
	var managers []models.User
	var members []models.User

	if len(managerIDs) > 0 {
		if err := database.DB.Find(&managers, managerIDs).Error; err != nil {
			return nil, err
		}
	}

	if len(memberIDs) > 0 {
		if err := database.DB.Find(&members, memberIDs).Error; err != nil {
			return nil, err
		}
	}

	team := &models.Team{
		OwnerID:  ownerID,
		TeamName: teamName,
		Managers: managers,
		Members:  members,
	}

	err := s.teamRepo.CreateTeam(team)
	return team, err
}

func (s *TeamService) GetTeamByID(id uint) (*models.Team, error) {
	return s.teamRepo.GetTeamByID(id)
}

func (s *TeamService) AddMember(teamID, userID, editorID uint) error {
	team, err := s.teamRepo.GetTeamByID(teamID)
	if err != nil {
		return err
	}

	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return err
	}

	for _, manager := range team.Managers {
		if manager.ID == editorID {
			return s.teamRepo.AddMember(team, user)
		}
	}
	return errors.New("user is not a manager of team")
}

func (s *TeamService) RemoveMember(teamID, userID, editorID uint) error {
	team, err := s.teamRepo.GetTeamByID(teamID)
	if err != nil {
		return err
	}
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return err
	}

	for _, manager := range team.Managers {
		if manager.ID == editorID {
			return s.teamRepo.RemoveMember(team, user)
		}
	}
	return errors.New("user is not a manager of team")
}

func (s *TeamService) AddManager(teamID, userID, editorID uint) error {
	team, err := s.teamRepo.GetTeamByID(teamID)
	if err != nil {
		return err
	}

	if team.OwnerID != editorID {
		return errors.New("user is not the owner of the team")
	}

	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return err
	}

	return s.teamRepo.AddManager(team, user)
}

func (s *TeamService) RemoveManager(teamID, userID, editorID uint) error {
	team, err := s.teamRepo.GetTeamByID(teamID)
	if err != nil {
		return err
	}

	if team.OwnerID != editorID {
		return errors.New("user is not the owner of the team")
	}

	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return err
	}
	return s.teamRepo.RemoveManager(team, user)
}
