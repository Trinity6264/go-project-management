package repository

import (
	"context"
	"errors"
	"go-project-management/internal/project/dtos"
	"go-project-management/internal/project/model"
	"go-project-management/internal/shared/errs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectRepository struct {
	pool *pgxpool.Pool
}

func NewProjectRepository(pool *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{pool: pool}
}

func (r *ProjectRepository) CreateProject(ctx context.Context, project *dtos.CreateProjectRequest, userID string) (*model.Project, error) {

	var pro model.Project

	query := `INSERT INTO projects (title, description, status, created_by) VALUES ($1, $2, $3, $4) RETURNING id, title, description, status, created_by, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query, project.Title, project.Description, "active", userID).Scan(&pro.ID, &pro.Title, &pro.Description, &pro.Status, &pro.CreatedBy, &pro.CreatedAt, &pro.UpdatedAt)
	if err != nil {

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

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return projects, nil
}

func (r *ProjectRepository) GetProjectByID(ctx context.Context, id string, userId string) (*model.Project, error) {
	query := `SELECT id, title, description, status, created_by, created_at, updated_at FROM projects where id = $1 AND created_by = $2`
	var project model.Project

	err := r.pool.QueryRow(ctx, query, id, userId).Scan(&project.ID, &project.Title, &project.Description, &project.Status, &project.CreatedBy, &project.CreatedAt, &project.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrProjectNotFound
		}
		return nil, err
	}

	return &project, nil
}

func (r *ProjectRepository) UpdateProject(ctx context.Context, id string, project *dtos.CreateProjectRequest, userId string) (*model.Project, error) {
	query := `UPDATE projects SET title = $1, description = $2, status = $3, updated_at = NOW() WHERE id = $4 AND created_by = $5 RETURNING id, title, description, status, created_by, created_at, updated_at`

	var pro model.Project
	err := r.pool.QueryRow(ctx, query, project.Title, project.Description, "active", id, userId).Scan(&pro.ID, &pro.Title, &pro.Description, &pro.Status, &pro.CreatedBy, &pro.CreatedAt, &pro.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrProjectNotFound
		}
		return nil, err
	}

	return &pro, nil
}

func (r *ProjectRepository) DeleteProject(ctx context.Context, id string, userId string) error {
	query := `DELETE FROM projects WHERE id = $1 AND created_by = $2`

	rows, err := r.pool.Exec(ctx, query, id, userId)
	if err != nil {
		return err
	}

	// rows affect count
	if rows.RowsAffected() == 0 {
		return errs.ErrProjectNotFound
	}

	return nil
}

func (r *ProjectRepository) UpdateProjectStatus(ctx context.Context, id string, status string, userId string) (*model.Project, error) {
	query := `UPDATE projects SET status = $1, updated_at = NOW() WHERE id = $2 AND created_by = $3 RETURNING id, title, description, status, created_by, created_at, updated_at`
	var pro model.Project
	err := r.pool.QueryRow(ctx, query, status, id, userId).Scan(&pro.ID, &pro.Title, &pro.Description, &pro.Status, &pro.CreatedBy, &pro.CreatedAt, &pro.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrProjectNotFound
		}
		return nil, err
	}
	return &pro, nil
}
