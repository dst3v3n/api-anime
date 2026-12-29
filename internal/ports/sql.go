package ports

import (
	"context"

	"github.com/dst3v3n/api-anime/internal/domain/dto"
)

type SQLPort interface {
	CreateUser(ctx context.Context, user dto.NewUser) (dto.User, error)
	FindByUsername(ctx context.Context, username string) (dto.UserRecord, error)
	FindByID(ctx context.Context, ID string) (dto.User, error)
	FindByEmail(ctx context.Context, email string) (dto.UserRecord, error)
	FindRecordByID(ctx context.Context, ID string) (dto.UserRecord, error)
	AdminExists(ctx context.Context) (bool, error)
	ListUsers(ctx context.Context, limit, offset int) ([]dto.User, uint, error)
	UpdateUser(ctx context.Context, user dto.UpdateUser) (dto.User, error)
	UpdatePassword(ctx context.Context, ID string, passwordHash string) error
	DeleteUser(ctx context.Context, ID string) error
	Ping(ctx context.Context) error
	Close() error
}
