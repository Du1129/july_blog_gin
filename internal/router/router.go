package router

import (
	"gin_demo/internal/handler"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(db *gorm.DB) *gin.Engine {
	engine := gin.Default()
	config := huma.DefaultConfig("Gin Demo API", "1.0.0")
	config.DocsRenderer = huma.DocsRendererSwaggerUI
	api := humagin.New(engine, config)
	handler.Register(api, db)

	return engine
}
