package services

import (
	"context"
	"fmt"

	"appdirect-ai-workshop/models"

	"google.golang.org/api/iterator"
)

const SessionsCollection = "sessions"

func CreateSession(ctx context.Context, session models.Session) (*models.Session, error) {
	docRef := FirestoreClient.Collection(SessionsCollection).NewDoc()
	session.ID = docRef.ID

	_, err := docRef.Set(ctx, session)
	if err != nil {
		return nil, fmt.Errorf("error creating session: %w", err)
	}

	return &session, nil
}

func GetSession(ctx context.Context, id string) (*models.Session, error) {
	doc, err := FirestoreClient.Collection(SessionsCollection).Doc(id).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting session: %w", err)
	}

	var session models.Session
	if err := doc.DataTo(&session); err != nil {
		return nil, fmt.Errorf("error parsing session: %w", err)
	}

	session.ID = doc.Ref.ID
	return &session, nil
}

func GetAllSessions(ctx context.Context) ([]models.Session, error) {
	iter := FirestoreClient.Collection(SessionsCollection).Documents(ctx)

	var sessions []models.Session
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading sessions: %w", err)
		}

		var session models.Session
		if err := doc.DataTo(&session); err != nil {
			continue
		}
		session.ID = doc.Ref.ID
		sessions = append(sessions, session)
	}

	return sessions, nil
}

func UpdateSession(ctx context.Context, id string, session models.Session) (*models.Session, error) {
	session.ID = id
	_, err := FirestoreClient.Collection(SessionsCollection).Doc(id).Set(ctx, session)
	if err != nil {
		return nil, fmt.Errorf("error updating session: %w", err)
	}

	return &session, nil
}

func DeleteSession(ctx context.Context, id string) error {
	_, err := FirestoreClient.Collection(SessionsCollection).Doc(id).Delete(ctx)
	if err != nil {
		return fmt.Errorf("error deleting session: %w", err)
	}
	return nil
}
