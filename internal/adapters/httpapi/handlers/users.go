package handlers

import (
	"strconv"

	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers/response"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/services/users"
	"github.com/gin-gonic/gin"
)

type UsersHandler struct {
	user *users.UsersServices
}

func NewUsersHandler(user *users.UsersServices) *UsersHandler {
	return &UsersHandler{
		user: user,
	}
}

func (u *UsersHandler) GetUser(c *gin.Context) {
	userID := c.GetString("userID")

	user, err := u.user.GetUser(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, apperrors.Wrap("UsersHandler", "GetUser", err))
		return
	}

	response.OK(c, toUserResponse(user))
}

func (u *UsersHandler) CreateUser(c *gin.Context) {
	var user createUserRequest
	if err := c.ShouldBindJSON(&user); err != nil {
		response.Error(c, apperrors.E("UsersHandler", "CreateUser", apperrors.KindInvalidInput, apperrors.ErrInvalidBody))
		return
	}

	res, err := u.user.CreateUser(c.Request.Context(), toCreateUser(user))
	if err != nil {
		response.Error(c, apperrors.Wrap("UsersHandler", "CreateUser", err))
		return
	}

	response.Created(c, toUserResponse(res))
}

func (u *UsersHandler) UpdateUser(c *gin.Context) {
	var userUpdate updateUserRequest
	if err := c.ShouldBindJSON(&userUpdate); err != nil {
		response.Error(c, apperrors.E("UsersHandler", "UpdateUser", apperrors.KindInvalidInput, apperrors.ErrInvalidBody))
		return
	}

	userID := c.GetString("userID")

	res, err := u.user.UpdateUser(c.Request.Context(), toUpdateUser(userID, userUpdate))
	if err != nil {
		response.Error(c, apperrors.Wrap("UsersHandler", "UpdateUser", err))
		return
	}

	response.OK(c, toUserResponse(res))
}

func (u *UsersHandler) ChangePassword(c *gin.Context) {
	var body changePassword
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, apperrors.E("UsersHandler", "ChangePassword", apperrors.KindInvalidInput, apperrors.ErrInvalidBody))
		return
	}

	userID := c.GetString("userID")

	err := u.user.ChangePassword(c.Request.Context(), userID, body.OldPassword, body.NewPassword)
	if err != nil {
		response.Error(c, apperrors.Wrap("UsersHandler", "ChangePassword", err))
		return
	}

	response.NoContent(c)
}

func (u *UsersHandler) DeleteUser(c *gin.Context) {
	userID := c.GetString("userID")

	if err := u.user.DeleteUser(c.Request.Context(), userID); err != nil {
		response.Error(c, apperrors.Wrap("UsersHandler", "DeleteUser", err))
		return
	}

	response.NoContent(c)
}

func (u *UsersHandler) DeleteUserByID(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		response.Error(c, apperrors.E("UsersHandler", "DeleteUserByID", apperrors.KindInvalidInput, apperrors.ErrRequiredField))
		return
	}

	if err := u.user.DeleteUser(c.Request.Context(), userID); err != nil {
		response.Error(c, apperrors.Wrap("UsersHandler", "DeleteUserByID", err))
		return
	}

	response.NoContent(c)
}

func (u *UsersHandler) ListUsers(c *gin.Context) {
	limit := c.DefaultQuery("limit", "20")
	page := c.DefaultQuery("page", "1")

	limitInt, err := strconv.Atoi(limit)
	if err != nil {
		response.Error(c, apperrors.E("UsersHandler", "ListUsers", apperrors.KindInvalidInput, apperrors.ErrInvalidPagination))
		return
	}

	pageInt, err := strconv.Atoi(page)
	if err != nil {
		response.Error(c, apperrors.E("UsersHandler", "ListUsers", apperrors.KindInvalidInput, apperrors.ErrInvalidPagination))
		return
	}

	if pageInt < 1 || limitInt < 1 {
		response.Error(c, apperrors.E("UsersHandler", "ListUsers", apperrors.KindInvalidInput, apperrors.ErrInvalidPagination))
		return
	}

	offset := limitInt * (pageInt - 1)

	res, pagination, err := u.user.ListUsers(c.Request.Context(), limitInt, offset)
	if err != nil {
		response.Error(c, apperrors.Wrap("UsersHandler", "ListUsers", err))
		return
	}

	users := make([]userResponse, 0)

	for _, user := range res {
		users = append(users, toUserResponse(user))
	}

	response.Paginated(c, users, uint(pageInt), pagination)
}
