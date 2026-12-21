package model

import (
	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID        uint64    `json:"id" gorm:"primarykey"`
	FirstName string    `json:"first_name" gorm:"not null"`
	LastName  string    `json:"last_name" gorm:"not null"`
	Phone     string    `json:"phone" gorm:"unique;not null"`
	Username  string    `json:"username" gorm:"unique;not null"`
	Password  string    `json:"password" gorm:"not null"`
	Image     string    `json:"image" gorm:""`
	Bio       string    `json:"bio"`
	Chats     []Chat    `json:"chats" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:TempID"`
	Contacts  []Contact `json:"contacts" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;reference:ID"`
}

type Claims struct {
	ID uint64 `json:"ID"`
	jwt.StandardClaims
}

func GetHashOfPassword(simplePassword string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(simplePassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}
