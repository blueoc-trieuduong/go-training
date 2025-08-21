package handlers

import (
	"net/http"
	"strconv"

	"go-training/internal/services"

	"github.com/gin-gonic/gin"
)

type AssetHandler struct {
	service *services.AssetService
}

func NewAssetHandler() *AssetHandler {
	return &AssetHandler{service: services.NewAssetService()}
}

func (h *AssetHandler) CreateFolder(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := c.GetUint("userID")
	folder, err := h.service.CreateFolder(req.Name, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create folder"})
		return
	}
	c.JSON(http.StatusCreated, folder)
}

func (h *AssetHandler) GetFolder(c *gin.Context) {
	folderID, _ := strconv.ParseUint(c.Param("folderId"), 10, 32)
	folder, err := h.service.GetFolderByID(uint(folderID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Folder not found"})
		return
	}
	c.JSON(http.StatusOK, folder)
}

func (h *AssetHandler) UpdateFolder(c *gin.Context) {
	userID := c.GetUint("userID")
	folderID, _ := strconv.ParseUint(c.Param("folderId"), 10, 32)
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	folder, err := h.service.UpdateFolder(uint(folderID), userID, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, folder)
}

func (h *AssetHandler) DeleteFolder(c *gin.Context) {
	userID := c.GetUint("userID")
	folderID, _ := strconv.ParseUint(c.Param("folderId"), 10, 32)
	if err := h.service.DeleteFolder(uint(folderID), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Folder deleted"})
}

func (h *AssetHandler) CreateNote(c *gin.Context) {
	folderID, _ := strconv.ParseUint(c.Param("folderId"), 10, 32)
	var req struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := c.GetUint("userID")
	note, err := h.service.CreateNote(req.Title, req.Body, uint(folderID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, note)
}

func (h *AssetHandler) GetNote(c *gin.Context) {
	noteID, _ := strconv.ParseUint(c.Param("noteId"), 10, 32)
	note, err := h.service.GetNoteByID(uint(noteID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Note not found"})
		return
	}
	c.JSON(http.StatusOK, note)
}

func (h *AssetHandler) UpdateNote(c *gin.Context) {
	noteID, _ := strconv.ParseUint(c.Param("noteId"), 10, 32)
	var req struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	note, err := h.service.UpdateNote(uint(noteID), req.Title, req.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update note"})
		return
	}
	c.JSON(http.StatusOK, note)
}

func (h *AssetHandler) DeleteNote(c *gin.Context) {
	noteID, _ := strconv.ParseUint(c.Param("noteId"), 10, 32)
	if err := h.service.DeleteNote(uint(noteID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete note"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Note deleted"})
}
