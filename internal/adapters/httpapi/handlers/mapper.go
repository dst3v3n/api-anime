package handlers

import "github.com/dst3v3n/api-anime/internal/domain/dto"

func toCreateUser(user createUserRequest) dto.CreateUser {
	return dto.CreateUser{
		Name:     user.Name,
		LastName: user.LastName,
		Username: user.Username,
		Email:    user.Email,
		Role:     dto.RoleStandard,
		Password: user.Password,
	}
}

func toUserResponse(user dto.User) userResponse {
	return userResponse{
		ID:        user.ID,
		Name:      user.Name,
		LastName:  user.LastName,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func toUpdateUser(ID string, user updateUserRequest) dto.UpdateUser {
	return dto.UpdateUser{
		ID:       ID,
		Name:     user.Name,
		LastName: user.LastName,
		Username: user.Username,
	}
}
