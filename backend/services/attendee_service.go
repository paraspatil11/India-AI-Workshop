package services

import (
	"context"
	"fmt"
	"time"

	"appdirect-ai-workshop/config"
	"appdirect-ai-workshop/models"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

const AttendeesCollection = "attendees"

func RegisterAttendee(ctx context.Context, req models.RegistrationRequest) (*models.Attendee, error) {
	// Check if email already exists
	existing, err := GetAttendeeByEmail(ctx, req.Email)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("email already registered")
	}

	attendee := models.Attendee{
		Name:         req.Name,
		Email:        req.Email,
		Designation:  req.Designation,
		RegisteredAt: time.Now(),
	}

	// Use subcollection ID from config
	subcollectionID := config.AppConfig.AttendeesSubcollectionID
	docRef := FirestoreClient.Collection(subcollectionID).NewDoc()
	attendee.ID = docRef.ID

	_, err = docRef.Set(ctx, attendee)
	if err != nil {
		return nil, fmt.Errorf("error creating attendee: %w", err)
	}

	return &attendee, nil
}

func GetAttendeeByEmail(ctx context.Context, email string) (*models.Attendee, error) {
	subcollectionID := config.AppConfig.AttendeesSubcollectionID
	iter := FirestoreClient.Collection(subcollectionID).Where("email", "==", email).Limit(1).Documents(ctx)
	
	doc, err := iter.Next()
	if err == iterator.Done {
		return nil, fmt.Errorf("attendee not found")
	}
	if err != nil {
		return nil, fmt.Errorf("error querying attendee: %w", err)
	}

	var attendee models.Attendee
	if err := doc.DataTo(&attendee); err != nil {
		return nil, fmt.Errorf("error parsing attendee: %w", err)
	}

	attendee.ID = doc.Ref.ID
	return &attendee, nil
}

func GetAllAttendees(ctx context.Context) ([]models.Attendee, error) {
	subcollectionID := config.AppConfig.AttendeesSubcollectionID
	iter := FirestoreClient.Collection(subcollectionID).OrderBy("registeredAt", firestore.Desc).Documents(ctx)
	
	var attendees []models.Attendee
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading attendees: %w", err)
		}

		var attendee models.Attendee
		if err := doc.DataTo(&attendee); err != nil {
			continue
		}
		attendee.ID = doc.Ref.ID
		attendees = append(attendees, attendee)
	}

	return attendees, nil
}

func GetAttendeeCount(ctx context.Context) (int, error) {
	subcollectionID := config.AppConfig.AttendeesSubcollectionID
	iter := FirestoreClient.Collection(subcollectionID).Documents(ctx)
	
	count := 0
	for {
		_, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return 0, fmt.Errorf("error counting attendees: %w", err)
		}
		count++
	}

	return count, nil
}

func DeleteAttendee(ctx context.Context, id string) error {
	subcollectionID := config.AppConfig.AttendeesSubcollectionID
	_, err := FirestoreClient.Collection(subcollectionID).Doc(id).Delete(ctx)
	if err != nil {
		return fmt.Errorf("error deleting attendee: %w", err)
	}
	return nil
}

func GetAttendeeStatsByDesignation(ctx context.Context) ([]models.AttendeeStats, error) {
	subcollectionID := config.AppConfig.AttendeesSubcollectionID
	iter := FirestoreClient.Collection(subcollectionID).Documents(ctx)
	
	statsMap := make(map[string]int)
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading attendees: %w", err)
		}

		var attendee models.Attendee
		if err := doc.DataTo(&attendee); err != nil {
			continue
		}

		statsMap[attendee.Designation]++
	}

	var stats []models.AttendeeStats
	for designation, count := range statsMap {
		stats = append(stats, models.AttendeeStats{
			Designation: designation,
			Count:       count,
		})
	}

	return stats, nil
}

