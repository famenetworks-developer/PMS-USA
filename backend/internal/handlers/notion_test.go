package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"hotelos/backend/internal/config"
)

func TestCreateNotionPageRequestAndRetry(t *testing.T) {
	gin.SetMode(gin.TestMode)
	attempts := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer test-token" || r.Header.Get("Notion-Version") != notionVersion || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected Notion request headers or method")
		}
		var body struct {
			Parent struct {
				Type   string `json:"type"`
				PageID string `json:"page_id"`
			} `json:"parent"`
			Markdown string `json:"markdown"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Parent.Type != "page_id" || body.Parent.PageID != "0123456789abcdef0123456789abcdef" || body.Markdown != "# Report\nContent" {
			t.Errorf("unexpected Notion body: %+v, %v", body, err)
		}
		if attempts == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"created-id","url":"https://www.notion.so/created-id"}`))
	}))
	defer upstream.Close()

	router := gin.New()
	router.POST("/", createNotionPage(&config.Config{NotionAPIKey: "test-token"}, upstream.Client(), upstream.URL))
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"parent_page_id":"0123456789abcdef0123456789abcdef","markdown":"# Report\nContent"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusCreated || attempts != 2 || !strings.Contains(response.Body.String(), "created-id") {
		t.Fatalf("status=%d attempts=%d body=%s", response.Code, attempts, response.Body.String())
	}
}

func TestCreateNotionPageRejectsInvalidInput(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/", createNotionPage(&config.Config{NotionAPIKey: "test-token"}, http.DefaultClient, "https://api.notion.com/v1/pages"))
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"parent_page_id":"invalid","markdown":"# Report"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
