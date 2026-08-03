package repository

import (
	"context"
	"errors"
	"fmt"
	"projeto-modulo-2/internal/model"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ClienteRepository struct {
	bancoDados *pgxpool.Pool
}

func NewClienteRepository(bancoDados *pgxpool.Pool) *ClienteRepository {
	return &ClienteRepository{bancoDados: bancoDados}
}

func (repo *ClienteRepository) Create(ctx context.Context, cliente model.Cliente) error {
	_, err := repo.bancoDados.Exec(
		ctx,
		`INSERT INTO clientes (id, name, email,
password_hash, created_at) VALUES ($1, $2, $3, 
$4, $5)`, cliente.ID, cliente.Name,
		cliente.Email, cliente.PasswordHash, cliente.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.
			Code == "23505" {
			return model.ErrEmailAlreadyExist
		}
		return fmt.Errorf("criar cliente: %w", err)
	}
	return nil
}
