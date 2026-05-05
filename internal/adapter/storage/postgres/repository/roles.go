package repository

import (
	"context"

	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/storage/postgres"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	sq "github.com/Masterminds/squirrel"
)

// github.com/Biththalbrainztechs/go_boiler_plate

type RoleRepository struct {
	DB *postgres.DB
}

func NewRoleRepository(db *postgres.DB) *RoleRepository {
	return &RoleRepository{DB: db}
}

func (r *RoleRepository) CreateRole(ctx context.Context, role *domain.Role) (*domain.Role, error) {
	// Use squirrel to build the query
	query, args, err := sq.
		Insert("role").
		Columns("role_type").
		Values(role.RoleType).
		Suffix("Returning id,role_type,created_at,updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	// Execute the query
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&role.ID,
		&role.RoleType,
		&role.CreatedAt,
		&role.UpdatedAt,
	)
	return role, err
}
