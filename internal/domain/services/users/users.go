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
	auth    ports.Token
}

func NewUsersServices(sql ports.SQLPort, passHas ports.PasswordHasher, auth ports.Token) *UsersServices {
	return &UsersServices{
		sql:     sql,
		passHas: passHas,
		auth:    auth,
	}
}

func (u *UsersServices) create(ctx context.Context, op string, user dto.CreateUser) (dto.User, error) {
	user = normalizeCreate(user)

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
		return dto.User{}, apperrors.Wrap("users", op, err)
	}

	newUser := toNewUser(user, passwordHash, uuidString)
	created, err := u.sql.CreateUser(ctx, newUser)
	if err != nil {
		return dto.User{}, apperrors.Wrap("users", op, err)
	}

	return created, nil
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
	list, totalPages, err := u.sql.ListUsers(ctx, limit, offset)
	if err != nil {
		return nil, 0, apperrors.Wrap("users", "ListUsers", err)
	}

	return list, totalPages, nil
}

func (u *UsersServices) DeleteUser(ctx context.Context, ID string) error {
	if err := u.sql.DeleteUser(ctx, ID); err != nil {
		return apperrors.Wrap("users", "DeleteUser", err)
	}
	return apperrors.Wrap("users", "DeleteUser", u.auth.RevokeUserSession(ctx, ID))
}

func (u *UsersServices) UpdateUser(ctx context.Context, user dto.UpdateUser) (dto.User, error) {
	const op = "UpdateUser"
	user = normalizeUpdate(user)

	if user.ID == "" || user.Name == "" && user.LastName == "" && user.Username == "" {
		return dto.User{}, apperrors.E("users", op, apperrors.KindInvalidInput, apperrors.ErrRequiredField)
	}

	if err := validateNames(user.Name, user.LastName, user.Username, false); err != nil {
		return dto.User{}, apperrors.E("users", op, apperrors.KindInvalidInput, err)
	}

	result, err := u.sql.UpdateUser(ctx, user)
	return result, apperrors.Wrap("users", op, err)
}

func (u *UsersServices) ChangePassword(ctx context.Context, ID, oldPassword, newPassword string) error {
	const op = "ChangePassword"

	if ID == "" {
		return apperrors.E("users", op, apperrors.KindInvalidInput, apperrors.ErrRequiredField)
	}

	user, err := u.sql.FindRecordByID(ctx, ID)
	if err != nil {
		return apperrors.Wrap("users", op, err)
	}

	isPassword, err := u.passHas.Verify(oldPassword, user.PasswordHash)
	if err != nil {
		return apperrors.Wrap("users", op, err)
	}

	if !isPassword {
		return apperrors.E("users", op, apperrors.KindUnauthorized, apperrors.ErrInvalidCredentials)
	}

	if err := validatePassword(newPassword); err != nil {
		return apperrors.E("users", op, apperrors.KindInvalidInput, err)
	}

	passwordHash, err := u.passHas.Hash(newPassword)
	if err != nil {
		return apperrors.Wrap("users", op, err)
	}

	err = u.sql.UpdatePassword(ctx, ID, passwordHash)
	if err != nil {
		return apperrors.Wrap("users", op, err)
	}

	err = u.auth.RevokeUserSession(ctx, ID)
	return apperrors.Wrap("users", op, err)
}

func (u *UsersServices) GetUser(ctx context.Context, ID string) (dto.User, error) {
	const op = "GetUser"

	if ID == "" {
		return dto.User{}, apperrors.E("users", op, apperrors.KindInvalidInput, apperrors.ErrRequiredField)
	}

	user, err := u.sql.FindByID(ctx, ID)

	return user, apperrors.Wrap("users", op, err)
}
