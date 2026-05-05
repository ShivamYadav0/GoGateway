package test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/ShivamYadav0/GoGateway/internal/handlers"
	"github.com/ShivamYadav0/GoGateway/internal/models"
	"github.com/ShivamYadav0/GoGateway/internal/repository"
)

// --- setup helper ---
// This is used by both mock and real DB tests to avoid code duplication
// It takes a UserRepositoryInterface, so it can work with both the real and mock implementations
func setupRouter(repo repository.UserRepositoryInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)

	r := gin.Default()
	h := &handlers.AuthHandler{Repo: repo}

	r.POST("/register", h.Register)
	return r
}

func TestRegister_Mock(t *testing.T) {
	tests := []struct {
		name           string
		payload        models.User
		mockSetup      func(repo *repository.MockUserRepository)
		expectedStatus int
	}{
		{
			name:    "success",
			payload: models.User{Username: "test", Password: "123456"},
			mockSetup: func(repo *repository.MockUserRepository) {
				repo.On("CreateUser", mock.MatchedBy(func(u *models.User) bool {
	return u.Username != "" && u.Password != ""
})).Return(nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:    "invalid payload",
			payload: models.User{}, // empty
			mockSetup: func(repo *repository.MockUserRepository) {
				// should NOT be called
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:    "db failure",
			payload: models.User{Username: "test", Password: "123456"},
			mockSetup: func(repo *repository.MockUserRepository) {
				repo.On("CreateUser", mock.MatchedBy(func(u *models.User) bool {
	return u.Username != "" && u.Password != ""
})).
					Return(errors.New("db error"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(repository.MockUserRepository)
			tt.mockSetup(mockRepo)

			router := setupRouter(mockRepo)

			body, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockRepo.AssertExpectations(t)
		})
	}
}