package repository

import (
	"context"
	"fmt"

	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/storage/postgres"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
)

type UserRepository struct {
	DB *postgres.DB
}

func NewUserRepository(db *postgres.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) CreateUser(ctx context.Context, in *domain.User) (*domain.User, error) {
	query, args, err := r.DB.QueryBuilder.
		Insert("users").
		Columns(
			"phone",
			"email",
			"full_name",
			"username",
			"user_type",
			"password_hash",
			"is_password_expired",
			"tenant_id",
		).
		Values(
			in.Phone,
			in.Email,
			in.FullName,
			in.UserName,
			in.UserType,
			in.Password.Hash(),
			in.IsPasswordExpired,
			in.TenantID,
		).
		Suffix(`RETURNING
			id, email, full_name, user_type`).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("UserRepo.CreateUser build: %w", err)
	}

	var u domain.User
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&u.ID,
		&u.Email,
		&u.FullName,
		&u.UserType,
	)
	if err != nil {
		return nil, fmt.Errorf("UserRepo.CreateUser scan: %w", err)
	}

	return &u, nil
}
