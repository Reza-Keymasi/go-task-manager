package task

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusCompleted  TaskStatus = "completed"
)

type TaskPriority string

const (
	PriorityLow    TaskPriority = "low"
	PriorityMedium TaskPriority = "medium"
	PriorityHigh   TaskPriority = "high"
)

type Task struct {
	ID          int64
	Title       string
	Description string
	Status      TaskStatus
	Priority    TaskPriority
	DueDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type NewTaskInput struct {
	Title       string
	Description string
	Status      TaskStatus
	Priority    TaskPriority
}

func NewTask(input NewTaskInput) (Task, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return Task{}, errors.New("task title cannot be empty")
	}

	if !isValidStatus(input.Status) {
		return Task{}, errors.New("invalid task status")
	}

	if !isValidPriority(input.Priority) {
		return Task{}, errors.New("invalid task priority")
	}

	now := time.Now()

	return Task{
		Title:       input.Title,
		Description: input.Description,
		Status:      input.Status,
		Priority:    input.Priority,
		DueDate:     nil,
		UpdatedAt:   now,
		CreatedAt:   now,
	}, nil
}

func isValidStatus(status TaskStatus) bool {
	switch status {
	case StatusTodo, StatusInProgress, StatusCompleted:
		return true
	default:
		return false
	}
}

func isValidPriority(priority TaskPriority) bool {
	switch priority {
	case PriorityLow, PriorityMedium, PriorityHigh:
		return true
	default:
		return false
	}
}

func getUserInput(infoText string) (string, error) {
	var userInput string
	fmt.Print(infoText)
	fmt.Scan(&userInput)

	if userInput == "" {
		return "", errors.New("invalid user input")
	}

	return userInput, nil
}
