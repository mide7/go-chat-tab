package services

import "github.com/mide7/chat-tab/internal/ent"

type IGroupService interface {
}

type GroupService struct {
	client *ent.Client
}

func NewGroupService(client *ent.Client) *GroupService {
	return &GroupService{
		client: client,
	}
}
