// main.go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	// Simple greeting response
	fmt.Fprint(w, "Привет, мир! Добро пожаловать в ваш Go сервер.")
}

// getTasksHandler returns all stored tasks as JSON.
func getTasksHandler(w http.ResponseWriter, r *http.Request) {
	var tasks []AlarmTask
	if err := DB.Find(&tasks).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

// createTaskHandler creates a new task from JSON payload.
func createTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task AlarmTask
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	task.ID = uuid.NewString()

	if err := DB.Create(&task).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

// updateTaskHandler обновляет существующую задачу по ID.
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}

	var task AlarmTask
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Найдём задачу в БД
	var existing AlarmTask
	if err := DB.First(&existing, "id = ?", id).Error; err != nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	// Обновим только те поля, которые пришли в запросе (не нулевые)
	if task.Quest != "" {
		existing.Quest = task.Quest
	}
	if task.Code != "" {
		existing.Code = task.Code
	}
	if len(task.ChoiceOptions) > 0 {
		existing.ChoiceOptions = task.ChoiceOptions
	}
	if task.RightAnswer != 0 {
		existing.RightAnswer = task.RightAnswer
	}
	if task.Language != "" {
		existing.Language = task.Language
	}
	if task.Complexity != 0 {
		existing.Complexity = task.Complexity
	}

	// Сохраним изменения
	if err := DB.Save(&existing).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(existing)
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if id == "" {
		http.Error(w, "ID is Required", http.StatusBadRequest)
		return
	}

	var task AlarmTask
	if err := DB.First(&task, "id = ?", id).Error; err != nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	if err := DB.Delete(&task).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// tasksHandler dispatches based on HTTP method.
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTasksHandler(w, r)
	case http.MethodPost:
		createTaskHandler(w, r)
	case http.MethodPut:
		// Ожидаем ID в URL: /tasks/abc123
		id := strings.TrimPrefix(r.URL.Path, "/tasks/")
		if id == "" || id == "/" {
			http.Error(w, "Task ID required in path: /tasks/{id}", http.StatusBadRequest)
			return
		}
		// Сохраняем ID в query-параметр для updateTaskHandler
		r.URL.RawQuery = "id=" + id
		updateTaskHandler(w, r)
	case http.MethodDelete:
		id := strings.TrimPrefix(r.URL.Path, "/tasks/")
		if id == "" || id == "/" {
			http.Error(w, "Task ID required in path: /tasks/{id}", http.StatusBadRequest)
			return
		}
		// Сохраняем ID в query-параметр для updateTaskHandler
		r.URL.RawQuery = "id=" + id
		deleteTaskHandler(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	// Initialize the SQLite database and run migrations
	initDB()

	// Register HTTP handlers
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/tasks/", tasksHandler)

	// Define the server address (localhost:8080)
	addr := "localhost:8080"
	log.Printf("Server is running at http://%s/\n", addr)
	// Start the HTTP server. log.Fatal will exit if ListenAndServe returns an error.
	log.Fatal(http.ListenAndServe(addr, nil))
}
