package services

import "github.com/mide7/chat-tab/internal/ent"

type IOtpService interface {
}

type OtpService struct {
	client *ent.Client
}

func NewOtpService(client *ent.Client) *OtpService {
	return &OtpService{
		client: client,
	}
}
