// Package repository ...
package repository

import (
	"database/sql"
	"time"

	"github/MalcomBeyersdorf/golang-assetsment/src/models"

	"github.com/google/uuid"
)

type EventRepository interface {
	Create(event *models.Event) error
	GetByID(id uuid.UUID) (*models.Event, error)
	GetAll() ([]*models.Event, error)
	Update(event *models.Event) error
	Delete(id uuid.UUID) error
}

type eventRepository struct {
	db *sql.DB
}

func NewEventRepository(db *sql.DB) EventRepository {
	return &eventRepository{db: db}
}

func (r *eventRepository) Create(e *models.Event) error {
	e.CreatedAt = time.Now()
	query := `
		INSERT INTO events (id, title, description, start_time, end_time, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`
	return r.db.QueryRow(query, e.ID, e.Title, e.Description, e.StartTime, e.EndTime, e.CreatedAt).
		Scan(&e.ID, &e.CreatedAt)
}

func (r *eventRepository) GetByID(id uuid.UUID) (*models.Event, error) {
	query := `
		SELECT id, title, description, start_time, end_time, created_at
		FROM events
		WHERE id = $1`

	e := &models.Event{}
	err := r.db.QueryRow(query, id).Scan(
		&e.ID,
		&e.Title,
		&e.Description,
		&e.StartTime,
		&e.EndTime,
		&e.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return e, nil
}

func (r *eventRepository) GetAll() ([]*models.Event, error) {
	query := `
		SELECT id, title, description, start_time, end_time, created_at
		FROM events
		ORDER BY start_time DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*models.Event
	for rows.Next() {
		e := &models.Event{}
		err := rows.Scan(
			&e.ID,
			&e.Title,
			&e.Description,
			&e.StartTime,
			&e.EndTime,
			&e.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	return events, rows.Err()
}

func (r *eventRepository) Update(e *models.Event) error {
	query := `
		UPDATE events
		SET title = $2, description = $3, start_time = $4, end_time = $5
		WHERE id = $1`

	_, err := r.db.Exec(query, e.ID, e.Title, e.Description, e.StartTime, e.EndTime)
	return err
}

func (r *eventRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM events WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
