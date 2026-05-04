package repository

// import (
// 	"internal/adapter/storage/postgres"
// )

// type UserRepository struct {
// 	DB *postgres.DB
// }

// func NewUserRepository(db *postgres.DB) *UserRepository {
// 	return &UserRepository{DB: db}
// }

// func (ur *UserRepository) CreateUser(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error) {
// 	query, args, err := sq.
// 		Insert("\"users\"").
// 		Columns("id", "username", "password", "role_id", "created_at", "updated_at").
// 		Values(uuid.New(), user.User.UserName, user.User.Password, user.User.RoleId, time.Now(), time.Now()).
// 		Suffix("RETURNING id, username, password, role_id, created_at, updated_at").
// 		PlaceholderFormat(sq.Dollar).
// 		ToSql()

// 	if err != nil {
// 		return nil, err
// 	}
// 	err = ur.DB.QueryRow(ctx, query, args...).Scan(
// 		&user.User.ID,
// 		&user.User.UserName,
// 		&user.User.Password,
// 		&user.User.RoleId,
// 		&user.User.CreatedAt,
// 		&user.User.UpdatedAt,
// 	)

// 	if err != nil {
// 		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
// 			return nil, domain.ErrExisitingEmail
// 		}
// 	}
// 	return user, nil

// }
