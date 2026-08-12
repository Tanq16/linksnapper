package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/goccy/go-yaml"
	"github.com/google/uuid"
)

type Note struct {
	ID        string    `yaml:"id,omitempty" json:"id"`
	Title     string    `yaml:"title,omitempty" json:"title,omitempty"`
	Content   string    `yaml:"content" json:"content"`
	Color     string    `yaml:"color,omitempty" json:"color,omitempty"`
	Pinned    bool      `yaml:"pinned,omitempty" json:"pinned,omitempty"`
	CreatedAt time.Time `yaml:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt time.Time `yaml:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

type NoteInput struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Color   string `json:"color"`
	Pinned  bool   `json:"pinned"`
}

type NoteConfig struct {
	Notes []Note `yaml:"notes" json:"notes"`
}

var ErrNoteNotFound = errors.New("note not found")

type NoteStore struct {
	file string
	mu   sync.Mutex
}

func NewNoteStore(dataDir string) *NoteStore {
	return &NoteStore{file: filepath.Join(dataDir, "notes.yaml")}
}

func (s *NoteStore) Load() (NoteConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	config, err := s.load()
	if err != nil {
		return NoteConfig{}, err
	}
	if ensureNoteIDs(&config) {
		if err := s.save(config); err != nil {
			return NoteConfig{}, err
		}
	}
	return config, nil
}

func (s *NoteStore) List() ([]Note, error) {
	config, err := s.Load()
	if err != nil {
		return nil, err
	}
	return config.Notes, nil
}

func (s *NoteStore) Create(input NoteInput) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	config, err := s.load()
	if err != nil {
		return Note{}, err
	}
	ensureNoteIDs(&config)

	now := time.Now().UTC()
	note := Note{
		ID:        uuid.NewString(),
		Title:     strings.TrimSpace(input.Title),
		Content:   input.Content,
		Color:     normalizeNoteColor(input.Color),
		Pinned:    input.Pinned,
		CreatedAt: now,
		UpdatedAt: now,
	}

	config.Notes = append([]Note{note}, config.Notes...)
	if err := s.save(config); err != nil {
		return Note{}, err
	}
	return note, nil
}

func (s *NoteStore) Update(id string, input NoteInput) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	config, err := s.load()
	if err != nil {
		return Note{}, err
	}
	ensureNoteIDs(&config)

	idx := slices.IndexFunc(config.Notes, func(n Note) bool {
		return n.ID == id
	})
	if idx == -1 {
		return Note{}, ErrNoteNotFound
	}

	existing := config.Notes[idx]
	note := Note{
		ID:        id,
		Title:     strings.TrimSpace(input.Title),
		Content:   input.Content,
		Color:     normalizeNoteColor(input.Color),
		Pinned:    input.Pinned,
		CreatedAt: existing.CreatedAt,
		UpdatedAt: time.Now().UTC(),
	}
	if note.CreatedAt.IsZero() {
		note.CreatedAt = note.UpdatedAt
	}

	config.Notes[idx] = note
	if err := s.save(config); err != nil {
		return Note{}, err
	}
	return note, nil
}

func (s *NoteStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	config, err := s.load()
	if err != nil {
		return err
	}
	ensureNoteIDs(&config)

	before := len(config.Notes)
	config.Notes = slices.DeleteFunc(config.Notes, func(n Note) bool {
		return n.ID == id
	})
	if len(config.Notes) == before {
		return ErrNoteNotFound
	}
	return s.save(config)
}

func (s *NoteStore) ExportJSON() ([]byte, error) {
	config, err := s.Load()
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(config, "", "  ")
}

