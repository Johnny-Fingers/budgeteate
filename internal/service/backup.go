package service

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type BackupService struct {
	db    *sql.DB
	loc   *time.Location
	nowFn func() time.Time
}

func NewBackupService(db *sql.DB, loc *time.Location) *BackupService {
	return &BackupService{
		db:    db,
		loc:   loc,
		nowFn: time.Now,
	}
}

// BackupSnapshot represents a consistent point-in-time SQLite backup file.
type BackupSnapshot struct {
	Path     string
	Filename string
	Size     int64
	Cleanup  func()
}

// CreateSnapshot produces an independent, consistent SQLite copy using VACUUM INTO
// (safe under WAL mode and concurrent readers/writers). Callers MUST invoke Cleanup().
func (s *BackupService) CreateSnapshot(ctx context.Context) (*BackupSnapshot, error) {
	tmpDir, err := os.MkdirTemp("", "budgeteate-backup-*")
	if err != nil {
		return nil, fmt.Errorf("create backup temp dir: %w", err)
	}
	cleanup := func() {
		_ = os.RemoveAll(tmpDir)
	}

	now := s.nowFn()
	if s.loc != nil {
		now = now.In(s.loc)
	}
	filename := fmt.Sprintf("budgeteate-backup-%s.db", now.Format("20060102-150405"))
	targetPath := filepath.Join(tmpDir, filename)

	if _, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, targetPath); err != nil {
		cleanup()
		return nil, fmt.Errorf("vacuum into backup: %w", err)
	}

	info, err := os.Stat(targetPath)
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("stat backup file: %w", err)
	}

	return &BackupSnapshot{
		Path:     targetPath,
		Filename: filename,
		Size:     info.Size(),
		Cleanup:  cleanup,
	}, nil
}
