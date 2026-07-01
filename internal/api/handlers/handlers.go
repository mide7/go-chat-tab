package handlers

import (
	"net/http"

	"github.com/mide7/chat-tab/internal/ent"
	"github.com/mide7/chat-tab/internal/services"
)

type IHandler interface {
	// Auth
	VerifyNewEmailHandler(w http.ResponseWriter, r *http.Request)
	RegisterHandler(w http.ResponseWriter, r *http.Request)
	LoginHandler(w http.ResponseWriter, r *http.Request)

	// Users

	// EventCategories

	// Events

	// Groups

	// Messages

	// Notifications

}

type Handler struct {
	authService          services.IAuthService
	userService          services.IUserService
	eventCategoryService services.IEventCategoryService
	eventService         services.IEventService
	groupService         services.IGroupService
	messageService       services.IMessageService
	notificationService  services.INotificationService
	otpService           services.IOtpService
}

func NewHandler(dbClient *ent.Client) *Handler {
	return &Handler{
		authService:          services.NewAuthService(dbClient),
		userService:          services.NewUserService(dbClient),
		eventCategoryService: services.NewEventCategoryService(dbClient),
		eventService:         services.NewEventService(dbClient),
		groupService:         services.NewGroupService(dbClient),
		messageService:       services.NewMessageService(dbClient),
		notificationService:  services.NewNotificationService(dbClient),
		otpService:           services.NewOtpService(dbClient),
	}
}
