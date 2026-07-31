package handler

import (
	"net/http"

	"gin_demo/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Server struct {
	db *gorm.DB
}

func NewServer(db *gorm.DB) *Server {
	return &Server{db: db}
}

func Register(router gin.IRouter, db *gorm.DB) {
	server := NewServer(db)
	router.GET("/", server.GetRoot)
	router.GET("/health", server.GetHealth)
	router.GET("/ready", server.GetReadiness)
}

// GetRoot godoc
//
//	@Summary		Get service information
//	@Description	Returns a message indicating that the HTTP service is running.
//	@Tags			system
//	@Produce		json
//	@Success		200	{object}	model.MessageResponse
//	@Router			/ [get]
func (s *Server) GetRoot(c *gin.Context) {
	c.JSON(http.StatusOK, model.MessageResponse{Message: "gin server is running"})
}

// GetHealth godoc
//
//	@Summary		Check service health
//	@Description	Returns whether the HTTP process is healthy.
//	@Tags			system
//	@Produce		json
//	@Success		200	{object}	model.StatusResponse
//	@Router			/health [get]
func (s *Server) GetHealth(c *gin.Context) {
	c.JSON(http.StatusOK, model.StatusResponse{Status: "ok"})
}

// GetReadiness godoc
//
//	@Summary		Check PostgreSQL readiness
//	@Description	Returns whether the service can communicate with PostgreSQL.
//	@Tags			system
//	@Produce		json
//	@Success		200	{object}	model.StatusResponse
//	@Failure		503	{object}	model.ErrorResponse
//	@Router			/ready [get]
func (s *Server) GetReadiness(c *gin.Context) {
	if s.db == nil {
		writeError(c, http.StatusServiceUnavailable, "PostgreSQL is unavailable")
		return
	}
	sqlDB, err := s.db.DB()
	if err != nil || sqlDB.PingContext(c.Request.Context()) != nil {
		writeError(c, http.StatusServiceUnavailable, "PostgreSQL is unavailable")
		return
	}
	c.JSON(http.StatusOK, model.StatusResponse{Status: "ready"})
}

func writeError(c *gin.Context, status int, detail string) {
	c.Header("Content-Type", "application/problem+json")
	c.JSON(status, model.ErrorResponse{
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
	})
}
