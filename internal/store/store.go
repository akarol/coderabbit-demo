package store

import (
	"encoding/json"
	"os"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

// BUG: Hardcoded path — does not respect user home directory or config
const dataFile = "./tasks.json"

func Load() ([]Task, error) {
	data, err := os.ReadFile(dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, err
	}

	var tasks []Task
	// BUG: error from Unmarshal is silently ignored
	json.Unmarshal(data, &tasks)
	return tasks, nil
}

func Save(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	f, err := os.Create(dataFile)
	if err != nil {
		return err
	}
	// BUG: defer close is present but write errors are not checked;
	// also f.Close() error is discarded
	defer f.Close()

	f.Write(data)
	return nil
}

// NextID returns the next available task ID.
// BUG: if tasks have been deleted, IDs can collide
// (e.g. 3 tasks exist with IDs 1,2,3 → delete 3 → add new → ID is 3 again)
func NextID(tasks []Task) int {
	return len(tasks) + 1
}
