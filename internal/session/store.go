package session

import (
	"encoding/json"
	"os"
	"path/filepath"

	"H13Transcriber/internal/domain"
)

type Store struct {
	dir string
}

func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

func (store *Store) Save(session domain.TranscriptSession) error {
	if err := os.MkdirAll(store.dir, 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	path := store.path(session.ID)
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}

func (store *Store) Load(id string) (domain.TranscriptSession, error) {
	data, err := os.ReadFile(store.path(id))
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
