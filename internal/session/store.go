package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"H13Transcriber/internal/domain"
)

var validSessionID = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

type Store struct {
	dir string
}

func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

func (store *Store) Save(session domain.TranscriptSession) error {
	safeID, err := validateSessionID(session.ID)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(store.dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(store.dir, 0o700); err != nil {
		return fmt.Errorf("could not set permissions on the session folder: %w", err)
	}

	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	path := store.path(safeID)
	tmpFile, err := os.CreateTemp(store.dir, safeID+"-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}

func (store *Store) Load(id string) (domain.TranscriptSession, error) {
	safeID, err := validateSessionID(id)
	if err != nil {
		return domain.TranscriptSession{}, err
	}

	data, err := os.ReadFile(store.path(safeID))
	if err != nil {
		return domain.TranscriptSession{}, err
	}

	var session domain.TranscriptSession
	if err := json.Unmarshal(data, &session); err != nil {
		return domain.TranscriptSession{}, err
	}
	return session, nil
}

func (store *Store) path(id string) string {
	return filepath.Join(store.dir, id+".json")
}

func validateSessionID(id string) (string, error) {
	if id == "" || id == "." || id == ".." || filepath.IsAbs(id) || !validSessionID.MatchString(id) {
		return "", fmt.Errorf("invalid session ID %q", id)
	}
	return id, nil
}
