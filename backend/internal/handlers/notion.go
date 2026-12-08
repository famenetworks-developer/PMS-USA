package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"hotelos/backend/internal/config"
)

const notionVersion = "2026-12-01"

// CreateNotionPage is an explicit Super Admin action; no PMS data is exported automatically.
func CreateNotionPage(cfg *config.Config) gin.HandlerFunc {
	return createNotionPage(cfg, &http.Client{Timeout: 30 * time.Second}, "https://api.notion.com/v1/pages")
}

func createNotionPage(cfg *config.Config, client *http.Client, endpoint string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if cfg.NotionAPIKey == "" {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Notion is not configured"})
			return
		}
		var input struct {
			ParentPageID string `json:"parent_page_id"`
			Markdown     string `json:"markdown"`
		}
		if err := c.ShouldBindJSON(&input); err != nil || len(input.Markdown) == 0 || len(input.Markdown) > 100000 || !strings.HasPrefix(input.Markdown, "# ") || !validNotionID(input.ParentPageID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "parent_page_id must be a Notion ID and markdown must start with '# ' and contain at most 100000 bytes"})
			return
		}
		body, err := json.Marshal(gin.H{"parent": gin.H{"type": "page_id", "page_id": input.ParentPageID}, "markdown": input.Markdown})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not encode Notion request"})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()
		for attempt := 0; attempt < 3; attempt++ {
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
			if err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"error": "Could not prepare Notion request"})
				return
			}
			req.Header.Set("Authorization", "Bearer "+cfg.NotionAPIKey)
			req.Header.Set("Notion-Version", notionVersion)
			req.Header.Set("Content-Type", "application/json")
			resp, err := client.Do(req)
			if err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"error": "Notion request failed"})
				return
			}
			if resp.StatusCode == http.StatusTooManyRequests {
				retryAfter := resp.Header.Get("Retry-After")
				resp.Body.Close()
				if attempt == 2 {
					if retryAfter != "" { c.Header("Retry-After", retryAfter) }
					c.JSON(http.StatusTooManyRequests, gin.H{"error": "Notion rate limit reached", "retry_after": retryAfter})
					return
				}
				delay := time.Duration(1<<attempt) * time.Second
				if seconds, err := strconv.Atoi(retryAfter); err == nil && seconds >= 0 {
					delay = time.Duration(seconds) * time.Second
				} else if date, err := http.ParseTime(retryAfter); err == nil {
					delay = time.Until(date)
					if delay < 0 { delay = 0 }
				}
				select {
				case <-time.After(delay):
					continue
				case <-ctx.Done():
					c.JSON(http.StatusGatewayTimeout, gin.H{"error": "Notion request timed out"})
					return
				}
			}
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				resp.Body.Close()
				c.JSON(http.StatusBadGateway, gin.H{"error": "Notion rejected the page", "notion_status": resp.StatusCode})
				return
			}
			var result struct {
				ID  string `json:"id"`
				URL string `json:"url"`
			}
			err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result)
			resp.Body.Close()
			if err != nil || result.ID == "" {
				c.JSON(http.StatusBadGateway, gin.H{"error": "Invalid Notion response"})
				return
			}
			c.JSON(http.StatusCreated, result)
			return
		}
	}
}

func validNotionID(id string) bool {
	id = strings.ReplaceAll(id, "-", "")
	if len(id) != 32 {
		return false
	}
	for _, char := range id {
		if !strings.ContainsRune("0123456789abcdefABCDEF", char) {
			return false
		}
	}
	return true
}
