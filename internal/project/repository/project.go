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

const projectWithCreatorColumns = `
	p.id, p.title, p.description, p.status, p.created_by, p.created_at, p.updated_at,
	u.id, u.email, u.name, u.created_at, u.updated_at
`

func scanProject(scanner interface{ Scan(dest ...any) error }) (*model.Project, error) {
	var pro model.Project
	err := scanner.Scan(
		&pro.ID, &pro.Title, &pro.Description, &pro.Status, &pro.CreatedBy, &pro.CreatedAt, &pro.UpdatedAt,
		&pro.Creator.ID, &pro.Creator.Email, &pro.Creator.Name, &pro.Creator.CreatedAt, &pro.Creator.UpdatedAt,
		&pro.TotalTasks,
	)
	if err != nil {
		return nil, err
	}
	return &pro, nil
}

func (r *ProjectRepository) CreateProject(ctx context.Context, project *dtos.CreateProjectRequest, userID string) (*model.Project, error) {
	query := `
		WITH inserted AS (
			INSERT INTO projects (title, description, status, created_by)
			VALUES ($1, $2, $3, $4)
			RETURNING id, title, description, status, created_by, created_at, updated_at
		)
		SELECT ` + projectWithCreatorColumns + `, 0::bigint AS total_tasks
		FROM inserted p
		JOIN users u ON u.id = p.created_by`

	return scanProject(r.pool.QueryRow(ctx, query, project.Title, project.Description, dtos.Active, userID))
}

func (r *ProjectRepository) GetAllProjects(ctx context.Context, userID string) ([]model.Project, error) {
	query := `
		SELECT ` + projectWithCreatorColumns + `, COUNT(t.id) AS total_tasks
		FROM projects p
		JOIN users u ON u.id = p.created_by
		LEFT JOIN tasks t ON t.project_id = p.id
		WHERE p.created_by = $1
		GROUP BY p.id, u.id`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []model.Project
	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, *project)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return projects, nil
}

func (r *ProjectRepository) GetProjectByID(ctx context.Context, id string, userId string) (*model.Project, error) {
	query := `
		SELECT ` + projectWithCreatorColumns + `, COUNT(t.id) AS total_tasks
		FROM projects p
		JOIN users u ON u.id = p.created_by
		LEFT JOIN tasks t ON t.project_id = p.id
		WHERE p.id = $1 AND p.created_by = $2
		GROUP BY p.id, u.id`

	project, err := scanProject(r.pool.QueryRow(ctx, query, id, userId))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrProjectNotFound
		}
		return nil, err
	}

	return project, nil
}

func (r *ProjectRepository) UpdateProject(ctx context.Context, id string, project *dtos.CreateProjectRequest, userId string) (*model.Project, error) {
	query := `
		WITH updated AS (
			UPDATE projects
			SET title = $1, description = $2, updated_at = NOW()
			WHERE id = $3 AND created_by = $4
			RETURNING id, title, description, status, created_by, created_at, updated_at
		)
		SELECT ` + projectWithCreatorColumns + `, (SELECT COUNT(*) FROM tasks t WHERE t.project_id = p.id) AS total_tasks
		FROM updated p
		JOIN users u ON u.id = p.created_by`

	pro, err := scanProject(r.pool.QueryRow(ctx, query, project.Title, project.Description, id, userId))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrProjectNotFound
		}
		return nil, err
	}

	return pro, nil
}

func (r *ProjectRepository) DeleteProject(ctx context.Context, id string, userId string) error {
	query := `DELETE FROM projects WHERE id = $1 AND created_by = $2`

	rows, err := r.pool.Exec(ctx, query, id, userId)
	if err != nil {
		return err
	}

	if rows.RowsAffected() == 0 {
		return errs.ErrProjectNotFound
	}

	return nil
}

func (r *ProjectRepository) UpdateProjectStatus(ctx context.Context, id string, status string, userId string) (*model.Project, error) {
	query := `
		WITH updated AS (
			UPDATE projects
			SET status = $1, updated_at = NOW()
			WHERE id = $2 AND created_by = $3
			RETURNING id, title, description, status, created_by, created_at, updated_at
		)
		SELECT ` + projectWithCreatorColumns + `, (SELECT COUNT(*) FROM tasks t WHERE t.project_id = p.id) AS total_tasks
		FROM updated p
		JOIN users u ON u.id = p.created_by`

	pro, err := scanProject(r.pool.QueryRow(ctx, query, status, id, userId))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrProjectNotFound
		}
		return nil, err
	}
	return pro, nil
}
