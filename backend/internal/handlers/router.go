package handlers

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/myungsworld/fundit/internal/config"
	"github.com/myungsworld/fundit/internal/services"
)

type Router struct {
	engine          *gin.Engine
	campaignService *services.CampaignService
	config          *config.Config
}

func NewRouter(cs *services.CampaignService, cfg *config.Config) *Router {
	gin.SetMode(gin.ReleaseMode)

	r := &Router{
		engine:          gin.New(),
		campaignService: cs,
		config:          cfg,
	}

	r.setupMiddleware()
	r.setupRoutes()

	return r
}

func (r *Router) setupMiddleware() {
	r.engine.Use(gin.Logger())
	r.engine.Use(gin.Recovery())

	r.engine.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
}

func (r *Router) setupRoutes() {
	r.engine.GET("/health", r.HealthCheck)

	v1 := r.engine.Group("/api/v1")
	{
		campaigns := v1.Group("/campaigns")
		{
			campaigns.GET("", r.GetCampaigns)
			campaigns.GET("/:address", r.GetCampaign)
			campaigns.GET("/:address/summary", r.GetCampaignSummary)
			campaigns.GET("/creator/:creator", r.GetCampaignsByCreator)
		}

		v1.GET("/factory", r.GetFactoryInfo)
	}
}

func (r *Router) Start(port string) error {
	return r.engine.Run(":" + port)
}

func (r *Router) Engine() *gin.Engine {
	return r.engine
}
