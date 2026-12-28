package models

import "time"

type User struct {
	ID           string `gorm:"type:char(36);primaryKey"`
	Name         string `gorm:"size:100;not null"`
	LastName     string `gorm:"size:100;not null"`
	Username     string `gorm:"size:50;not null;UniqueIndex:uq_users_username"`
	Email        string `gorm:"size:254;not null;UniqueIndex:uq_users_email"`
	PasswordHash string `gorm:"size:255;not null"`
	Role         string `gorm:"size:20;not null;check:chk_users_role,role IN ('admin', 'standard')"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
