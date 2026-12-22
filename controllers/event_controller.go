package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"eventease/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// EventController handles HTTP requests for event resources and service health.
type EventController struct {
	DB *gorm.DB
}

// NewEventController constructs a new EventController with the provided GORM DB handle.
func NewEventController(db *gorm.DB) *EventController {
	return &EventController{DB: db}
}

func respondSuccess(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, models.SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, models.ErrorResponse{
		Success: false,
		Message: message,
	})
}

func parseEventID(idParam string) (uint, error) {
	trimmed := strings.TrimSpace(idParam)
	if trimmed == "" {
		return 0, errors.New("invalid event ID")
	}
	parsed, err := strconv.ParseUint(trimmed, 10, 64)
	if err != nil || parsed == 0 {
		return 0, errors.New("invalid event ID; must be a positive integer")
	}
	return uint(parsed), nil
}

func formatBindError(err error) string {
	if errors.Is(err, io.EOF) {
		return "request body cannot be empty"
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return fmt.Sprintf("invalid JSON syntax near byte offset %d", syntaxErr.Offset)
	}

	var unmarshalTypeErr *json.UnmarshalTypeError
	if errors.As(err, &unmarshalTypeErr) {
		return fmt.Sprintf("invalid value type for field '%s'", unmarshalTypeErr.Field)
	}

	return "invalid JSON request body"
}

func (ctrl *EventController) hasDuplicateEvent(title, location string, eventDate time.Time, excludeID uint) (bool, error) {
	query := ctrl.DB.Model(&models.Event{}).
		Where("LOWER(title) = LOWER(?) AND LOWER(location) = LOWER(?) AND event_date = ?", title, location, eventDate)

	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// HealthCheck godoc
// @Summary      Health Check
// @Description  Check whether the EventEase API and PostgreSQL database connection are healthy.
// @Tags         Health
// @Produce      json
// @Success      200  {object}  models.HealthResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /health [get]
func (ctrl *EventController) HealthCheck(c *gin.Context) {
	if ctrl.DB == nil {
		respondError(c, http.StatusInternalServerError, "Database connection is not initialized")
		return
	}

	sqlDB, err := ctrl.DB.DB()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to retrieve database handle")
		return
	}

	if err := sqlDB.Ping(); err != nil {
		respondError(c, http.StatusInternalServerError, "Database connection is unavailable")
		return
	}

	respondSuccess(c, http.StatusOK, "EventEase API is running", models.HealthData{
		Status:    "ok",
		Database:  "connected",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// CreateEvent godoc
// @Summary      Create Event
// @Description  Create a new event record in PostgreSQL.
// @Tags         Events
// @Accept       json
// @Produce      json
// @Param        event  body      models.EventRequest  true  "Event payload"
// @Success      201    {object}  models.EventResponse
// @Failure      400    {object}  models.ErrorResponse
// @Failure      409    {object}  models.ErrorResponse
// @Failure      500    {object}  models.ErrorResponse
// @Router       /api/events [post]
func (ctrl *EventController) CreateEvent(c *gin.Context) {
	var req models.EventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, formatBindError(err))
		return
	}

	validated, err := req.Validate()
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	duplicate, err := ctrl.hasDuplicateEvent(validated.Title, validated.Location, validated.EventDate, 0)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to validate event uniqueness")
		return
	}
	if duplicate {
		respondError(c, http.StatusConflict, "An event with the same title, location, and event_date already exists")
		return
	}

	event := models.Event{
		Title:       validated.Title,
		Description: validated.Description,
		Location:    validated.Location,
		EventDate:   validated.EventDate,
		Category:    validated.Category,
		Capacity:    validated.Capacity,
		Price:       validated.Price,
	}

	if err := ctrl.DB.Create(&event).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to create event")
		return
	}

	respondSuccess(c, http.StatusCreated, "Event created successfully", event)
}

// GetAllEvents godoc
// @Summary      Get All Events
// @Description  Retrieve all events stored in PostgreSQL ordered by event date and ID.
// @Tags         Events
// @Produce      json
// @Success      200  {object}  models.EventListResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /api/events [get]
func (ctrl *EventController) GetAllEvents(c *gin.Context) {
	events := make([]models.Event, 0)
	if err := ctrl.DB.Order("event_date ASC, id ASC").Find(&events).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to retrieve events")
		return
	}

	respondSuccess(c, http.StatusOK, "Events retrieved successfully", events)
}

// GetEventByID godoc
// @Summary      Get Event By ID
// @Description  Retrieve a single event by its numeric ID.
// @Tags         Events
// @Produce      json
// @Param        id   path      int  true  "Event ID"
// @Success      200  {object}  models.EventResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /api/events/{id} [get]
func (ctrl *EventController) GetEventByID(c *gin.Context) {
	id, err := parseEventID(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	var event models.Event
	if err := ctrl.DB.First(&event, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Event not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to retrieve event")
		return
	}

	respondSuccess(c, http.StatusOK, "Event retrieved successfully", event)
}

// UpdateEvent godoc
// @Summary      Update Event
// @Description  Update an existing event by its numeric ID.
// @Tags         Events
// @Accept       json
// @Produce      json
// @Param        id     path      int                  true  "Event ID"
// @Param        event  body      models.EventRequest  true  "Updated event payload"
// @Success      200    {object}  models.EventResponse
// @Failure      400    {object}  models.ErrorResponse
// @Failure      404    {object}  models.ErrorResponse
// @Failure      409    {object}  models.ErrorResponse
// @Failure      500    {object}  models.ErrorResponse
// @Router       /api/events/{id} [put]
func (ctrl *EventController) UpdateEvent(c *gin.Context) {
	id, err := parseEventID(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	var event models.Event
	if err := ctrl.DB.First(&event, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Event not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to retrieve event")
		return
	}

	var req models.EventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, formatBindError(err))
		return
	}

	validated, err := req.Validate()
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	duplicate, err := ctrl.hasDuplicateEvent(validated.Title, validated.Location, validated.EventDate, id)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to validate event uniqueness")
		return
	}
	if duplicate {
		respondError(c, http.StatusConflict, "Another event with the same title, location, and event_date already exists")
		return
	}

	event.Title = validated.Title
	event.Description = validated.Description
	event.Location = validated.Location
	event.EventDate = validated.EventDate
	event.Category = validated.Category
	event.Capacity = validated.Capacity
	event.Price = validated.Price

	if err := ctrl.DB.Save(&event).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update event")
		return
	}

	respondSuccess(c, http.StatusOK, "Event updated successfully", event)
}

// DeleteEvent godoc
// @Summary      Delete Event
// @Description  Delete an event by its numeric ID.
// @Tags         Events
// @Produce      json
// @Param        id   path      int  true  "Event ID"
// @Success      200  {object}  models.SuccessResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /api/events/{id} [delete]
func (ctrl *EventController) DeleteEvent(c *gin.Context) {
	id, err := parseEventID(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	result := ctrl.DB.Delete(&models.Event{}, id)
	if result.Error != nil {
		respondError(c, http.StatusInternalServerError, "Failed to delete event")
		return
	}
	if result.RowsAffected == 0 {
		respondError(c, http.StatusNotFound, "Event not found")
		return
	}

	respondSuccess(c, http.StatusOK, "Event deleted successfully", gin.H{
		"deleted_id": id,
	})
}

