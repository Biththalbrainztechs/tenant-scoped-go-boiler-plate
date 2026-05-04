package port

import "context"

type SeedRepository interface {
	IsRoleTableEmpty(ctx context.Context) (bool, error)
	SeedRoleTableFromCSV(ctx context.Context, filePath string) error
}
type SeedService interface {
	SeedRoleTableFromCSV(ctx context.Context, filePath string) error
}
