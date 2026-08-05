package services

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"authentication_service/internal/rabbitmq"
	"authentication_service/shared/events"
)

type EventService struct {
	RabbitMQ *rabbitmq.Client
}

func NewEventService(rmq *rabbitmq.Client) *EventService {
	return &EventService{RabbitMQ: rmq}
}

func (e *EventService) PublishUserRegistered(ctx context.Context, userID int64, email, firstName, lastName string) error {
	event := events.UserRegisteredEvent{
		UserID:    userID,
		Email:     email,
		FirstName: firstName,
		LastName:  lastName,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	data, _ := json.Marshal(event)
	log.Printf("📤 Publishing user.registered: %s", data)

	return e.RabbitMQ.PublishUserEvent(ctx, events.UserRegistered, event)
}

func (e *EventService) PublishUserVerified(ctx context.Context, userID int64, email string) error {
	event := events.UserVerifiedEvent{
		UserID:    userID,
		Email:     email,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	data, _ := json.Marshal(event)
	log.Printf("📤 Publishing user.verified: %s", data)

	return e.RabbitMQ.PublishUserEvent(ctx, events.UserVerified, event)
}

func (e *EventService) PublishUserLoggedIn(ctx context.Context, userID int64, email string) error {
	event := events.UserLoggedInEvent{
		UserID:    userID,
		Email:     email,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	data, _ := json.Marshal(event)
	log.Printf("📤 Publishing user.logged_in: %s", data)

	return e.RabbitMQ.PublishUserEvent(ctx, events.UserLoggedIn, event)
}
