package services

import "github.com/mide7/chat-tab/internal/ent"

type IEventService interface {
}

type EventService struct {
	client *ent.Client
}

func NewEventService(client *ent.Client) *EventService {
	return &EventService{
		client: client,
	}
}
