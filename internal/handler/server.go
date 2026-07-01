package handler

import (
	"context"
	"net/http"

	"gin_demo/internal/model"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

type Server struct {
	db *gorm.DB
}

func NewServer(db *gorm.DB) *Server {
	return &Server{db: db}
}

func Register(api huma.API, db *gorm.DB) {
	server := NewServer(db)

	huma.Register(api, huma.Operation{
		OperationID: "get-root",
		Method:      http.MethodGet,
		Path:        "/",
		Summary:     "Get service information",
		Tags:        []string{"system"},
	}, server.GetRoot)

	huma.Register(api, huma.Operation{
		OperationID: "get-health",
		Method:      http.MethodGet,
		Path:        "/health",
		Summary:     "Check service health",
		Tags:        []string{"system"},
	}, server.GetHealth)

	huma.Register(api, huma.Operation{
		OperationID: "get-readiness",
		Method:      http.MethodGet,
		Path:        "/ready",
		Summary:     "Check PostgreSQL readiness",
		Tags:        []string{"system"},
		Errors:      []int{http.StatusServiceUnavailable},
	}, server.GetReadiness)
}

func (s *Server) GetRoot(context.Context, *struct{}) (*model.MessageOutput, error) {
	return &model.MessageOutput{
		Body: model.MessageResponse{Message: "gin server is running"},
	}, nil
}

func (s *Server) GetHealth(context.Context, *struct{}) (*model.StatusOutput, error) {
	return &model.StatusOutput{
		Body: model.StatusResponse{Status: "ok"},
	}, nil
}

func (s *Server) GetReadiness(ctx context.Context, _ *struct{}) (*model.StatusOutput, error) {
	if s.db == nil {
		return nil, huma.Error503ServiceUnavailable("PostgreSQL is unavailable")
	}
	sqlDB, err := s.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		return nil, huma.Error503ServiceUnavailable("PostgreSQL is unavailable")
	}
	return &model.StatusOutput{
		Body: model.StatusResponse{Status: "ready"},
	}, nil
}
