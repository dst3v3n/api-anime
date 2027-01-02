package router

import (
	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/middleware"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/gin-gonic/gin"
)

func (r *Router) userRouter(public *gin.RouterGroup, private *gin.RouterGroup) {
	public.POST("/users", r.dependencies.User.CreateUser)

	private.PATCH("/users/me", r.dependencies.User.UpdateUser)
	private.PUT("/users/me/password", r.dependencies.User.ChangePassword)
	private.GET("/users/me", r.dependencies.User.GetUser)
	private.DELETE("/users/me", r.dependencies.User.DeleteUser)

	admin := private.Group("", middleware.RequireRol(dto.RoleAdmin))
	admin.DELETE("/users/:id", r.dependencies.User.DeleteUserByID)
	admin.GET("/users", r.dependencies.User.ListUsers)
}
