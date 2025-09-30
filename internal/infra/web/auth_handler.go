package web

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"net/http"
	"template/internal/dto"
	"template/internal/usecase"
)

type AuthHandler struct {
	AuthUseCase *usecase.AuthUseCase
}

func NewAuthHandler(
	r chi.Router,
	authUseCase *usecase.AuthUseCase,
) *AuthHandler {
	authHandler := &AuthHandler{
		AuthUseCase: authUseCase,
	}

	r.Route("/auth", func(r chi.Router) {
		r.Post("/", authHandler.Login)
	})

	return &AuthHandler{
		AuthUseCase: authUseCase,
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var loginInputDTO dto.LoginInputDTO

	ctx := r.Context()

	err := json.NewDecoder(r.Body).Decode(&loginInputDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	loginOutputDTO, err := h.AuthUseCase.Login(ctx, &loginInputDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(&loginOutputDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
