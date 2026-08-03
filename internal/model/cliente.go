package model

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type Cliente struct {
	ID           uuid.UUID
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

func NewCliente(name, email, passwordHash string) (Cliente, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Cliente{}, ErrNameRequired
	}

	email = strings.TrimSpace(email)
	if email == "" {
		return Cliente{}, ErrEmailRequired
	}

	if passwordHash == "" {
		return Cliente{}, ErrPasswordRequired
	}

	id, err := uuid.NewV7()
	if err != nil {
		return Cliente{}, err
	}

	return Cliente{
		ID:           id,
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}, nil
}
