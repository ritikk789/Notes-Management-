package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"notes-management-api/internal/models"
	"notes-management-api/internal/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ErrForbidden = errors.New("forbidden")

type NoteService struct {
	notes repository.NoteRepository
}

func NewNoteService(notes repository.NoteRepository) *NoteService {
	return &NoteService{notes: notes}
}

func (s *NoteService) Create(ctx context.Context, userID primitive.ObjectID, req models.NoteRequest) (*models.Note, error) {
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	if req.Title == "" || req.Content == "" {
		return nil, ErrInvalidInput
	}

	now := time.Now().UTC()
	note := &models.Note{
		Title:     req.Title,
		Content:   req.Content,
		UserID:    userID,
		IsDeleted: false,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.notes.Create(ctx, note); err != nil {
		return nil, err
	}
	return note, nil
}

func (s *NoteService) List(ctx context.Context, userID primitive.ObjectID, page int64, limit int64, search string) ([]models.Note, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return s.notes.ListByUser(ctx, userID, repository.NoteFilter{
		Page:   page,
		Limit:  limit,
		Search: strings.TrimSpace(search),
	})
}

func (s *NoteService) GetForUser(ctx context.Context, id primitive.ObjectID, userID primitive.ObjectID) (*models.Note, error) {
	note, err := s.notes.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if note.UserID != userID {
		return nil, ErrForbidden
	}
	return note, nil
}

func (s *NoteService) GetInternal(ctx context.Context, id primitive.ObjectID) (*models.Note, error) {
	return s.notes.FindByID(ctx, id)
}

func (s *NoteService) ListInternal(ctx context.Context, userID primitive.ObjectID) ([]models.Note, error) {
	return s.notes.ListByUser(ctx, userID, repository.NoteFilter{Page: 1, Limit: 100})
}

func (s *NoteService) Update(ctx context.Context, id primitive.ObjectID, userID primitive.ObjectID, req models.NoteRequest) (*models.Note, error) {
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	if req.Title == "" || req.Content == "" {
		return nil, ErrInvalidInput
	}

	_, err := s.GetForUser(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	return s.notes.UpdateForUser(ctx, id, userID, req.Title, req.Content)
}

func (s *NoteService) Delete(ctx context.Context, id primitive.ObjectID, userID primitive.ObjectID) error {
	_, err := s.GetForUser(ctx, id, userID)
	if err != nil {
		return err
	}
	return s.notes.SoftDeleteForUser(ctx, id, userID)
}
