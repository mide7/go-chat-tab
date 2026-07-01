package handlers

import (
	"fmt"
	"net/http"
)

func (h *Handler) VerifyNewEmailHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("VerifyNewEmailHandler")
}

func (h *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("RegisterHandler")
}

func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("LoginHandler")
}
