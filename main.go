package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Status string

const (
	Todo       Status = "todo"
	InProgress Status = "in-progress"
	Done       Status = "done"
)

func (s Status) IsValid() bool {
	switch s {
	case Todo, InProgress, Done:
		return true
	default:
		return false
	}
}

type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Status      Status `json:"status"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

const fileName = "task-list.json"

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Choose command:")

	if scanner.Scan() {
		command := strings.TrimSpace(scanner.Text())
		switch command {
		case "add":
			add(scanner)
		case "list":
			listTasks()
		case "list todo":
			filterTasksByStatus(Todo)
		case "list done":
			filterTasksByStatus(Done)
		case "list in-progress":
			filterTasksByStatus(InProgress)
		case "update desc":
			update(scanner, "description")
		case "delete":
			deleteTask(scanner)
		case "update status":
			update(scanner, "status")
		default:
			log.Fatal("ERROR UNKNOWN COMMAND!")
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading input: ", err)
	}

}

func listTasks() {
	printTasks(readTasksFromFile())
}

func filterTasksByStatus(status Status) {
	tasks := readTasksFromFile()

	filteredTasks := slices.DeleteFunc(tasks, func(t Task) bool {
		return t.Status != status
	})

	printTasks(filteredTasks)
}

func add(scanner *bufio.Scanner) {
	var tasks = readTasksFromFile()

	fmt.Println("Add task description:")

	if scanner.Scan() {
		maxID := 0

		for _, t := range tasks {
			if t.ID > maxID {
				maxID = t.ID
			}
		}

		newTaskDesc := strings.TrimSpace(scanner.Text())
		taskCreateAndUpdateTime := dateTimeFormatter(time.Now())

		if newTaskDesc != "" {
			newTask := Task{
				ID:          maxID + 1,
				Description: newTaskDesc,
				Status:      Todo,
				CreatedAt:   taskCreateAndUpdateTime,
				UpdatedAt:   taskCreateAndUpdateTime,
			}
			tasks = append(tasks, newTask)

			saveTasks(tasks)
			fmt.Println("New task added:\n", formatTask(newTask))
		} else {
			log.Fatal("Enter description please!")
		}

	}

	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading description: ", err)
	}
}

func deleteTask(scanner *bufio.Scanner) {
	var tasks = readTasksFromFile()
	if len(tasks) == 0 {
		fmt.Println("No tasks")
		return
	}
	printTasks(tasks)
	fmt.Println("Enter task ID to delete:")

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			log.Fatal("Error reading task ID: ", err)
		}
		return
	}

	trimmedTaskID := strings.TrimSpace(scanner.Text())
	intTaskID, err := strconv.Atoi(trimmedTaskID)
	if err != nil {
		log.Fatal("Invalid integer: ", err)
	}

	initialLen := len(tasks)

	tasks = slices.DeleteFunc(tasks, func(t Task) bool {
		return t.ID == intTaskID
	})

	if len(tasks) < initialLen {
		saveTasks(tasks)

		fmt.Println("Remaining tasks:")
		printTasks(tasks)

	} else {
		fmt.Println("No task found with ID:", intTaskID)
	}
}

func update(scanner *bufio.Scanner, key string) {
	uppercaseKey := strings.ToUpper(key)
	var tasks = readTasksFromFile()
	if len(tasks) == 0 {
		fmt.Println("No tasks")
		return
	}
	fmt.Println("Choose task:")
	printTasks(tasks)

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			log.Fatal("Error reading task ID: ", err)
		}
		return
	}

	trimmedTaskID := strings.TrimSpace(scanner.Text())
	intTaskID, err := strconv.Atoi(trimmedTaskID)
	if err != nil {
		log.Fatal("Invalid integer: ", err)
	}

	taskIndex := slices.IndexFunc(tasks, func(t Task) bool {
		return t.ID == intTaskID
	})

	if taskIndex == -1 {
		log.Fatal("ID is not found")
	}

	fmt.Println("Selected task:\n", formatTask(tasks[taskIndex]))

	fmt.Println("Enter new value:")
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			log.Fatal("Error reading value: ", err)
		}
		return
	}
	scannerValue := strings.TrimSpace(scanner.Text())
	if scannerValue == "" {
		log.Fatal(uppercaseKey, " can not be empty!")
	}
	switch key {
	case "description":
		tasks[taskIndex].Description = scannerValue
	case "status":
		status := Status(strings.ToLower(scannerValue))
		if !status.IsValid() {
			log.Fatal("Invalid type, please choose valid type: todo, in-progress, done")
		}
		tasks[taskIndex].Status = status
	default:
		log.Fatal("Unsupported key!")
	}
	tasks[taskIndex].UpdatedAt = dateTimeFormatter(time.Now())

	saveTasks(tasks)

	fmt.Println(uppercaseKey, "Operation succeeded!")

}
