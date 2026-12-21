package request

import (
	"fmt"
	"github.com/go-playground/validator/v10"
)

type SignUp struct {
	FirstName *string `json:"first_name" validate:"required"`
	LastName  *string `json:"last_name" validate:"required"`
	Phone     *string `json:"phone" validate:"required,e164"`
	Username  *string `json:"username" validate:"required"`
	Password  *string `json:"password"  validate:"required"`
	Image     *string `json:"image" validate:"omitempty"`
	Bio       *string `json:"bio" validate:"omitempty"`
}

func (s SignUp) Validate() error {
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.Struct(s); err != nil {
		return fmt.Errorf("create request validation failed %w", err)
	}
	return nil
}

type Login struct {
	Username *string `json:"username" validate:"required"`
	Password *string `json:"password"  validate:"required"`
}

func (l Login) Validate() error {
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.Struct(l); err != nil {
		return fmt.Errorf("create request validation failed %w", err)
	}
	return nil
}

type Change struct {
	FirstName *string `json:"first_name" validate:"omitempty"`
	LastName  *string `json:"last_name" validate:"omitempty"`
	Phone     *string `json:"phone" validate:"omitempty,e164"`
	Username  *string `json:"username" validate:"omitempty"`
	Password  *string `json:"password"  validate:"omitempty"`
	Image     *string `json:"image" validate:"omitempty"`
	Bio       *string `json:"bio" validate:"omitempty"`
}

func (c Change) Validate() error {
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.Struct(c); err != nil {
		return fmt.Errorf("create request validation failed %w", err)
	}
	return nil
}

type AddContact struct {
	ContactID   *uint64 `json:"contact_id" validate:"required"`
	ContactName *string `json:"contact_name" validate:"required"`
}

func (ac AddContact) Validate() error {
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.Struct(ac); err != nil {
		return fmt.Errorf("create request validation failed %w", err)
	}
	return nil
}

type AddChat struct {
	UserID *uint64 `json:"user" validate:"required"`
}

func (ac AddChat) Validate() error {
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.Struct(ac); err != nil {
		return fmt.Errorf("create request validation failed %w", err)
	}
	return nil
}

type AddMessage struct {
	Message string `json:"message" validate:"required"`
}

func (am AddMessage) Validate() error {
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.Struct(am); err != nil {
		return fmt.Errorf("create request validation failed %w", err)
	}
	return nil
}
