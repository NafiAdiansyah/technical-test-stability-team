package store

import (
	"stability-test-task-api/models"
	"testing"
)

func TestGetAllTasks(t *testing.T) {
	// Initialize some dummy data
	Tasks = []models.Task{
		{ID: 1, Title: "Test 1"},
		{ID: 2, Title: "Test 2"},
		{ID: 3, Title: "Test 3"},
	}

	tasks := GetAllTasks(1, 2)
	if len(tasks) != 2 {
		t.Errorf("Expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].ID != 1 {
		t.Errorf("Expected ID 1, got %d", tasks[0].ID)
	}

	tasks = GetAllTasks(2, 2)
	if len(tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(tasks))
	}
	if tasks[0].ID != 3 {
		t.Errorf("Expected ID 3, got %d", tasks[0].ID)
	}
}

func TestAddTask(t *testing.T) {
	initialLen := len(GetAllTasks(1, 100))
	AddTask(models.Task{Title: "New Task"})
	newLen := len(GetAllTasks(1, 100))

	if newLen != initialLen+1 {
		t.Errorf("Expected length %d, got %d", initialLen+1, newLen)
	}
}
