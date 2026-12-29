package sqlstore

import (
	"context"
	"errors"

	"github.com/dst3v3n/api-anime/internal/adapters/sqlstore/models"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/ports"
	"gorm.io/gorm"
)

const serviceName = "sqlstore"

type UserStore struct {
	db *gorm.DB
}

func NewUserStore(db *gorm.DB) ports.SQLPort {
	if !db.TranslateError {
		db.TranslateError = true
	}

	return &UserStore{
		db: db,
	}
}

func (s *UserStore) CreateUser(ctx context.Context, user dto.NewUser) (dto.User, error) {
	const op = "CreateUser"

	userModel := toModel(user)
	err := gorm.G[models.User](s.db).Create(ctx, &userModel)

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		cause := apperrors.ErrUserExists

		if user.Role == dto.RoleAdmin {
			exists, existsErr := s.AdminExists(ctx)
			if existsErr != nil {
				return dto.User{}, apperrors.Wrap(serviceName, op, existsErr)
			}
			if exists {
				cause = apperrors.ErrAdminExists
			}
		}

		return dto.User{}, apperrors.E(serviceName, op, apperrors.KindConflict, cause)
	}

	if err != nil {
		return dto.User{}, apperrors.Wrap(serviceName, op, err)
	}

	return toUser(userModel), nil
}

func (s *UserStore) FindByUsername(ctx context.Context, username string) (dto.UserRecord, error) {
	const op = "FindByUsername"

	userModel, err := gorm.G[models.User](s.db).Where("username = ?", username).First(ctx)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.UserRecord{}, apperrors.E(serviceName, op, apperrors.KindNotFound, apperrors.ErrUserNotFound)
	}

	if err != nil {
		return dto.UserRecord{}, apperrors.Wrap(serviceName, op, err)
	}

	return toRecord(userModel), nil
}

func (s *UserStore) FindByID(ctx context.Context, ID string) (dto.User, error) {
	const op = "FindByID"

	userModel, err := gorm.G[models.User](s.db).Where("id = ?", ID).First(ctx)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.User{}, apperrors.E(serviceName, op, apperrors.KindNotFound, apperrors.ErrUserNotFound)
	}

	if err != nil {
		return dto.User{}, apperrors.Wrap(serviceName, op, err)
	}

	return toUser(userModel), nil
}

func (s *UserStore) FindByEmail(ctx context.Context, email string) (dto.UserRecord, error) {
	const op = "FindByEmail"

	userModel, err := gorm.G[models.User](s.db).Where("email = ?", email).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.UserRecord{}, apperrors.E(serviceName, op, apperrors.KindNotFound, apperrors.ErrUserNotFound)
	}

	if err != nil {
		return dto.UserRecord{}, apperrors.Wrap(serviceName, op, err)
	}

	return toRecord(userModel), nil
}

func (s *UserStore) FindRecordByID(ctx context.Context, ID string) (dto.UserRecord, error) {
	const op = "FindRecordByID"

	userModel, err := gorm.G[models.User](s.db).Where("id = ?", ID).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.UserRecord{}, apperrors.E(serviceName, op, apperrors.KindNotFound, apperrors.ErrUserNotFound)
	}

	if err != nil {
		return dto.UserRecord{}, apperrors.Wrap(serviceName, op, err)
	}

	return toRecord(userModel), nil
}

func (s *UserStore) AdminExists(ctx context.Context) (bool, error) {
	count, err := gorm.G[models.User](s.db).Where("role = ?", string(dto.RoleAdmin)).Count(ctx, "id")
	if err != nil {
		return false, apperrors.Wrap(serviceName, "AdminExists", err)
	}

	return count > 0, nil
}

func (s *UserStore) ListUsers(ctx context.Context, limit, offset int) ([]dto.User, uint, error) {
	const op = "List"

	if limit < 1 || limit > 100 || offset < 0 {
		return nil, 0, apperrors.E(serviceName, op, apperrors.KindInvalidInput, apperrors.ErrInvalidPagination)
	}

	count, err := gorm.G[models.User](s.db).Count(ctx, "id")
	if err != nil {
		return nil, 0, apperrors.Wrap(serviceName, op, err)
	}

	if offset > 0 && int64(offset) >= count {
		return nil, 0, apperrors.E(serviceName, op, apperrors.KindNotFound, apperrors.ErrPageNotFound)
	}

	result, err := gorm.G[models.User](s.db).Order("created_at").Limit(limit).Offset(offset).Find(ctx)
	if err != nil {
		return nil, 0, apperrors.Wrap(serviceName, op, err)
	}

	users := make([]dto.User, 0, len(result))
	for _, user := range result {
		users = append(users, toUser(user))
	}

	totalPages := (count + int64(limit) - 1) / int64(limit)

	return users, uint(totalPages), nil
}

func (s *UserStore) UpdateUser(ctx context.Context, user dto.UpdateUser) (dto.User, error) {
	const op = "UpdateUser"
	update := toModelUpdate(user)

	_, err := gorm.G[models.User](s.db).Where("id = ?", user.ID).Updates(ctx, update)

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		cause := apperrors.ErrUserExists
		return dto.User{}, apperrors.E(serviceName, op, apperrors.KindConflict, cause)
	}

	if err != nil {
		return dto.User{}, apperrors.Wrap(serviceName, op, err)
	}

	return s.FindByID(ctx, user.ID)
}

func (s *UserStore) UpdatePassword(ctx context.Context, ID, passwordHash string) error {
	const op = "UpdatePassword"

	rows, err := gorm.G[models.User](s.db).Where("id = ?", ID).Update(ctx, "password_hash", passwordHash)
	if err != nil {
		return apperrors.Wrap(serviceName, op, err)
	}

	if rows == 0 {
		return apperrors.E(serviceName, op, apperrors.KindNotFound, apperrors.ErrUserNotFound)
	}

	return nil
}

func (s *UserStore) DeleteUser(ctx context.Context, ID string) error {
	const op = "DeleteUser"

	rows, err := gorm.G[models.User](s.db).Where("id = ? AND role <> ?", ID, string(dto.RoleAdmin)).Delete(ctx)
	if err != nil {
		return apperrors.Wrap(serviceName, op, err)
	}

	if rows == 0 {
		if _, err := s.FindByID(ctx, ID); err != nil {
			return apperrors.Wrap(serviceName, op, err)
		}

		return apperrors.E(serviceName, op, apperrors.KindForbidden, apperrors.ErrAdminProtected)
	}

	return nil
}

func (s *UserStore) Ping(ctx context.Context) error {
	const op = "Ping"

	db, err := s.db.DB()
	if err != nil {
		return apperrors.Wrap(serviceName, op, err)
	}

	return apperrors.Wrap(serviceName, op, db.PingContext(ctx))
}

func (s *UserStore) Close() error {
	const op = "Close"

	db, err := s.db.DB()
	if err != nil {
		return apperrors.Wrap(serviceName, op, err)
	}

	return apperrors.Wrap(serviceName, op, db.Close())
}
