package models

import (
	"time"
)

type Attendee struct {
	ID           string    `json:"id" firestore:"id"`
	Name         string    `json:"name" firestore:"name"`
	Email        string    `json:"email" firestore:"email"`
	Designation  string    `json:"designation" firestore:"designation"`
	RegisteredAt time.Time `json:"registeredAt" firestore:"registeredAt"`
}

type Speaker struct {
	ID        string   `json:"id" firestore:"id"`
	Name      string   `json:"name" firestore:"name"`
	Bio       string   `json:"bio" firestore:"bio"`
	PhotoURL  string   `json:"photoUrl" firestore:"photoUrl"`
	SessionIDs []string `json:"sessionIds" firestore:"sessionIds"`
}

type Session struct {
	ID          string   `json:"id" firestore:"id"`
	Title       string   `json:"title" firestore:"title"`
	Description string   `json:"description" firestore:"description"`
	Time        string   `json:"time" firestore:"time"`
	SpeakerIDs  []string `json:"speakerIds" firestore:"speakerIds"`
}

type RegistrationRequest struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Designation string `json:"designation"`
}

type AdminAuthRequest struct {
	Password string `json:"password"`
}

type AttendeeStats struct {
	Designation string `json:"designation"`
	Count       int    `json:"count"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

