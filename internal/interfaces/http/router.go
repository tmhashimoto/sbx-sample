package httpapi

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/tmhashimoto/sbx-sample/internal/application"
)

func NewRouter(tasks *application.TaskService) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Recovery())

	config := huma.DefaultConfig("sbx-sample", "0.1.0")
	config.DocsPath = "/docs"
	api := humagin.New(engine, config)

	NewHandlers(tasks).Register(api)
	return engine
}
