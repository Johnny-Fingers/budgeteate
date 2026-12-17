package service

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/db"
)

func TestBackupServiceCreateSnapshot(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)

	area, err := env.catalog.CreateArea(ctx, "Vivienda", 1)
	if err != nil {
		t.Fatalf("CreateArea: %v", err)
	}
	item, err := env.catalog.CreateItem(ctx, area.ID, "Alquiler", 1)
	if err != nil {
		t.Fatalf("CreateItem: %v", err)
	}
	_, err = env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:          item.ID,
		Description:     "Alquiler dic",
		AmountBaseCents: 500000_00,
		ExpenseDate:     "2026-12-05",
	})
	if err != nil {
		t.Fatalf("CreateExpense: %v", err)
	}

	loc, _ := time.LoadLocation("America/Argentina/Buenos_Aires")
	bkpSvc := NewBackupService(env.conn, loc)
	snap, err := bkpSvc.CreateSnapshot(ctx)
	if err != nil {
		t.Fatalf("CreateSnapshot: %v", err)
	}
	if snap.Size <= 0 {
		t.Fatalf("expected non-empty backup file, got size=%d", snap.Size)
	}

	// Open the snapshot independently and verify integrity + data presence.
	bkpConn, err := db.Open(ctx, snap.Path)
	if err != nil {
		snap.Cleanup()
		t.Fatalf("open snapshot db: %v", err)
	}
	var integrity string
	if err := bkpConn.QueryRowContext(ctx, `PRAGMA integrity_check;`).Scan(&integrity); err != nil {
		_ = bkpConn.Close()
		snap.Cleanup()
		t.Fatalf("integrity_check: %v", err)
	}
	if integrity != "ok" {
		_ = bkpConn.Close()
		snap.Cleanup()
		t.Fatalf("expected integrity_check=ok, got %q", integrity)
	}

	var expCount int
	if err := bkpConn.QueryRowContext(ctx, `SELECT COUNT(*) FROM expenses`).Scan(&expCount); err != nil {
		_ = bkpConn.Close()
		snap.Cleanup()
		t.Fatalf("count expenses in snapshot: %v", err)
	}
	_ = bkpConn.Close()

	if expCount != 1 {
		snap.Cleanup()
		t.Fatalf("expected 1 expense in snapshot, got %d", expCount)
	}

	// Cleanup must remove the temp file completely.
	path := snap.Path
	snap.Cleanup()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected backup temp file to be deleted after Cleanup, err=%v", err)
	}
}
