package dto

import "time"

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleStandard Role = "standard"
)

func (r Role) IsValid() bool {
	switch r {
	case RoleAdmin, RoleStandard:
		return true
	default:
		return false
	}
}

type User struct {
	ID        string
	Name      string
	LastName  string
	Username  string
	Email     string
	Role      Role
	CreatedAt time.Time
	UpdatedAt time.Time
}

type NewUser struct {
	User
	PasswordHash string
}

type UserRecord struct {
	User
	PasswordHash string
}

type CreateUser struct {
	Name     string
	LastName string
	Username string
	Email    string
	Role     Role
	Password string
}

type UpdateUser struct {
	ID       string
	Name     string
	LastName string
	Username string
	Email    string
}
