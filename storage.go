package main

import (
	"encoding/json"
	"log"
	"os"
	"strings"
)

func readTasksFromFile() []Task {
	data, err := os.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}
		}
		log.Fatalf("Error reading file: %v", err)
	}

	if len(strings.TrimSpace(string(data))) == 0 {
		return []Task{}
	}

	var taskList []Task

	if err := json.Unmarshal(data, &taskList); err != nil {
		log.Fatalf("Error parsing JSON: %v", err)
	}

	return taskList
}

func saveTasks(tasks []Task) {
	tasksToJson, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(fileName, tasksToJson, 0644); err != nil {
		log.Fatal(err)
	}
}
