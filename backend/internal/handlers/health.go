package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthResponse struct {
	Status  string `json:"status"`
	ChainID int64  `json:"chainId,omitempty"`
}

func (r *Router) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status:  "ok",
		ChainID: r.config.RPC.ChainID,
	})
}
