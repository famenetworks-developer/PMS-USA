package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"hotelos/backend/internal/config"
	"hotelos/backend/internal/database"
	"hotelos/backend/internal/middleware"
	"hotelos/backend/internal/models"
	hotelws "hotelos/backend/internal/websocket"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	gorillaWS "github.com/gorilla/websocket"
)

func TestCheckoutRejectsOutstandingBalance(t *testing.T) {
	r := setupTestRouter()
	token := getAdminAuthToken(t, r)

	var property models.Property
	var floor models.Floor
	var roomType models.RoomType
	if err := database.DB.First(&property).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.DB.Where("property_id = ?", property.ID).First(&floor).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.DB.Where("property_id = ?", property.ID).First(&roomType).Error; err != nil {
		t.Fatal(err)
	}

	room := models.Room{PropertyID: property.ID, FloorID: floor.ID, RoomTypeID: roomType.ID, RoomNumber: "T-" + uuid.NewString()[:8], Status: models.RoomStatusOccupied}
	if err := database.DB.Create(&room).Error; err != nil {
		t.Fatal(err)
	}
	var hotel models.Hotel
	if err := database.DB.First(&hotel, "id = ?", property.HotelID).Error; err != nil {
		t.Fatal(err)
	}
	guest := models.Guest{HotelID: hotel.ID, FirstName: "Balance", LastName: "Guard"}
	if err := database.DB.Create(&guest).Error; err != nil {
		t.Fatal(err)
	}
	res := models.Reservation{
		HotelID: hotel.ID, PropertyID: property.ID, ReservationNumber: "TEST-" + uuid.NewString()[:8], GuestID: guest.ID,
		RoomID: &room.ID, RoomTypeID: roomType.ID, CheckInDate: time.Now(), CheckOutDate: time.Now().AddDate(0, 0, 1),
		Nights: 1, Adults: 1, BookingSource: models.SourceDirect, Status: models.ResCheckedIn, BaseRate: 1000, TotalAmount: 1000,
	}
	if err := database.DB.Create(&res).Error; err != nil {
		t.Fatal(err)
	}
	folio := models.GuestFolio{ReservationID: res.ID, GuestID: guest.ID, RoomID: &room.ID, Status: models.FolioOpen, TotalCharges: 1000, Balance: 1000}
	if err := database.DB.Create(&folio).Error; err != nil {
		t.Fatal(err)
	}

	payload, _ := json.Marshal(map[string]any{"reservation_id": res.ID, "settle_payment": false})
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/frontdesk/check-out", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected unpaid checkout to return 409, got %d: %s", w.Code, w.Body.String())
	}
	database.DB.First(&res, "id = ?", res.ID)
	database.DB.First(&folio, "id = ?", folio.ID)
	if res.Status != models.ResCheckedIn || folio.Status != models.FolioOpen {
		t.Fatal("unpaid checkout changed reservation or folio state")
	}
}

func TestAdminPINResetInvalidatesExistingJWT(t *testing.T) {
	r := setupTestRouter()
	var manager models.User
	if err := database.DB.Where("username = ?", "manager").First(&manager).Error; err != nil {
		t.Fatal(err)
	}
	cfg := config.LoadConfig()
	oldToken, err := middleware.GenerateToken(&manager, cfg.JWTSecret, cfg.JWTExpiresIn)
	if err != nil {
		t.Fatal(err)
	}
	adminToken := getAdminAuthToken(t, r)
	payload := map[string]any{"username": manager.Username, "email": manager.Email, "first_name": manager.FirstName, "last_name": manager.LastName, "role": manager.Role, "access_pin": "3401", "is_active": true}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPut, "/api/v1/settings/users/"+manager.ID.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("PIN reset failed: %d %s", w.Code, w.Body.String())
	}
	check, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	check.Header.Set("Authorization", "Bearer "+oldToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, check)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected old token to be rejected after reset, got %d", w.Code)
	}
}

func TestEqualSecondCredentialResetRejectsJWT(t *testing.T) {
	_ = setupTestRouter()
	cfg := config.LoadConfig()
	var user models.User
	if err := database.DB.Where("username = ?", "admin").First(&user).Error; err != nil {
		t.Fatal(err)
	}
	second := time.Now().Truncate(time.Second)
	claims := middleware.JWTClaims{UserID: user.ID, Username: user.Username, Email: user.Email, Role: user.Role, RegisteredClaims: jwt.RegisteredClaims{IssuedAt: jwt.NewNumericDate(second), ExpiresAt: jwt.NewNumericDate(second.Add(time.Hour)), Issuer: "hotelos"}}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		t.Fatal(err)
	}
	old := user.PasswordChangedAt
	user.PasswordChangedAt = &second
	if err := database.DB.Model(&user).Update("password_changed_at", second).Error; err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.GET("/protected", middleware.AuthMiddleware(cfg.JWTSecret), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected equal-second token rejection, got %d", w.Code)
	}
	if err := database.DB.Model(&user).Update("password_changed_at", old).Error; err != nil {
		t.Fatal(err)
	}
}

