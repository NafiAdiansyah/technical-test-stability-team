package store

import (
	"stability-test-task-api/models"
	"sync"
	"time"
)

var (
	mu     sync.RWMutex
	nextID int = 3
	Tasks      = []models.Task{
		{ID: 1, Title: "Learn Go", Done: false, CreatedAt: time.Now()},
		{ID: 2, Title: "Build API", Done: false, CreatedAt: time.Now()},
	}
)

func GetAllTasks(page, limit int) []models.Task {
	mu.RLock()
	defer mu.RUnlock()

	start := (page - 1) * limit
	if start > len(Tasks) {
		return []models.Task{}
	}

	end := start + limit
	if end > len(Tasks) {
		end = len(Tasks)
	}

	result := make([]models.Task, end-start)
	copy(result, Tasks[start:end])
	return result
}

func GetTaskByID(id int) *models.Task {
	mu.RLock()
	defer mu.RUnlock()
	for i := range Tasks {
		if Tasks[i].ID == id {
			task := Tasks[i]
			return &task
		}
	}
	return nil
}

func NextID() int {
	mu.Lock()
	defer mu.Unlock()
	nextID++
	return nextID
}

func AddTask(task models.Task) {
	mu.Lock()
	defer mu.Unlock()
	Tasks = append(Tasks, task)
}

func DeleteTask(id int) bool {
	mu.Lock()
	defer mu.Unlock()
	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return true
		}
	}
	return false
}

func UpdateTask(id int, updated models.UpdateTask) bool {
	mu.Lock()
	defer mu.Unlock()
	for i := range Tasks {
		if Tasks[i].ID == id {
			if updated.Title != nil {
				Tasks[i].Title = *updated.Title
			}
			if updated.Description != nil {
				Tasks[i].Description = *updated.Description
			}
			if updated.Done != nil {
				Tasks[i].Done = *updated.Done
			}
			Tasks[i].UpdatedAt = time.Now()
			return true
		}
	}
	return false
}
