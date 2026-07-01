package services

import "github.com/mide7/chat-tab/internal/ent"

type IUserService interface {
}

type UserService struct {
	client *ent.Client
}

func NewUserService(client *ent.Client) *UserService {
	return &UserService{
		client: client,
	}
}
