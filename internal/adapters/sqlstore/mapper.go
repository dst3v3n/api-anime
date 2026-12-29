package sqlstore

import (
	"github.com/dst3v3n/api-anime/internal/adapters/sqlstore/models"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
)

func toUser(model models.User) dto.User {
	return dto.User{
		ID:        model.ID,
		Name:      model.Name,
		LastName:  model.LastName,
		Username:  model.Username,
		Email:     model.Email,
		Role:      dto.Role(model.Role),
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}
}

func toRecord(model models.User) dto.UserRecord {
	return dto.UserRecord{
		User:         toUser(model),
		PasswordHash: model.PasswordHash,
	}
}

func toModel(user dto.NewUser) models.User {
	return models.User{
		ID:           user.ID,
		Name:         user.Name,
		LastName:     user.LastName,
		Username:     user.Username,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Role:         string(user.Role),
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}
}

func toModelUpdate(user dto.UpdateUser) models.User {
	return models.User{
		Name:     user.Name,
		LastName: user.LastName,
		Username: user.Username,
	}
}
