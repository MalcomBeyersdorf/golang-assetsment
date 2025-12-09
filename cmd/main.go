package main

import (
	"database/sql"
	"log"
	"net/http"

	"github/MalcomBeyersdorf/golang-assetsment/src/handlers"
	"github/MalcomBeyersdorf/golang-assetsment/src/repository"
	"github/MalcomBeyersdorf/golang-assetsment/src/services"

	_ "github.com/lib/pq"
)

func main() {
	connStr := "host=localhost port=5432 user=postgres password=yourpassword dbname=events_db sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	repo := repository.NewEventRepository(db)
	service := services.NewEventService(repo)
	handler := handlers.NewEventHandler(service)

	// Setup routes
	http.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handler.CreateEvent(w, r)
		case http.MethodGet:
			handler.GetAllEvents(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/events/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetEvent(w, r)
		case http.MethodPut:
			handler.UpdateEvent(w, r)
		case http.MethodDelete:
			handler.DeleteEvent(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// SQL to create the table:
/*
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(100) NOT NULL,
    description TEXT,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_events_start_time ON events(start_time);
*/
