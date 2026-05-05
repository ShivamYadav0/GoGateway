package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/ShivamYadav0/GoGateway/internal/handlers"
	"github.com/ShivamYadav0/GoGateway/internal/models"
	"github.com/ShivamYadav0/GoGateway/internal/repository"
)

func setupTestDB(t *testing.T) *gorm.DB {
	dsn := "host=localhost user=test password=test dbname=test_db port=5433 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect db: %v", err)
	}

	db.AutoMigrate(&models.User{})
	//db.Exec("DELETE FROM users") // clean state

	return db
}

func TestRegister_RealDB(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := setupTestDB(t)
	repo := &repository.UserRepository{DB: db}

	r := gin.Default()
	h := &handlers.AuthHandler{Repo: repo}
	r.POST("/register", h.Register)

	payload := models.User{
		Username: "realgguseggr",
		Password: "123456",
	}

	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	// verify DB insert
	var user models.User
	err := db.Where("username = ?", "realuser").First(&user).Error

	assert.NoError(t, err)
	assert.Equal(t, "realuser", user.Username)
}
/*
docker run -d \
  -e POSTGRES_USER=test \
  -e POSTGRES_PASSWORD=test \
  -e POSTGRES_DB=test_db \
  -p 5433:5432 postgres:16-alpine
*/