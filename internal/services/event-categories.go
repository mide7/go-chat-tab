package services

import "github.com/mide7/chat-tab/internal/ent"

type IEventCategoryService interface {
}

type EventCategoryService struct {
	client *ent.Client
}

func NewEventCategoryService(client *ent.Client) *EventCategoryService {
	return &EventCategoryService{
		client: client,
	}
}
