package user

import (
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	RoleDriver = "driver"
	RoleAdmin  = "admin"
)

type User struct {
	gorm.Model
	Name     string `json:"name" gorm:"type:varchar(100);not null" validate:"required"`
	Email    string `json:"email" gorm:"type:varchar(100);unique;not null" validate:"required,email"`
	Password string `json:"-" gorm:"type:varchar(100);not null" validate:"required"`
	Role     string `json:"role" gorm:"type:varchar(100);not null;default:driver" validate:"required,oneof=driver admin"`
}

func (u *User) HashPassword() error {
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hash)
	return nil
}

func (u *User) CheckPassword(password string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
}
