package user

import (
	"context"
	"project/internal/domain/model"
)

type GetCommand struct {
	ID        *uint64
	FirstName *string          `json:"first_name" gorm:"not null"`
	LastName  *string          `json:"last_name" gorm:"not null"`
	Phone     *string          `json:"phone" gorm:"unique;not null"`
	Username  *string          `json:"username" gorm:"unique;not null"`
	Password  *string          `json:"password" gorm:"not null"`
	Image     *string          `json:"image" gorm:"unique;not null"`
	Bio       *string          `json:"bio"`
	Contacts  *[]model.Contact `json:"contacts"`
	Chats     *[]model.Chat    `json:"chats"`
}

type Repository interface {
	Add(ctx context.Context, model model.User) (model.User, error)
	Get(ctx context.Context, cmd GetCommand) ([]model.User, error)
	Update(ctx context.Context, cmd GetCommand) (model.User, error)
	Delete(ctx context.Context, cmd GetCommand) (model.User, error)
	GetByKey(ctx context.Context, key string) ([]model.User, error)
	DeleteMessage(ctx context.Context, condition model.Message) (model.Message, error)
}
