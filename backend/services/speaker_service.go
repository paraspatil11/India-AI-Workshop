package services

import (
	"context"
	"fmt"

	"appdirect-ai-workshop/models"

	"google.golang.org/api/iterator"
)

const SpeakersCollection = "speakers"

func CreateSpeaker(ctx context.Context, speaker models.Speaker) (*models.Speaker, error) {
	docRef := FirestoreClient.Collection(SpeakersCollection).NewDoc()
	speaker.ID = docRef.ID

	_, err := docRef.Set(ctx, speaker)
	if err != nil {
		return nil, fmt.Errorf("error creating speaker: %w", err)
	}

	return &speaker, nil
}

func GetSpeaker(ctx context.Context, id string) (*models.Speaker, error) {
	doc, err := FirestoreClient.Collection(SpeakersCollection).Doc(id).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting speaker: %w", err)
	}

	var speaker models.Speaker
	if err := doc.DataTo(&speaker); err != nil {
		return nil, fmt.Errorf("error parsing speaker: %w", err)
	}

	speaker.ID = doc.Ref.ID
	return &speaker, nil
}

func GetAllSpeakers(ctx context.Context) ([]models.Speaker, error) {
	iter := FirestoreClient.Collection(SpeakersCollection).Documents(ctx)
	
	var speakers []models.Speaker
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading speakers: %w", err)
		}

		var speaker models.Speaker
		if err := doc.DataTo(&speaker); err != nil {
			continue
		}
		speaker.ID = doc.Ref.ID
		speakers = append(speakers, speaker)
	}

	return speakers, nil
}

func UpdateSpeaker(ctx context.Context, id string, speaker models.Speaker) (*models.Speaker, error) {
	speaker.ID = id
	_, err := FirestoreClient.Collection(SpeakersCollection).Doc(id).Set(ctx, speaker)
	if err != nil {
		return nil, fmt.Errorf("error updating speaker: %w", err)
	}

	return &speaker, nil
}

func DeleteSpeaker(ctx context.Context, id string) error {
	_, err := FirestoreClient.Collection(SpeakersCollection).Doc(id).Delete(ctx)
	if err != nil {
		return fmt.Errorf("error deleting speaker: %w", err)
	}
	return nil
}

