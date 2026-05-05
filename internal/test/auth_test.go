package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ShivamYadav0/GoGateway/internal/handlers"
	"github.com/ShivamYadav0/GoGateway/internal/models"
	"github.com/ShivamYadav0/GoGateway/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRegister_Success(t *testing.T) {
	// 1. Setup
	gin.SetMode(gin.TestMode)
	mockRepo := new(repository.MockUserRepository)
	h := &handlers.AuthHandler{Repo: mockRepo}

	// Define expected behavior: Expect CreateUser to be called with any user and return nil (no error)
	mockRepo.On("CreateUser", mock.AnythingOfType("*models.User")).Return(nil)

	r := gin.Default()
	r.POST("/register", h.Register)

	// 2. Execution
	userPayload := models.User{Username: "testuser", Password: "password123"}
	jsonValue, _ := json.Marshal(userPayload)
	req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonValue))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// 3. Assertions
	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "Registered successfully")
	mockRepo.AssertExpectations(t)
}