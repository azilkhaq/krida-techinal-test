package handler

import (
	"asset-management/internal/middleware"
	"asset-management/internal/usecase"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	auth     *usecase.AuthUsecase
	category *usecase.CategoryUsecase
	location *usecase.LocationUsecase
	asset    *usecase.AssetUsecase
	loan     *usecase.LoanUsecase
}

func NewHandler(
	auth *usecase.AuthUsecase,
	category *usecase.CategoryUsecase,
	location *usecase.LocationUsecase,
	asset *usecase.AssetUsecase,
	loan *usecase.LoanUsecase,
) *Handler {
	return &Handler{
		auth:     auth,
		category: category,
		location: location,
		asset:    asset,
		loan:     loan,
	}
}

func SetupRouter(h *Handler, authMw *middleware.AuthMiddleware) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())

	r.Static("/uploads", "./uploads")

	api := r.Group("/api")
	{
		api.POST("/auth/register", h.Register)
		api.POST("/auth/login", h.Login)

		protected := api.Group("")
		protected.Use(authMw.Handle())
		{
			protected.GET("/auth/profile", h.GetProfile)

			protected.GET("/categories", h.GetCategories)
			protected.POST("/categories", h.CreateCategory)
			protected.GET("/categories/:id", h.GetCategory)
			protected.PUT("/categories/:id", h.UpdateCategory)
			protected.DELETE("/categories/:id", h.DeleteCategory)

			protected.GET("/locations", h.GetLocations)
			protected.POST("/locations", h.CreateLocation)
			protected.GET("/locations/:id", h.GetLocation)
			protected.PUT("/locations/:id", h.UpdateLocation)
			protected.DELETE("/locations/:id", h.DeleteLocation)

			protected.GET("/assets", h.GetAssets)
			protected.POST("/assets", h.CreateAsset)
			protected.GET("/assets/stats", h.GetAssetStats)
			protected.GET("/assets/:id", h.GetAsset)
			protected.PUT("/assets/:id", h.UpdateAsset)
			protected.DELETE("/assets/:id", h.DeleteAsset)
			protected.POST("/assets/:id/upload", h.UploadAssetImage)
			protected.GET("/assets/:id/file", h.GetAssetFile)

			protected.GET("/loans", h.GetLoans)
			protected.POST("/loans", h.CreateLoan)
			protected.PUT("/loans/:id/return", h.ReturnLoan)
		}
	}

	return r
}
