package handlers

import (
	"encoding/json"
	"net/http/httptest"
	"stability-test-task-api/models"
	"stability-test-task-api/store"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func setupApp() *fiber.App {
	app := fiber.New()
	app.Get("/tasks", GetTasks)
	return app
}

func TestGetTasks(t *testing.T) {
	app := setupApp()
	store.Tasks = []models.Task{} // Clear out tasks or setup

	resp, err := app.Test(httptest.NewRequest("GET", "/tasks", nil), -1)
	if err != nil {
		t.Fatalf("Failed to test GET /tasks: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Expected status OK, got %d", resp.StatusCode)
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	if result["success"] != true {
		t.Errorf("Expected success true, got %v", result["success"])
	}
}
