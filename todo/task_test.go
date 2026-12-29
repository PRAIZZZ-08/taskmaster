package todo

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	want := []Task{{ID: 1, Description: "Test Task"}}

	if err := SaveTasks(path, want); err != nil {
		t.Fatalf("SaveTasks: %v", err)
	}
	got, err := LoadTasks(path)
	if err != nil {
		t.Fatalf("LoadTasks: %v", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLoadMissingFileIsEmpty(t *testing.T) {
	got, err := LoadTasks(filepath.Join(t.TempDir(), "none.json"))
	if err != nil || len(got) != 0 {
		t.Errorf("got %v, %v; want empty list and no error", got, err)
	}
}

func TestLoadCorruptFileFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte("[{},]"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTasks(path); err == nil {
		t.Error("expected an error for a corrupt file")
	}
}

func TestNextID(t *testing.T) {
	tests := []struct {
		name  string
		tasks []Task
		want  int
	}{
		{"empty", nil, 1},
		{"sequential", []Task{{ID: 1}, {ID: 2}}, 3},
		{"after deleting the first", []Task{{ID: 2}}, 3},
		{"unordered", []Task{{ID: 7}, {ID: 3}}, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NextID(tt.tasks); got != tt.want {
				t.Errorf("NextID() = %d, want %d", got, tt.want)
			}
		})
	}
}
