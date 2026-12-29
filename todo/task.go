package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Task is a single to do item.
type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	IsDone      bool   `json:"is_done"`
}

// NextID returns an ID greater than every ID in tasks, so deleting a task
// never causes a later one to reuse an existing ID.
func NextID(tasks []Task) int {
	highest := 0
	for _, t := range tasks {
		highest = max(highest, t.ID)
	}
	return highest + 1
}

// SaveTasks writes tasks to filename as JSON. It writes a temporary file and
// renames it over the target, so an interrupted save cannot truncate the list.
func SaveTasks(filename string, tasks []Task) (err error) {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal tasks: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(filename), ".tasks-*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	_, writeErr := tmp.Write(data)
	chmodErr := tmp.Chmod(0o644)
	if err := errors.Join(writeErr, chmodErr, tmp.Close()); err != nil {
		return fmt.Errorf("write tasks: %w", err)
	}
	if err := os.Rename(tmp.Name(), filename); err != nil {
		return fmt.Errorf("replace %s: %w", filename, err)
	}
	return nil
}

// LoadTasks reads tasks from filename. A missing file is an empty list. Any
// other failure is returned so the caller does not overwrite the file.
func LoadTasks(filename string) ([]Task, error) {
	data, err := os.ReadFile(filename)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read tasks: %w", err)
	}
	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("parse %s: %w", filename, err)
	}
	return tasks, nil
}