func TestDeactivatedUserCannotOpenWebSocket(t *testing.T) {
	_ = setupTestRouter()
	cfg := config.LoadConfig()
	var user models.User
	if err := database.DB.Where("username = ?", "manager").First(&user).Error; err != nil {
		t.Fatal(err)
	}
	token, err := middleware.GenerateToken(&user, cfg.JWTSecret, cfg.JWTExpiresIn)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.DB.Model(&user).Update("is_active", false).Error; err != nil {
		t.Fatal(err)
	}
	defer database.DB.Model(&user).Update("is_active", true)
	r := gin.New()
	r.GET("/ws", func(c *gin.Context) { hotelws.ServeWS(nil, cfg.JWTSecret, cfg.CORSOrigin, c) })
	ts := httptest.NewServer(r)
	defer ts.Close()
	wsURL := "ws" + ts.URL[4:] + "/ws?" + url.Values{"token": []string{token}}.Encode()
	_, _, err = gorillaWS.DefaultDialer.Dial(wsURL, nil)
	if err == nil {
		t.Fatal("expected deactivated user WebSocket connection to be rejected")
	}
}

func TestWebSocketTokenIssuedBeforeCredentialResetRejected(t *testing.T) {
	_ = setupTestRouter()
	cfg := config.LoadConfig()
	var user models.User
	if err := database.DB.Where("username = ?", "manager").First(&user).Error; err != nil {
		t.Fatal(err)
	}
	token, err := middleware.GenerateToken(&user, cfg.JWTSecret, cfg.JWTExpiresIn)
	if err != nil {
		t.Fatal(err)
	}
	reset := time.Now()
	if err := database.DB.Model(&user).Update("password_changed_at", reset).Error; err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.GET("/ws", func(c *gin.Context) { hotelws.ServeWS(nil, cfg.JWTSecret, cfg.CORSOrigin, c) })
	ts := httptest.NewServer(r)
	defer ts.Close()
	wsURL := "ws" + ts.URL[4:] + "/ws?" + url.Values{"token": []string{token}}.Encode()
	_, _, err = gorillaWS.DefaultDialer.Dial(wsURL, nil)
	if err == nil {
		t.Fatal("expected pre-reset WebSocket token to be rejected")
	}
}

func TestSecurityHeaders(t *testing.T) {
	r := setupTestRouter()
	req, _ := http.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	checks := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
		"Permissions-Policy":     "camera=(), microphone=(), geolocation=()",
	}
	for name, expected := range checks {
		if got := w.Header().Get(name); got != expected {
			t.Errorf("%s = %q, want %q", name, got, expected)
		}
	}
}

func TestRestaurantRejectsNegativeQuantity(t *testing.T) {
	r := setupTestRouter()
	token := getAdminAuthToken(t, r)
	var item models.MenuItem
	if err := database.DB.First(&item).Error; err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(map[string]any{"order_type": "takeaway", "items": []map[string]any{{"menu_item_id": item.ID, "quantity": -2}}})
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/restaurant/orders", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected negative quantity to return 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRoleMiddlewareRejectsUnauthorizedRole(t *testing.T) {
	_ = setupTestRouter()
	cfg := config.LoadConfig()
	var receptionist models.User
	if err := database.DB.Where("role = ?", models.RoleReceptionist).First(&receptionist).Error; err != nil {
		t.Fatal(err)
	}
	token, err := middleware.GenerateToken(&receptionist, cfg.JWTSecret, cfg.JWTExpiresIn)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.GET("/accounts-only", middleware.AuthMiddleware(cfg.JWTSecret), middleware.RequireRole(models.RoleAccountant), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	req, _ := http.NewRequest(http.MethodGet, "/accounts-only", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected role mismatch to return 403, got %d", w.Code)
	}
}

func TestManagerRoleHasAdministrativeOverride(t *testing.T) {
	_ = setupTestRouter()
	cfg := config.LoadConfig()
	var manager models.User
	if err := database.DB.Where("role = ?", models.RoleHotelManager).First(&manager).Error; err != nil {
		t.Fatal(err)
	}
	token, err := middleware.GenerateToken(&manager, cfg.JWTSecret, cfg.JWTExpiresIn)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	// Deliberately require a role that Manager does not have. The administrative
	// override must still authorize the request, just as it does for Super Admin.
	r.GET("/supervised-operation", middleware.AuthMiddleware(cfg.JWTSecret), middleware.RequireRole(models.RoleAccountant), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	req, _ := http.NewRequest(http.MethodGet, "/supervised-operation", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected Manager administrative override to return 204, got %d: %s", w.Code, w.Body.String())
	}
}
