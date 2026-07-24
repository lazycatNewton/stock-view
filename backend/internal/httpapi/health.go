package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	StartedAt time.Time
}

func NewHealthHandler() HealthHandler {
	return HealthHandler{StartedAt: time.Now()}
}

func (h HealthHandler) Check(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":     "ok",
		"service":    "stock-view-api",
		"started_at": h.StartedAt.UTC().Format(time.RFC3339),
	})
}
