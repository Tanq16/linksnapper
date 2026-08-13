package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNoteCreateAndList(t *testing.T) {
	tests := []struct {
		name        string
		input       NoteInput
		wantContent string
		wantColor   string
		wantPinned  bool
	}{
		{
			name:        "note with color and markdown content",
			input:       NoteInput{Content: "## Meeting Notes\n- Discuss roadmap", Color: "ctp-mauve", Pinned: true},
			wantContent: "## Meeting Notes\n- Discuss roadmap",
			wantColor:   "mauve",
			wantPinned:  true,
		},
		{
			name:        "task list note without color",
			input:       NoteInput{Content: "- [ ] Task 1\n- [x] Task 2", Color: ""},
			wantContent: "- [ ] Task 1\n- [x] Task 2",
			wantColor:   "",
			wantPinned:  false,
		},
		{
			name:        "empty content note",
			input:       NoteInput{Content: "", Color: "peach"},
			wantContent: "",
			wantColor:   "peach",
			wantPinned:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewNoteStore(t.TempDir())
			created, err := store.Create(tt.input)
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			if created.ID == "" {
				t.Fatalf("Create() returned empty ID")
			}
			if created.Content != tt.wantContent {
				t.Fatalf("Create() content = %q, want %q", created.Content, tt.wantContent)
			}
			if created.Color != tt.wantColor {
				t.Fatalf("Create() color = %q, want %q", created.Color, tt.wantColor)
			}
			if created.Pinned != tt.wantPinned {
				t.Fatalf("Create() pinned = %v, want %v", created.Pinned, tt.wantPinned)
			}
			if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
				t.Fatalf("Create() timestamps zero: created=%v, updated=%v", created.CreatedAt, created.UpdatedAt)
			}

			list, err := store.List()
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}
			if len(list) != 1 {
				t.Fatalf("List() len = %d, want 1", len(list))
			}
			if list[0].ID != created.ID {
				t.Fatalf("List()[0].ID = %q, want %q", list[0].ID, created.ID)
			}
		})
	}
}

func TestNoteUpdateAndDelete(t *testing.T) {
	store := NewNoteStore(t.TempDir())
	created, err := store.Create(NoteInput{Content: "- [ ] Initial task", Color: "mauve", Pinned: false})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	time.Sleep(10 * time.Millisecond)

	updated, err := store.Update(created.ID, NoteInput{
		Content: "- [x] Initial task\n- [ ] New task",
		Color:   "peach",
		Pinned:  true,
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Content != "- [x] Initial task\n- [ ] New task" {
		t.Fatalf("Update() content = %q", updated.Content)
	}
	if updated.Color != "peach" {
		t.Fatalf("Update() color = %q, want peach", updated.Color)
	}
	if !updated.Pinned {
		t.Fatalf("Update() pinned = false, want true")
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("Update() changed CreatedAt: was %v, now %v", created.CreatedAt, updated.CreatedAt)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) && !updated.UpdatedAt.Equal(created.UpdatedAt) {
		t.Fatalf("Update() UpdatedAt not refreshed: created=%v, updated=%v", created.UpdatedAt, updated.UpdatedAt)
	}

	_, err = store.Update("non-existent-id", NoteInput{Content: "Foo"})
	if err == nil {
		t.Fatalf("Update() on non-existent note expected error, got nil")
	}

	if err := store.Delete(created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	list, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("List() after delete len = %d, want 0", len(list))
	}

	if err := store.Delete("non-existent-id"); err == nil {
		t.Fatalf("Delete() on non-existent note expected error, got nil")
	}
}

func TestNoteImportAndExport(t *testing.T) {
	tests := []struct {
		name      string
		mode      string
		wantCount int
	}{
		{name: "merge mode", mode: "merge", wantCount: 2},
		{name: "replace mode", mode: "replace", wantCount: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewNoteStore(t.TempDir())
			existing, err := store.Create(NoteInput{Content: "Existing note content"})
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			imported := NoteConfig{
				Notes: []Note{
					{
						ID:        existing.ID,
						Content:   "Updated content",
						CreatedAt: time.Now().UTC(),
						UpdatedAt: time.Now().UTC(),
					},
				},
			}
			if tt.mode == "merge" {
				imported.Notes = append(imported.Notes, Note{
					ID:        "new-note-id",
					Content:   "New note content",
					CreatedAt: time.Now().UTC(),
					UpdatedAt: time.Now().UTC(),
				})
			}

			data, err := json.Marshal(imported)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}

			if err := store.ImportJSON(data, tt.mode); err != nil {
				t.Fatalf("ImportJSON() error = %v", err)
			}

			notes, err := store.List()
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}
			if len(notes) != tt.wantCount {
				t.Fatalf("Imported count = %d, want %d", len(notes), tt.wantCount)
			}

			exportedBytes, err := store.ExportJSON()
			if err != nil {
				t.Fatalf("ExportJSON() error = %v", err)
			}
			var exportedConfig NoteConfig
			if err := json.Unmarshal(exportedBytes, &exportedConfig); err != nil {
				t.Fatalf("Exported JSON unmarshal error = %v", err)
			}
			if len(exportedConfig.Notes) != tt.wantCount {
				t.Fatalf("Exported notes len = %d, want %d", len(exportedConfig.Notes), tt.wantCount)
			}
		})
	}
}

func TestNoteRawReadWrite(t *testing.T) {
	dataDir := t.TempDir()
	store := NewNoteStore(dataDir)

	raw, err := store.ReadRaw()
	if err != nil {
		t.Fatalf("ReadRaw() error = %v", err)
	}
	if string(raw) != "notes:\n" {
		t.Fatalf("ReadRaw() empty store = %q, want notes:\\n", string(raw))
	}

	validYAML := []byte("notes:\n  - content: Content 1\n    color: ctp-green\n")
	if err := store.WriteRaw(validYAML); err != nil {
		t.Fatalf("WriteRaw() error = %v", err)
	}

	notes, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(notes) != 1 || notes[0].Content != "Content 1" || notes[0].Color != "green" {
		t.Fatalf("List() after WriteRaw = %#v", notes)
	}
}

func TestNoteEnsureIDsAndColorMigration(t *testing.T) {
	dataDir := t.TempDir()
	file := filepath.Join(dataDir, "notes.yaml")
	input := []byte("notes:\n  - content: Migration Note\n    color: ctp-sapphire\n")
	if err := os.WriteFile(file, input, 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	store := NewNoteStore(dataDir)
	notes, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(notes) != 1 {
		t.Fatalf("List() len = %d, want 1", len(notes))
	}
	if notes[0].ID == "" {
		t.Fatal("List() did not assign ID to note without ID")
	}
	if notes[0].Color != "sapphire" {
		t.Fatalf("color = %q, want sapphire", notes[0].Color)
	}
}
