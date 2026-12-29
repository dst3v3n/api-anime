package users

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

const (
	maxNameLength     = 100
	maxUsernameLength = 50
	minPasswordLength = 8
	maxPasswordLength = 128
)

func toNewUser(user dto.CreateUser, password, ID string) dto.NewUser {
	return dto.NewUser{
		User: dto.User{
			ID:       ID,
			Name:     user.Name,
			LastName: user.LastName,
			Email:    user.Email,
			Username: user.Username,
			Role:     user.Role,
		},
		PasswordHash: password,
	}
}

func normalize(user dto.CreateUser) dto.CreateUser {
	user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	user.Username = strings.ToLower(strings.TrimSpace(user.Username))
	user.Name = titleName(user.Name)
	user.LastName = titleName(user.LastName)

	return user
}

const maxEmailLength = 254

func isValidEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > maxEmailLength {
		return false
	}

	domain := email[strings.LastIndex(email, "@")+1:]
	return strings.Contains(strings.Trim(domain, "."), ".")
}

func titleName(name string) string {
	return cases.Title(language.Spanish).String(strings.Join(strings.Fields(name), " "))
}

func validateFields(user dto.CreateUser) error {
	fields := []struct {
		name, value string
		max         int
	}{
		{"name", user.Name, maxNameLength},
		{"lastName", user.LastName, maxNameLength},
		{"username", user.Username, maxUsernameLength},
	}

	for _, field := range fields {
		if field.value == "" {
			return fmt.Errorf("%w: %s", apperrors.ErrRequiredField, field.name)
		}
		if utf8.RuneCountInString(field.value) > field.max {
			return fmt.Errorf("%w: %s", apperrors.ErrFieldTooLong, field.name)
		}
	}

	if !isValidEmail(user.Email) {
		return apperrors.ErrInvalidEmail
	}

	length := utf8.RuneCountInString(user.Password)
	if length < minPasswordLength {
		return apperrors.ErrPasswordTooShort
	}
	if length > maxPasswordLength {
		return apperrors.ErrPasswordTooLong
	}

	return nil
}
