package routes

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/ttahaiyana/phonix/config"
	"github.com/ttahaiyana/phonix/logger"
	"github.com/ttahaiyana/phonix/transport/http/handler"
	"github.com/ttahaiyana/phonix/transport/http/middleware"
)

func Register(router *gin.Engine, h *handler.HandlerContainer, logger *logger.Logger, config *config.Config) {
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.GET("/api/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Связь есть! Middleware обошли.",
		})
	})

	api := router.Group("/api/phonix/v1")

	api.Use(middleware.LoggingMiddleware(logger.Logger))
	api.Use(middleware.ResponseMiddleware())

	catalog := api.Group("/catalog")
	{

		catalog.GET("/:id", h.CatalogHandler.ViewProduct)
		catalog.GET("/search", h.CatalogHandler.SearchByName)

		catalog.GET("/", middleware.PaginationMiddleware(), h.CatalogHandler.ListProducts)

		catalogAuth := catalog.Group("/")
		catalogAuth.Use(middleware.AuthMiddleware([]byte(config.Token.Secret)), middleware.RequireRole("customer"))
		{
			catalogAuth.POST("/:id/favorite", h.FavoritesHandler.AddFavorite)
			catalogAuth.DELETE("/:id/favorite", h.FavoritesHandler.RemoveFavorite)
		}
	}

	order := api.Group("/order")
	order.Use(middleware.AuthMiddleware([]byte(config.Token.Secret)), middleware.RequireRole("customer"))
	{
		order.GET("/:id", h.OrderHandler.ViewOrder)
		order.POST("/", h.OrderHandler.MakeOrder)
	}

	cart := api.Group("/cart")
	cart.Use(middleware.AuthMiddleware([]byte(config.Token.Secret)), middleware.RequireRole("customer"))
	{
		cart.POST("/", h.CartHandler.AddItem)
		cart.GET("/", h.CartHandler.ViewCart)
		cart.PATCH("/items/:id", h.CartHandler.UpdateQuantity)
		cart.DELETE("/items/:id", h.CartHandler.RemoveFromCart)
		cart.POST("/clear", h.CartHandler.ClearCart)
	}

	profile := api.Group("/profile")
	profile.Use(middleware.AuthMiddleware([]byte(config.Token.Secret)), middleware.RequireRole("customer"))
	{
		profile.GET("/", h.ProfileHandler.ViewProfile)
		profile.PATCH("/", h.ProfileHandler.EditProfile)
	}

	auth := api.Group("/auth")
	{
		auth.POST("/register", h.AuthHandler.Register)
		auth.POST("/login", h.AuthHandler.Login)
		auth.POST("/refresh", h.AuthHandler.Refresh)
	}

	favorites := api.Group("/favorites")
	favorites.Use(middleware.AuthMiddleware([]byte(config.Token.Secret)), middleware.RequireRole("customer"))
	{
		favorites.GET("/", h.FavoritesHandler.ViewFavorites)
	}

	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware([]byte(config.Token.Secret)), middleware.RequireRole("admin"))
	{
		products := admin.Group("/products")
		{
			products.POST("/", h.AdminHandler.AddProduct)
			products.PATCH("/:id", h.AdminHandler.EditProduct)
			products.DELETE("/:id", h.AdminHandler.DeleteProduct)
		}
	}
}
