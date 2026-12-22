package models

import (
	"errors"
	"math"
	"strings"
	"time"
)

// Event represents an event stored in the PostgreSQL events table.
type Event struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id" example:"1"`
	Title       string    `gorm:"type:varchar(200);not null" json:"title" example:"AI Technology Conference"`
	Description string    `gorm:"type:text" json:"description" example:"A conference about Artificial Intelligence and emerging technologies"`
	Location    string    `gorm:"type:varchar(200);not null" json:"location" example:"Hyderabad"`
	EventDate   time.Time `gorm:"type:timestamptz;not null" json:"event_date" example:"2027-01-15T10:00:00Z"`
	Category    string    `gorm:"type:varchar(100);not null" json:"category" example:"Technology"`
	Capacity    int       `gorm:"not null;check:capacity > 0" json:"capacity" example:"200"`
	Price       float64   `gorm:"type:numeric(12,2);not null;default:0;check:price >= 0" json:"price" example:"499"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at" example:"2026-12-22T12:00:00Z"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at" example:"2026-12-22T12:00:00Z"`
}

// TableName explicitly defines the PostgreSQL table name.
func (Event) TableName() string {
	return "events"
}

// EventRequest represents the JSON payload for creating or updating an event.
type EventRequest struct {
	Title       string   `json:"title" example:"AI Technology Conference"`
	Description string   `json:"description" example:"A conference about Artificial Intelligence and emerging technologies"`
	Location    string   `json:"location" example:"Hyderabad"`
	EventDate   string   `json:"event_date" example:"2027-01-15T10:00:00Z"`
	Category    string   `json:"category" example:"Technology"`
	Capacity    *int     `json:"capacity" example:"200"`
	Price       *float64 `json:"price" example:"499"`
}

// ValidatedEventData contains sanitized and validated fields ready to persist.
type ValidatedEventData struct {
	Title       string
	Description string
	Location    string
	EventDate   time.Time
	Category    string
	Capacity    int
	Price       float64
}

// Validate checks all required fields and business constraints on EventRequest.
func (r *EventRequest) Validate() (ValidatedEventData, error) {
	title := strings.TrimSpace(r.Title)
	if title == "" {
		return ValidatedEventData{}, errors.New("title is required")
	}
	if len(title) > 200 {
		return ValidatedEventData{}, errors.New("title must not exceed 200 characters")
	}

	description := strings.TrimSpace(r.Description)

	location := strings.TrimSpace(r.Location)
	if location == "" {
		return ValidatedEventData{}, errors.New("location is required")
	}
	if len(location) > 200 {
		return ValidatedEventData{}, errors.New("location must not exceed 200 characters")
	}

	rawDate := strings.TrimSpace(r.EventDate)
	if rawDate == "" {
		return ValidatedEventData{}, errors.New("event_date is required")
	}
	parsedDate, err := time.Parse(time.RFC3339, rawDate)
	if err != nil {
		return ValidatedEventData{}, errors.New("invalid event_date format; use RFC 3339 / ISO 8601 format (e.g., 2027-01-15T10:00:00Z)")
	}

	category := strings.TrimSpace(r.Category)
	if category == "" {
		return ValidatedEventData{}, errors.New("category is required")
	}
	if len(category) > 100 {
		return ValidatedEventData{}, errors.New("category must not exceed 100 characters")
	}

	if r.Capacity == nil {
		return ValidatedEventData{}, errors.New("capacity is required")
	}
	if *r.Capacity <= 0 {
		return ValidatedEventData{}, errors.New("capacity must be greater than zero")
	}

	price := 0.0
	if r.Price != nil {
		if math.IsNaN(*r.Price) || math.IsInf(*r.Price, 0) {
			return ValidatedEventData{}, errors.New("price must be a valid number")
		}
		if *r.Price < 0 {
			return ValidatedEventData{}, errors.New("price must not be negative")
		}
		price = math.Round(*r.Price*100) / 100
	}

	return ValidatedEventData{
		Title:       title,
		Description: description,
		Location:    location,
		EventDate:   parsedDate.UTC(),
		Category:    category,
		Capacity:    *r.Capacity,
		Price:       price,
	}, nil
}

// SuccessResponse represents a generic successful API response.
type SuccessResponse struct {
	Success bool        `json:"success" example:"true"`
	Message string      `json:"message" example:"Operation completed successfully"`
	Data    interface{} `json:"data,omitempty"`
}

// EventResponse represents a successful API response containing a single event.
type EventResponse struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message" example:"Event created successfully"`
	Data    Event  `json:"data"`
}

// EventListResponse represents a successful API response containing a list of events.
type EventListResponse struct {
	Success bool    `json:"success" example:"true"`
	Message string  `json:"message" example:"Events retrieved successfully"`
	Data    []Event `json:"data"`
}

// ErrorResponse represents a consistent API error response.
type ErrorResponse struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message" example:"Event not found"`
}

// HealthData holds service and database health details.
type HealthData struct {
	Status    string `json:"status" example:"ok"`
	Database  string `json:"database" example:"connected"`
	Timestamp string `json:"timestamp" example:"2026-12-22T12:00:00Z"`
}

// HealthResponse represents the health check API response.
type HealthResponse struct {
	Success bool       `json:"success" example:"true"`
	Message string     `json:"message" example:"EventEase API is running"`
	Data    HealthData `json:"data"`
}

