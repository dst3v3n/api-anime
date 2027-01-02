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
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	LastName  string    `json:"last_name"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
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
}
