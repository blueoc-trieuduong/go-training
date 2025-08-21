package handlers

import (
	"net/http"
	"strconv"

	"go-training/internal/services"

	"github.com/gin-gonic/gin"
)

type TeamHandler struct {
	service *services.TeamService
}

func NewTeamHandler() *TeamHandler {
	return &TeamHandler{service: services.NewTeamService()}
}

type CreateTeamRequest struct {
	TeamName string `json:"teamName"`
	Managers []uint `json:"managers"`
	Members  []uint `json:"members"`
}

func (h *TeamHandler) CreateTeam(c *gin.Context) {
	userRole := c.GetString("userRole")
	if userRole != "manager" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not allowed to create teams"})
		return
	}

	var req CreateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("userID")

	team, err := h.service.CreateTeam(userID, req.TeamName, req.Managers, req.Members)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create team"})
		return
	}

	c.JSON(http.StatusCreated, team)
}

func (h *TeamHandler) GetTeam(c *gin.Context) {
	teamID, _ := strconv.ParseUint(c.Param("teamId"), 10, 32)
	team, err := h.service.GetTeamByID(uint(teamID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get team"})
		return
	}
	c.JSON(http.StatusOK, team)
}

func (h *TeamHandler) AddMember(c *gin.Context) {
	userRole := c.GetString("userRole")
	if userRole != "manager" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not allowed to add member"})
		return
	}
	userID := c.GetUint("userID")
	teamID, _ := strconv.ParseUint(c.Param("teamId"), 10, 32)
	memberID, _ := strconv.ParseUint(c.Param("memberId"), 10, 32)

	err := h.service.AddMember(uint(teamID), uint(memberID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Member added successfully"})
}

func (h *TeamHandler) RemoveMember(c *gin.Context) {
	userRole := c.GetString("userRole")
	if userRole != "manager" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not allowed to remove member"})
		return
	}
	userID := c.GetUint("userID")
	teamID, _ := strconv.ParseUint(c.Param("teamId"), 10, 32)
	memberID, _ := strconv.ParseUint(c.Param("memberId"), 10, 32)

	err := h.service.RemoveMember(uint(teamID), uint(memberID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Member removed successfully"})
}

func (h *TeamHandler) AddManager(c *gin.Context) {
	userRole := c.GetString("userRole")
	if userRole != "manager" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not allowed to add manager"})
		return
	}
	userID := c.GetUint("userID")
	teamID, _ := strconv.ParseUint(c.Param("teamId"), 10, 32)
	managerID, _ := strconv.ParseUint(c.Param("managerId"), 10, 32)

	err := h.service.AddManager(uint(teamID), uint(managerID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Manager added successfully"})
}

func (h *TeamHandler) RemoveManager(c *gin.Context) {
	userRole := c.GetString("userRole")
	if userRole != "manager" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not allowed to remove manager"})
		return
	}
	userID := c.GetUint("userID")
	teamID, _ := strconv.ParseUint(c.Param("teamId"), 10, 32)
	managerID, _ := strconv.ParseUint(c.Param("managerId"), 10, 32)

	err := h.service.RemoveManager(uint(teamID), uint(managerID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Manager removed successfully"})
}
