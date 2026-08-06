package repository

import (
	"context"
	"errors"
	"fmt"
	"projeto-modulo-2/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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

func (repo *ClienteRepository) List(ctx context.Context) ([]model.Cliente, error) {
	rows, err := repo.bancoDados.Query(ctx, `SELECT id, name, email, password_hash, 
created_at FROM clientes ORDER BY created_at,`)
	if err != nil {
		return nil, fmt.Errorf("listar clientes: %w", err)
	}
	defer rows.Close()

	var clientes []model.Cliente
	for rows.Next() {
		var c model.Cliente
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.PasswordHash, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("ler cliente: %w", err)
		}
		clientes = append(clientes, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("percorrer colunas para pegar clientes: %w", err)
	}
	return clientes, nil
}

func (repo *ClienteRepository) GetByID(ctx context.Context, id uuid.UUID) (model.Cliente, error) {
	var c model.Cliente
	err := repo.bancoDados.QueryRow(
		ctx,
		`SELECT id, name, email, password_hash, created_at FROM clientes WHERE id = $1`, id,
	).Scan(&c.ID, &c.Name, &c.Email, &c.PasswordHash, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Cliente{}, model.ErrClienteNotFound
	}
	if err != nil {
		return model.Cliente{}, fmt.Errorf("buscar cliente: %w", err)
	}
	return c, nil
}