func (s *NoteStore) ImportJSON(data []byte, mode string) error {
	if mode != "merge" && mode != "replace" {
		return fmt.Errorf("invalid import mode %q", mode)
	}

	var document struct {
		Notes *[]Note `json:"notes"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return err
	}
	if document.Notes == nil {
		return fmt.Errorf("notes field is required")
	}

	imported := NoteConfig{Notes: *document.Notes}
	ensureNoteIDs(&imported)

	s.mu.Lock()
	defer s.mu.Unlock()

	if mode == "replace" {
		return s.save(imported)
	}

	config, err := s.load()
	if err != nil {
		return err
	}
	ensureNoteIDs(&config)

	seenIDs := make(map[string]int)
	for i, note := range config.Notes {
		seenIDs[note.ID] = i
	}

	for _, incoming := range imported.Notes {
		if idx, found := seenIDs[incoming.ID]; found {
			config.Notes[idx] = incoming
		} else {
			config.Notes = append(config.Notes, incoming)
		}
	}

	return s.save(config)
}

func (s *NoteStore) ReadRaw() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.file)
	if os.IsNotExist(err) {
		return []byte("notes:\n"), nil
	}
	return data, err
}

func (s *NoteStore) WriteRaw(data []byte) error {
	var config NoteConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	return s.save(config)
}

func (s *NoteStore) load() (NoteConfig, error) {
	data, err := os.ReadFile(s.file)
	if os.IsNotExist(err) {
		return NoteConfig{Notes: []Note{}}, nil
	}
	if err != nil {
		return NoteConfig{}, err
	}
	var config NoteConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return NoteConfig{}, err
	}
	if config.Notes == nil {
		config.Notes = []Note{}
	}
	return config, nil
}

func (s *NoteStore) save(config NoteConfig) error {
	ensureNoteIDs(&config)
	if config.Notes == nil {
		config.Notes = []Note{}
	}
	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}
	return os.WriteFile(s.file, data, 0644)
}

func ensureNoteIDs(config *NoteConfig) bool {
	changed := false
	seen := make(map[string]bool)
	now := time.Now().UTC()
	for i := range config.Notes {
		note := &config.Notes[i]
		if note.ID == "" || seen[note.ID] {
			note.ID = uuid.NewString()
			changed = true
		}
		seen[note.ID] = true
		color := normalizeNoteColor(note.Color)
		if color != note.Color {
			note.Color = color
			changed = true
		}
		if note.CreatedAt.IsZero() {
			note.CreatedAt = now
			changed = true
		}
		if note.UpdatedAt.IsZero() {
			note.UpdatedAt = note.CreatedAt
			changed = true
		}
	}
	return changed
}

func normalizeNoteColor(color string) string {
	return strings.TrimPrefix(strings.TrimSpace(color), "ctp-")
}

func (s *Server) handleNotes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		notes, err := s.notes.List()
		if err != nil {
			log.Printf("ERROR Failed to load notes: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, notes)
	case http.MethodPost:
		var input NoteInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}
		note, err := s.notes.Create(input)
		if err != nil {
			log.Printf("ERROR Failed to create note: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, note)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleNotesPath(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/notes/")
	switch path {
	case "export":
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		data, err := s.notes.ExportJSON()
		if err != nil {
			log.Printf("ERROR Failed to export notes: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	case "import":
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		data, mode, err := decodeNoteImport(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := s.notes.ImportJSON(data, mode); err != nil {
			log.Printf("ERROR Failed to import notes: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		if path == "" || strings.Contains(path, "/") {
			http.NotFound(w, r)
			return
		}
		s.handleNoteByID(w, r, path)
	}
}

func (s *Server) handleNoteByID(w http.ResponseWriter, r *http.Request, id string) {
	switch r.Method {
	case http.MethodPut:
		var input NoteInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}
		note, err := s.notes.Update(id, input)
		if errors.Is(err, ErrNoteNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("ERROR Failed to update note %s: %v", id, err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, note)
	case http.MethodDelete:
		err := s.notes.Delete(id)
		if errors.Is(err, ErrNoteNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("ERROR Failed to delete note %s: %v", id, err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func decodeNoteImport(r *http.Request) ([]byte, string, error) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, "", err
	}
	var envelope struct {
		Notes *[]Note `json:"notes"`
		Mode  string  `json:"mode"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, "", err
	}
	if envelope.Notes == nil {
		return nil, "", fmt.Errorf("notes field is required")
	}
	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = envelope.Mode
	}
	if mode == "" {
		mode = "merge"
	}
	if mode != "merge" && mode != "replace" {
		return nil, "", fmt.Errorf("invalid import mode %q", mode)
	}
	return data, mode, nil
}
