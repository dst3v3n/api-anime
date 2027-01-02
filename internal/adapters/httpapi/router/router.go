package router

import (
	"net/http"

	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers"
	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers/tioanime"
	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/middleware"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/ports"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type Dependencies struct {
	User        *handlers.UsersHandler
	Auth        *handlers.AuthHandler
	Tioanime    *tioanime.TioanimeHandler
	Token       ports.Token
	GlobalLimit ports.RateLimit
	IPLimit     ports.RateLimit
	UserLimit   ports.RateLimit
	Logger      zerolog.Logger
}

type Router struct {
	dependencies Dependencies
}

func NewRouter(dependencies Dependencies) *Router {
	return &Router{
		dependencies: dependencies,
	}
}

func (r *Router) Setup() (*gin.Engine, error) {
	g := gin.New()
	d := r.dependencies
	if err := g.SetTrustedProxies(nil); err != nil {
		return nil, apperrors.Wrap("router", "Setup", err)
	}

	g.Use(middleware.Logger(d.Logger))
	g.Use(middleware.Recover())

	g.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"status":  "ok",
		})
	})

	g.Use(middleware.LimitGlobal(d.GlobalLimit))

	public := g.Group("", middleware.LimitByIP(d.IPLimit))
	private := g.Group("", middleware.Auth(d.Token), middleware.LimitByUser(d.UserLimit))

	r.authRoutes(public)
	r.userRouter(public, private)
	r.tioanimeRoutes(private)

	return g, nil
}
