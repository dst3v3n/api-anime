package router

import "github.com/gin-gonic/gin"

func (r *Router) authRoutes(public *gin.RouterGroup) {
	public.POST("/auth/login", r.dependencies.Auth.Login)
	public.POST("/auth/refresh", r.dependencies.Auth.Refresh)
	public.POST("/auth/logout", r.dependencies.Auth.Logout)
}
