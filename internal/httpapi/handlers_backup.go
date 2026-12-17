package httpapi

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
)

func (s *Server) handleDownloadBackup(w http.ResponseWriter, r *http.Request) {
	snap, err := s.backup.CreateSnapshot(r.Context())
	if err != nil {
		s.logger.Error("backup snapshot failed", slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, "failed to create database backup")
		return
	}
	defer snap.Cleanup()

	f, err := os.Open(snap.Path)
	if err != nil {
		s.logger.Error("open backup snapshot failed", slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, "failed to read database backup")
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", "application/x-sqlite3")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, snap.Filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", snap.Size))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)

	if _, err := io.Copy(w, f); err != nil {
		s.logger.Warn("backup stream interrupted", slog.Any("error", err))
	}
}
