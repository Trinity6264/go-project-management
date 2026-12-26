package repository

import (
	"context"
	"errors"
	"fmt"
	"go-project-management/internal/shared/errs"
	"go-project-management/internal/user/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CreateUser(ctx context.Context, user *model.User) error {

	var pgErr *pgconn.PgError

	query := `INSERT INTO users (id, email, name, hashed_password, created_at, updated_at) VALUES ($1, $2, $3, $4, NOW(), NOW())`
	_, err := r.pool.Exec(ctx, query, user.ID, user.Email, user.Name, user.HashedPassword)
	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return errs.ErrUserAlreadyExists
		}
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (r *PostgresRepository) FindUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User

	// Use QueryRow for a single result
	err := r.pool.QueryRow(ctx, "SELECT id, email, name, hashed_password, created_at, updated_at FROM users WHERE email = $1", email).
		Scan(&u.ID, &u.Email, &u.Name, &u.HashedPassword, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		// Handle the "no rows" case specifically
		if err == pgx.ErrNoRows {
			return nil, errs.ErrUserNotFound
		}
		// Handle other potential errors
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &u, nil
}

func (r *PostgresRepository) GetAllUsers(ctx context.Context) ([]model.User, error) {
	var users []model.User

	rows, err := r.pool.Query(ctx, "SELECT id, email, name, hashed_password, created_at, updated_at FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var u model.User
		err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.HashedPassword, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

func (r *PostgresRepository) FindUserById(ctx context.Context, id string) (*model.User, error) {
	var u model.User

	err := r.pool.QueryRow(ctx, "SELECT id, email, name, hashed_password, created_at, updated_at FROM users WHERE id = $1", id).
		Scan(&u.ID, &u.Email, &u.Name, &u.HashedPassword, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &u, nil
}

func (r *PostgresRepository) UpdateUser(ctx context.Context, user *model.User) error {
	query := `UPDATE users SET name = $1, hashed_password = $2, updated_at = NOW() WHERE id = $3`
	_, err := r.pool.Exec(ctx, query, user.Name, user.HashedPassword, user.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresRepository) DeleteUser(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = $1`
	command, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}
	return nil
}

func (r *PostgresRepository) UserExists(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", email).Scan(&exists)
	return exists, err
}
