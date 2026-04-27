package main

import (
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"bookstore-api/pkg/database"
	"github.com/gin-gonic/gin"
)

var testRouter *gin.Engine

func TestMain(m *testing.M) {
	if err := database.InitDB(); err != nil {
		log.Fatal("Could not init db for testing:", err)
	}

	gin.SetMode(gin.TestMode)
	testRouter = setupRouter()

	code := m.Run()

	database.DB.Close()
	os.Remove("./bookstore.db")

	os.Exit(code)
}

func TestGetBooks(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/books", nil)
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}

func TestGetAuthors(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/authors", nil)
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}

func TestGetStats(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/stats", nil)
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}

func TestAPIDocumentation(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}
