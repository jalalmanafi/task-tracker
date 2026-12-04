package main

import (
	"fmt"
	"time"
)

func dateTimeFormatter(input time.Time) string {

	formatted := input.Format("02.01.2006 15:04")
	return formatted
}

func formatTask(task Task) string {
	return fmt.Sprintf("%d | %s | %s | %s | %s", task.ID, task.Description, task.Status, task.CreatedAt, task.UpdatedAt)
}

func printTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("No tasks")
	} else {
		for _, t := range tasks {
			fmt.Println(formatTask(t))
		}
	}

}
