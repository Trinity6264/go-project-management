package repository

import (
	"context"
	"errors"
	"go-project-management/internal/project/dtos"
	"go-project-management/internal/project/model"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectRepository struct {
	pool *pgxpool.Pool
}

func NewProjectRepository(pool *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{pool: pool}
}

func (r *ProjectRepository) CreateProject(ctx context.Context, project *dtos.CreateProjectRequest) (*model.Project, error) {

	var pro model.Project
	var pgErr *pgconn.PgError

	query := `INSERT INTO projects (title, description, status, created_by) VALUES ($1, $2, $3, $4) RETURNING id, title, description, status, created_by, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query, project.Title, project.Description, project.Status, project.CreatedBy).Scan(&pro.ID, &pro.Title, &pro.Description, &pro.Status, &pro.CreatedBy, &pro.CreatedAt, &pro.UpdatedAt)
	if err != nil {
		if errors.As(err, &pgErr) {
			return nil, errors.New("project already exists")
		}
		return nil, err
	}

	return &pro, nil
}

func (r *ProjectRepository) GetAllProjects(ctx context.Context, userID string) ([]model.Project, error) {
	query := `SELECT id, title, description, status, created_by, created_at, updated_at FROM projects where created_by = $1`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var projects []model.Project
	for rows.Next() {
		var project model.Project
		if err := rows.Scan(&project.ID, &project.Title, &project.Description, &project.Status, &project.CreatedBy, &project.CreatedAt, &project.UpdatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}

	return projects, nil
}

func (r *ProjectRepository) GetProjectByID(ctx context.Context, id string) (*model.Project, error) {
	query := `SELECT id, title, description, status, created_by, created_at, updated_at FROM projects where id = $1`

	rows, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var project model.Project
	for rows.Next() {
		if err := rows.Scan(&project.ID, &project.Title, &project.Description, &project.Status, &project.CreatedBy, &project.CreatedAt, &project.UpdatedAt); err != nil {
			return nil, err
		}
	}

	return &project, nil
}

func (r *ProjectRepository) UpdateProject(ctx context.Context, id string, project *dtos.CreateProjectRequest) (*model.Project, error) {
	query := `UPDATE projects SET title = $1, description = $2, status = $3, updated_at = NOW() WHERE id = $4 RETURNING id, title, description, status, created_by, created_at, updated_at`

	rows, err := r.pool.Query(ctx, query, project.Title, project.Description, project.Status, id)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var pro model.Project
	for rows.Next() {
		if err := rows.Scan(&pro.ID, &pro.Title, &pro.Description, &pro.Status, &pro.CreatedBy, &pro.CreatedAt, &pro.UpdatedAt); err != nil {
			return nil, err
		}
	}

	return &pro, nil
}

func (r *ProjectRepository) DeleteProject(ctx context.Context, id string) error {
	query := `DELETE FROM projects WHERE id = $1`

	rows, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return err
	}

	// rows affect count
	

	defer rows.Close()

	return nil
}
