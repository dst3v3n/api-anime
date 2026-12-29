package apianime

import (
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/ports"
)

type UserStore = ports.SQLPort

type User = dto.User

type NewUser = dto.NewUser

type UserRecord = dto.UserRecord

type Role = dto.Role

const (
	RoleAdmin    = dto.RoleAdmin
	RoleStandard = dto.RoleStandard
)
