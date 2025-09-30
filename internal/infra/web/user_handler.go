package web

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"net/http"
	"template/internal/dto"
	"template/internal/infra/web/middlewares"
	"template/internal/usecase"
)

type UserHandler struct {
	UserUseCase *usecase.UserUseCase
}

func NewUserHandler(
	r chi.Router,
	userUseCase *usecase.UserUseCase,
) *UserHandler {
	userHandler := &UserHandler{
		UserUseCase: userUseCase,
	}

	r.Route("/user", func(r chi.Router) {
		// Private routes
		r.Group(func(r chi.Router) {
			r.Use(middlewares.EnforceJWT)
			r.Get("/", userHandler.FindUser)

			r.Group(func(r chi.Router) {
				r.Use(middlewares.TransactionMiddleware)
				r.Put("/", userHandler.UpdateUser)
			})
		})

		// Public routes with transaction middleware
		r.Group(func(r chi.Router) {
			r.Use(middlewares.TransactionMiddleware)
			r.Post("/", userHandler.CreateUser)
		})

		// Public routes
		r.Get("/verify", userHandler.VerifyToken)
		r.Post("/request-reset-password", userHandler.GenerateResetToken)
		r.Post("/reset-password", userHandler.ResetPassword)
	})

	return userHandler
}

func (h *UserHandler) FindUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	ctx := r.Context()

	userID := ctx.Value("sub").(string)

	userDTO, err := h.UserUseCase.FindByID(ctx, userID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(&userDTO)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	ctx := r.Context()

	var createUserInputDTO dto.CreateUserInputDTO

	err := json.NewDecoder(r.Body).Decode(&createUserInputDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	createUserOutputDTO, err := h.UserUseCase.Create(ctx, &createUserInputDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(&createUserOutputDTO)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var updateUserInputDTO dto.UpdateUserInputDTO

	ctx := r.Context()

	err := json.NewDecoder(r.Body).Decode(&updateUserInputDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	userID := ctx.Value("sub").(string)

	updateUserOutputDTO, err := h.UserUseCase.Update(ctx, userID, &updateUserInputDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(&updateUserOutputDTO)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *UserHandler) VerifyToken(w http.ResponseWriter, r *http.Request) {
	verificationToken := r.URL.Query().Get("token")
	ctx := r.Context()

	err := h.UserUseCase.VerifyToken(ctx, verificationToken)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "http://localhost:3000/login", http.StatusSeeOther)
}

func (h *UserHandler) GenerateResetToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var generateResetTokenInputDTO dto.GenerateResetTokenInputDTO

	ctx := r.Context()

	err := json.NewDecoder(r.Body).Decode(&generateResetTokenInputDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	generateResetTokenOutputDTO, err := h.UserUseCase.GenerateResetToken(ctx, &generateResetTokenInputDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(&generateResetTokenOutputDTO)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *UserHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var resetPasswordInputDTO dto.ResetPasswordInputDTO

	ctx := r.Context()

	err := json.NewDecoder(r.Body).Decode(&resetPasswordInputDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	generateResetTokenOutputDTO, err := h.UserUseCase.ResetPassword(ctx, &resetPasswordInputDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(&generateResetTokenOutputDTO)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
