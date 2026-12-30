package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/reza-keymasi/go-task-manager/internal/task"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== Go Task Manager ===")
	fmt.Println("Create a new task")
	fmt.Println()

	title := readInput(reader, "Title: ")
	description := readInput(reader, "Description: ")

	fmt.Println("\nSelect status: ")
	fmt.Println("1. todo")
	fmt.Println("2. in_progress")
	fmt.Println("3. completed")

	statusInput := readInput(reader, "Status: ")

	fmt.Println("\nSelect priority: ")
	fmt.Println("1. low")
	fmt.Println("3. medium")
	fmt.Println("2. high")

	priorityInput := readInput(reader, "Priority: ")

	newTask, err := task.NewTask(task.NewTaskInput{
		Title:       title,
		Description: description,
		Status:      task.TaskStatus(statusInput),
		Priority:    task.TaskPriority(priorityInput),
	})

	if err != nil {
		fmt.Println("\nError while creating task", err)
		return
	}

	fmt.Println("\nTask created successfully")
	printTask(newTask)
}
