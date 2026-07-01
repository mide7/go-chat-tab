package services

import "github.com/mide7/chat-tab/internal/ent"

type IAuthService interface {
}

type AuthService struct {
	client *ent.Client
}

func NewAuthService(client *ent.Client) *AuthService {
	return &AuthService{
		client: client,
	}
}
