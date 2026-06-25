package grpcserver

import (
	"context"
	"errors"

	"notes-management-api/internal/models"
	"notes-management-api/internal/repository"
	"notes-management-api/internal/service"
	"notes-management-api/proto/notespb"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type NoteServer struct {
	notespb.UnimplementedNoteServiceServer
	notes *service.NoteService
}

func NewNoteServer(notes *service.NoteService) *NoteServer {
	return &NoteServer{notes: notes}
}

func (s *NoteServer) GetNote(ctx context.Context, req *notespb.GetNoteRequest) (*notespb.NoteResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid note id")
	}

	note, err := s.notes.GetInternal(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "note not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "could not get note")
	}
	return noteToProto(note), nil
}

func (s *NoteServer) ListNotes(ctx context.Context, req *notespb.ListNotesRequest) (*notespb.ListNotesResponse, error) {
	userID, err := primitive.ObjectIDFromHex(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	notes, err := s.notes.ListInternal(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not list notes")
	}

	resp := &notespb.ListNotesResponse{Notes: make([]*notespb.NoteResponse, 0, len(notes))}
	for i := range notes {
		resp.Notes = append(resp.Notes, noteToProto(&notes[i]))
	}
	return resp, nil
}

func noteToProto(note *models.Note) *notespb.NoteResponse {
	return &notespb.NoteResponse{
		Id:      note.ID.Hex(),
		Title:   note.Title,
		Content: note.Content,
		UserId:  note.UserID.Hex(),
	}
}
