package service

import (
	"context"
	"projeto-modulo-2/internal/model"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type ClienteRepository interface {
	Create(ctx context.Context, cliente model.Cliente) error
	List(ctx context.Context) ([]model.Cliente, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Cliente, error)
}

type ClienteService struct {
	repo ClienteRepository
}

func NewClienteService(repo ClienteRepository) *ClienteService {
	return &ClienteService{repo: repo}
}

func (s *ClienteService) Create(ctx context.Context, name, email, password string) (model.Cliente, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return model.Cliente{}, err
	}

	cliente, err := model.NewCliente(name, email, string(hash))
	if err != nil {
		return model.Cliente{}, err
	}

	if err := s.repo.Create(ctx, cliente); err != nil {
		return model.Cliente{}, err
	}

	return cliente, nil
}

func (s *ClienteService) List(ctx context.Context) ([]model.Cliente, error) {
	return s.repo.List(ctx)
}

func (s *ClienteService) GetByID(ctx context.Context, id uuid.UUID) (model.Cliente, error) {
	return s.repo.GetByID(ctx, id)
}
