// services pack
package services

import (
	"time"

	"github/MalcomBeyersdorf/golang-assetsment/src/models"
	"github/MalcomBeyersdorf/golang-assetsment/src/repository"

	"github.com/google/uuid"
)

type CreateEventRequest struct {
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
}

type EventService interface {
	CreateEvent(req CreateEventRequest) (*models.Event, error)
	GetEvent(id uuid.UUID) (*models.Event, error)
	GetAllEvents() ([]*models.Event, error)
	UpdateEvent(id uuid.UUID, req CreateEventRequest) (*models.Event, error)
	DeleteEvent(id uuid.UUID) error
}

type eventService struct {
	repo repository.EventRepository
}

func NewEventService(repo repository.EventRepository) EventService {
	return &eventService{repo: repo}
}

func (s *eventService) CreateEvent(req CreateEventRequest) (*models.Event, error) {
	event := &models.Event{
		ID:          uuid.New(),
		Title:       req.Title,
		Description: req.Description,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		CreatedAt:   time.Now(),
	}

	if err := s.repo.Create(event); err != nil {
		return nil, err
	}

	return event, nil
}

func (s *eventService) GetEvent(id uuid.UUID) (*models.Event, error) {
	return s.repo.GetByID(id)
}

func (s *eventService) GetAllEvents() ([]*models.Event, error) {
	return s.repo.GetAll()
}

func (s *eventService) UpdateEvent(id uuid.UUID, req CreateEventRequest) (*models.Event, error) {
	event := &models.Event{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
	}

	if err := s.repo.Update(event); err != nil {
		return nil, err
	}

	return s.repo.GetByID(id)
}

func (s *eventService) DeleteEvent(id uuid.UUID) error {
	return s.repo.Delete(id)
}
