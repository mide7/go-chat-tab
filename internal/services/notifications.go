package services

import "github.com/mide7/chat-tab/internal/ent"

type INotificationService interface {
}

type NotificationService struct {
	client *ent.Client
}

func NewNotificationService(client *ent.Client) *NotificationService {
	return &NotificationService{
		client: client,
	}
}
