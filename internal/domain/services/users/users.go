package users

import (
	"context"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/ports"
	"github.com/google/uuid"
)

type UsersServices struct {
	sql     ports.SQLPort
	passHas ports.PasswordHasher
}

func NewUsersServices(sql ports.SQLPort, passHas ports.PasswordHasher) *UsersServices {
	return &UsersServices{
		sql:     sql,
		passHas: passHas,
	}
}

func (u *UsersServices) create(ctx context.Context, op string, user dto.CreateUser) (dto.User, error) {
	user = normalize(user)

	if err := validateFields(user); err != nil {
		return dto.User{}, apperrors.E("users", op, apperrors.KindInvalidInput, err)
	}

	uuidV7, err := uuid.NewV7()
	if err != nil {
		return dto.User{}, apperrors.Wrap("users", op, err)
	}

	uuidString := uuidV7.String()

	passwordHash, err := u.passHas.Hash(user.Password)
	if err != nil {
		return dto.User{}, err
	}

	newUser := toNewUser(user, passwordHash, uuidString)
	return u.sql.CreateUser(ctx, newUser)
}

func (u *UsersServices) CreateUser(ctx context.Context, user dto.CreateUser) (dto.User, error) {
	const op = "CreateUser"

	if user.Role != dto.RoleStandard {
		return dto.User{}, apperrors.E("users", op, apperrors.KindInvalidInput, apperrors.ErrInvalidRole)
	}

	return u.create(ctx, op, user)
}

func (u *UsersServices) CreateAdmin(ctx context.Context, user dto.CreateUser) (dto.User, error) {
	const op = "CreateAdmin"

	user.Role = dto.RoleAdmin

	return u.create(ctx, op, user)
}

func (u *UsersServices) ListUsers(ctx context.Context, limit, offset int) ([]dto.User, uint, error) {
	return u.sql.ListUsers(ctx, limit, offset)
}

func (u *UsersServices) DeleteUser(ctx context.Context, ID string) error {
	return u.sql.DeleteUser(ctx, ID)
}
