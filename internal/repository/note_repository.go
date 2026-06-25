package repository

import (
	"context"
	"errors"
	"time"

	"notes-management-api/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type NoteFilter struct {
	Page   int64
	Limit  int64
	Search string
}

type NoteRepository interface {
	Create(ctx context.Context, note *models.Note) error
	ListByUser(ctx context.Context, userID primitive.ObjectID, filter NoteFilter) ([]models.Note, error)
	FindByID(ctx context.Context, id primitive.ObjectID) (*models.Note, error)
	FindByIDForUser(ctx context.Context, id primitive.ObjectID, userID primitive.ObjectID) (*models.Note, error)
	UpdateForUser(ctx context.Context, id primitive.ObjectID, userID primitive.ObjectID, title string, content string) (*models.Note, error)
	SoftDeleteForUser(ctx context.Context, id primitive.ObjectID, userID primitive.ObjectID) error
}

type MongoNoteRepository struct {
	collection *mongo.Collection
}

func NewNoteRepository(db *mongo.Database) NoteRepository {
	return &MongoNoteRepository{collection: db.Collection("notes")}
}

func (r *MongoNoteRepository) Create(ctx context.Context, note *models.Note) error {
	result, err := r.collection.InsertOne(ctx, note)
	if err != nil {
		return err
	}
	note.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *MongoNoteRepository) ListByUser(ctx context.Context, userID primitive.ObjectID, filter NoteFilter) ([]models.Note, error) {
	query := bson.M{"userId": userID, "isDeleted": false}
	if filter.Search != "" {
		query["title"] = bson.M{"$regex": filter.Search, "$options": "i"}
	}

	findOptions := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}})
	if filter.Limit > 0 {
		findOptions.SetLimit(filter.Limit)
		if filter.Page > 1 {
			findOptions.SetSkip((filter.Page - 1) * filter.Limit)
		}
	}

	cursor, err := r.collection.Find(ctx, query, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var notes []models.Note
	if err := cursor.All(ctx, &notes); err != nil {
		return nil, err
	}
	return notes, nil
}

func (r *MongoNoteRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.Note, error) {
	var note models.Note
	err := r.collection.FindOne(ctx, bson.M{"_id": id, "isDeleted": false}).Decode(&note)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &note, nil
}

func (r *MongoNoteRepository) FindByIDForUser(ctx context.Context, id primitive.ObjectID, userID primitive.ObjectID) (*models.Note, error) {
	var note models.Note
	err := r.collection.FindOne(ctx, bson.M{"_id": id, "userId": userID, "isDeleted": false}).Decode(&note)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &note, nil
}

func (r *MongoNoteRepository) UpdateForUser(ctx context.Context, id primitive.ObjectID, userID primitive.ObjectID, title string, content string) (*models.Note, error) {
	update := bson.M{
		"$set": bson.M{
			"title":     title,
			"content":   content,
			"updatedAt": time.Now().UTC(),
		},
	}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var note models.Note
	err := r.collection.FindOneAndUpdate(ctx, bson.M{"_id": id, "userId": userID, "isDeleted": false}, update, opts).Decode(&note)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &note, nil
}

func (r *MongoNoteRepository) SoftDeleteForUser(ctx context.Context, id primitive.ObjectID, userID primitive.ObjectID) error {
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": id, "userId": userID, "isDeleted": false}, bson.M{
		"$set": bson.M{"isDeleted": true, "updatedAt": time.Now().UTC()},
	})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}
