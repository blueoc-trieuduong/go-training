package rest

import (
	"go-training/api/middleware"
	"go-training/internal/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	teamHandler := handlers.NewTeamHandler()
	assetHandler := handlers.NewAssetHandler()

	// All routes below this will require authentication
	api := router.Group("/")
	api.Use(middleware.AuthMiddleware())
	{

		teamRoutes := api.Group("/teams")
		{
			teamRoutes.GET("/:teamId", teamHandler.GetTeam)
			teamRoutes.POST("", teamHandler.CreateTeam)
			teamRoutes.POST("/:teamId/members/:memberId", teamHandler.AddMember)
			teamRoutes.DELETE("/:teamId/members/:memberId", teamHandler.RemoveMember)
			teamRoutes.POST("/:teamId/managers/:managerId", teamHandler.AddManager)
			teamRoutes.DELETE("/:teamId/managers/:managerId", teamHandler.RemoveManager)
		}

		folderRoutes := api.Group("/folders")
		{
			folderRoutes.POST("", assetHandler.CreateFolder)
			folderRoutes.GET("/:folderId", assetHandler.GetFolder)
			folderRoutes.PUT("/:folderId", assetHandler.UpdateFolder)
			folderRoutes.DELETE("/:folderId", assetHandler.DeleteFolder)
			folderRoutes.POST("/:folderId/notes", assetHandler.CreateNote)
		}

		noteRoutes := api.Group("/notes")
		{
			noteRoutes.GET("/:noteId", assetHandler.GetNote)
			noteRoutes.PUT("/:noteId", assetHandler.UpdateNote)
			noteRoutes.DELETE("/:noteId", assetHandler.DeleteNote)
		}
	}
}
