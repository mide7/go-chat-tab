package services

import "github.com/mide7/chat-tab/internal/ent"

type IMessageService interface {
}

type MessageService struct {
	client *ent.Client
}

func NewMessageService(client *ent.Client) *MessageService {
	return &MessageService{
		client: client,
	}
}
