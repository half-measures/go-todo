package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
)

const storageFile = "todos.json"

// Todo represents a todo item
type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

var (
	todos  = []Todo{}
	nextID = 1
	mu     sync.Mutex
)

func main() {
	loadTodos()

	// API Endpoints
	http.HandleFunc("/api/todos", handleTodos)
	http.HandleFunc("/api/todos/", handleTodoByID)

	// Serve Static Files
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	port := ":8080"
	fmt.Printf("Server starting on http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

func loadTodos() {
	mu.Lock()
	defer mu.Unlock()

	data, err := os.ReadFile(storageFile)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		log.Printf("Error reading storage file: %v", err)
		return
	}

	if err := json.Unmarshal(data, &todos); err != nil {
		log.Printf("Error unmarshaling todos: %v", err)
		return
	}

	// Update nextID based on loaded todos
	for _, t := range todos {
		if t.ID >= nextID {
			nextID = t.ID + 1
		}
	}
}

func saveTodos() {
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		log.Printf("Error marshaling todos: %v", err)
		return
	}

	if err := os.WriteFile(storageFile, data, 0644); err != nil {
		log.Printf("Error writing storage file: %v", err)
	}
}

func handleTodos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(todos)

	case http.MethodPost:
		var todo Todo
		if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		mu.Lock()
		todo.ID = nextID
		nextID++
		todos = append(todos, todo)
		saveTodos()
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(todo)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleTodoByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/api/todos/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		mu.Lock()
		defer mu.Unlock()
		for i, t := range todos {
			if t.ID == id {
				todos[i].Completed = !todos[i].Completed
				saveTodos()
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(todos[i])
				return
			}
		}
		http.Error(w, "Todo not found", http.StatusNotFound)

	case http.MethodDelete:
		mu.Lock()
		defer mu.Unlock()
		for i, t := range todos {
			if t.ID == id {
				todos = append(todos[:i], todos[i+1:]...)
				saveTodos()
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		http.Error(w, "Todo not found", http.StatusNotFound)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
