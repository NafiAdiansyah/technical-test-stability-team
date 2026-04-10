package handlers

import (
	"strconv"
	"time"

	"stability-test-task-api/models"
	"stability-test-task-api/store"
	"stability-test-task-api/utils"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}

	tasks := store.GetAllTasks(page, limit)
	return utils.Success(c, fiber.StatusOK, tasks)
}

func GetTask(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "invalid ID format, must be a number")
	}

	task := store.GetTaskByID(id)
	if task == nil {
		return utils.Error(c, fiber.StatusNotFound, "task not found")
	}

	return utils.Success(c, fiber.StatusOK, task)
}

func CreateTask(c *fiber.Ctx) error {
	var task models.Task

	if err := c.BodyParser(&task); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	if task.Title == "" {
		return utils.Error(c, fiber.StatusBadRequest, "title is required")
	}
	if len(task.Title) > 100 {
		return utils.Error(c, fiber.StatusBadRequest, "title must not exceed 100 characters")
	}

	task.ID = store.NextID()
	task.CreatedAt = time.Now()
	store.AddTask(task)

	return utils.Success(c, fiber.StatusCreated, task)
}

func UpdateTask(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid ID format")
	}

	var updated models.UpdateTask
	if err := c.BodyParser(&updated); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid Request Body")
	}

	if updated.Title != nil {
		if *updated.Title == "" {
			return utils.Error(c, fiber.StatusBadRequest, "title cannot be empty")
		}
		if len(*updated.Title) > 100 {
			return utils.Error(c, fiber.StatusBadRequest, "title must not exceed 100 characters")
		}
	}

	ok := store.UpdateTask(id, updated)
	if !ok {
		return utils.Error(c, fiber.StatusNotFound, "task not found")
	}

	return utils.Success(c, fiber.StatusOK, fiber.Map{"message": "task updated"})
}

func DeleteTask(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid ID format")
	}

	deleted := store.DeleteTask(id)
	if !deleted {
		return utils.Error(c, fiber.StatusNotFound, "task not found")
	}

	return utils.Success(c, fiber.StatusOK, fiber.Map{"message": "task deleted success"})
}
