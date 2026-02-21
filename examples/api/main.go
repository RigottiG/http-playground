package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	_ "github.com/mattn/go-sqlite3"
)

type Person struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Age   int    `json:"age"`
	City  string `json:"city"`
}

type CreatePersonRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Age   int    `json:"age"`
	City  string `json:"city"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./people.db")
	if err != nil {
		slog.Error("Failed to open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	createTable()
	seedDatabase()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /api/people", listPeople)
	mux.HandleFunc("POST /api/people", createPerson)
	mux.HandleFunc("GET /api/people/{id}", getPerson)
	mux.HandleFunc("PUT /api/people/{id}", updatePerson)
	mux.HandleFunc("DELETE /api/people/{id}", deletePerson)

	server := &http.Server{
		Addr:    ":3000",
		Handler: corsMiddleware(mux),
	}

	slog.Info("Example API starting", "port", 3000)
	slog.Info("Endpoints available",
		"GET /api/people", "List all people",
		"GET /api/people/{id}", "Get person by ID",
		"POST /api/people", "Create new person",
		"PUT /api/people/{id}", "Update person",
		"DELETE /api/people/{id}", "Delete person",
	)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-stop
	slog.Info("Shutting down server gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server exited")
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS people (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		phone TEXT,
		age INTEGER,
		city TEXT
	);`
	_, err := db.Exec(query)
	if err != nil {
		slog.Error("Failed to create table", "error", err)
		os.Exit(1)
	}
}

func seedDatabase() {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM people").Scan(&count)
	if err != nil {
		slog.Error("Failed to count records", "error", err)
		os.Exit(1)
	}

	if count > 0 {
		slog.Info("Database already seeded", "records", count)
		return
	}

	slog.Info("Seeding database with fake data...")

	tx, err := db.Begin()
	if err != nil {
		slog.Error("Failed to begin transaction", "error", err)
		os.Exit(1)
	}

	stmt, err := tx.Prepare("INSERT INTO people (name, email, phone, age, city) VALUES (?, ?, ?, ?, ?)")
	if err != nil {
		slog.Error("Failed to prepare statement", "error", err)
		os.Exit(1)
	}
	defer stmt.Close()

	for i := 0; i < 50; i++ {
		_, err := stmt.Exec(
			gofakeit.Name(),
			gofakeit.Email(),
			gofakeit.Phone(),
			gofakeit.Number(18, 70),
			gofakeit.City(),
		)
		if err != nil {
			slog.Warn("Failed to insert record", "error", err)
		}
	}

	if err := tx.Commit(); err != nil {
		slog.Error("Failed to commit transaction", "error", err)
		os.Exit(1)
	}

	slog.Info("Database seeded", "records", 50)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func listPeople(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.Query("SELECT id, name, email, phone, age, city FROM people ORDER BY id")
	if err != nil {
		slog.Error("Failed to query people", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: err.Error()})
		return
	}
	defer rows.Close()

	var people []Person
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.ID, &p.Name, &p.Email, &p.Phone, &p.Age, &p.City); err != nil {
			slog.Error("Failed to scan person", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(APIResponse{Success: false, Error: err.Error()})
			return
		}
		people = append(people, p)
	}

	json.NewEncoder(w).Encode(APIResponse{Success: true, Data: people})
}

func getPerson(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: "Invalid ID"})
		return
	}

	var p Person
	err = db.QueryRow("SELECT id, name, email, phone, age, city FROM people WHERE id = ?", id).
		Scan(&p.ID, &p.Name, &p.Email, &p.Phone, &p.Age, &p.City)

	if err == sql.ErrNoRows {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: "Person not found"})
		return
	}
	if err != nil {
		slog.Error("Failed to get person", "error", err, "id", id)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: err.Error()})
		return
	}

	json.NewEncoder(w).Encode(APIResponse{Success: true, Data: p})
}

func createPerson(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req CreatePersonRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: "Invalid JSON"})
		return
	}

	if req.Name == "" || req.Email == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: "Name and email are required"})
		return
	}

	result, err := db.Exec(
		"INSERT INTO people (name, email, phone, age, city) VALUES (?, ?, ?, ?, ?)",
		req.Name, req.Email, req.Phone, req.Age, req.City,
	)
	if err != nil {
		slog.Error("Failed to create person", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	slog.Info("Person created", "id", id, "name", req.Name)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"id":      id,
			"message": "Person created successfully",
		},
	})
}

func updatePerson(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: "Invalid ID"})
		return
	}

	var req CreatePersonRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: "Invalid JSON"})
		return
	}

	result, err := db.Exec(
		"UPDATE people SET name = ?, email = ?, phone = ?, age = ?, city = ? WHERE id = ?",
		req.Name, req.Email, req.Phone, req.Age, req.City, id,
	)
	if err != nil {
		slog.Error("Failed to update person", "error", err, "id", id)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: "Person not found"})
		return
	}

	slog.Info("Person updated", "id", id)
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    map[string]string{"message": "Person updated successfully"},
	})
}

func deletePerson(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: "Invalid ID"})
		return
	}

	result, err := db.Exec("DELETE FROM people WHERE id = ?", id)
	if err != nil {
		slog.Error("Failed to delete person", "error", err, "id", id)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: "Person not found"})
		return
	}

	slog.Info("Person deleted", "id", id)
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    map[string]string{"message": "Person deleted successfully"},
	})
}

func init() {
	gofakeit.Seed(0)
}
