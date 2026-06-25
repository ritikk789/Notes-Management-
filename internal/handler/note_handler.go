package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"notes-management-api/internal/middleware"
	"notes-management-api/internal/models"
	"notes-management-api/internal/repository"
	"notes-management-api/internal/service"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NoteHandler struct {
	notes *service.NoteService
}

func NewNoteHandler(notes *service.NoteService) *NoteHandler {
	return &NoteHandler{notes: notes}
}

// @Summary Create a note
// @Description Creates a note for the logged-in user.
// @Tags notes
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer JWT token"
// @Param request body models.NoteRequest true "Note request"
// @Success 201 {object} models.Note
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /notes [post]
func (h *NoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.NoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	note, err := h.notes.Create(r.Context(), userID, req)
	if errors.Is(err, service.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "title and content are required")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create note")
		return
	}
	writeJSON(w, http.StatusCreated, note)
}

// @Summary List notes
// @Description Lists notes belonging to the logged-in user. Supports page, limit, and search query parameters.
// @Tags notes
// @Security BearerAuth
// @Produce json
// @Param Authorization header string true "Bearer JWT token"
// @Param page query int false "Page number"
// @Param limit query int false "Page size"
// @Param search query string false "Search notes by title"
// @Success 200 {array} models.Note
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /notes [get]
func (h *NoteHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	page := parseInt64(r.URL.Query().Get("page"), 1)
	limit := parseInt64(r.URL.Query().Get("limit"), 20)
	search := r.URL.Query().Get("search")

	notes, err := h.notes.List(r.Context(), userID, page, limit, search)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list notes")
		return
	}
	writeJSON(w, http.StatusOK, notes)
}

// @Summary Get a note
// @Description Gets a single note by ID. Users can only access their own notes.
// @Tags notes
// @Security BearerAuth
// @Produce json
// @Param Authorization header string true "Bearer JWT token"
// @Param id path string true "Note ObjectID"
// @Success 200 {object} models.Note
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /notes/{id} [get]
func (h *NoteHandler) Get(w http.ResponseWriter, r *http.Request) {
	h.withIDAndUser(w, r, func(id primitive.ObjectID, userID primitive.ObjectID) {
		note, err := h.notes.GetForUser(r.Context(), id, userID)
		h.writeNoteResult(w, note, err)
	})
}

// @Summary Update a note
// @Description Updates a note belonging to the logged-in user.
// @Tags notes
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer JWT token"
// @Param id path string true "Note ObjectID"
// @Param request body models.NoteRequest true "Note request"
// @Success 200 {object} models.Note
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /notes/{id} [put]
func (h *NoteHandler) Update(w http.ResponseWriter, r *http.Request) {
	h.withIDAndUser(w, r, func(id primitive.ObjectID, userID primitive.ObjectID) {
		var req models.NoteRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		note, err := h.notes.Update(r.Context(), id, userID, req)
		h.writeNoteResult(w, note, err)
	})
}

// @Summary Delete a note
// @Description Soft deletes a note belonging to the logged-in user.
// @Tags notes
// @Security BearerAuth
// @Produce json
// @Param Authorization header string true "Bearer JWT token"
// @Param id path string true "Note ObjectID"
// @Success 204
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /notes/{id} [delete]
func (h *NoteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	h.withIDAndUser(w, r, func(id primitive.ObjectID, userID primitive.ObjectID) {
		err := h.notes.Delete(r.Context(), id, userID)
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "note not found")
			return
		}
		if errors.Is(err, service.ErrForbidden) {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not delete note")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func (h *NoteHandler) withIDAndUser(w http.ResponseWriter, r *http.Request, fn func(primitive.ObjectID, primitive.ObjectID)) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := primitive.ObjectIDFromHex(noteIDFromPath(r.URL.Path))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid note id")
		return
	}
	fn(id, userID)
}

func (h *NoteHandler) writeNoteResult(w http.ResponseWriter, note *models.Note, err error) {
	if errors.Is(err, service.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "title and content are required")
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	if errors.Is(err, service.ErrForbidden) {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not process note")
		return
	}
	writeJSON(w, http.StatusOK, note)
}

func noteIDFromPath(path string) string {
	return strings.TrimPrefix(path, "/notes/")
}

func parseInt64(value string, fallback int64) int64 {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}
