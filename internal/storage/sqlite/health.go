package sqlite

import "context"

type Health struct {
	Database         string
	MigrationVersion int
}

func (s *Store) Health(ctx context.Context) (Health, error) {
	var v int
	if err := s.QueryRow(ctx, "SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&v); err != nil {
		return Health{}, err
	}
	return Health{Database: "sqlite", MigrationVersion: v}, nil
}
