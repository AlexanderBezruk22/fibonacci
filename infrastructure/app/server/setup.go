package server

import (
	"context"
	"fibonacci/core/config"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Server struct {
	engine *gin.Engine
}

func New() *Server {
	engine := gin.New()

	server := &Server{engine: engine}

	engine.Use(TimeoutMiddleware(time.Duration(config.CONTEXT_TIMEOUT) * time.Second))
	engine.Use(gin.Recovery())
	engine.Use(gin.Logger())

	return server
}

func (server *Server) Engine() *gin.Engine {
	return server.engine
}

func TimeoutMiddleware(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)

		c.Next()
		if ctx.Err() == context.DeadlineExceeded {
			if !c.Writer.Written() {
				c.JSON(http.StatusRequestTimeout, gin.H{
					"error": "Request timeout: The operation exceeded the allowed time limit.",
				})
				c.Abort()
			}
		}
	}
}
