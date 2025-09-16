package handlers

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"golang.org/x/oauth2"
	googleapi "google.golang.org/api/oauth2/v2"
	"youtube-app/internal/auth"
	"youtube-app/internal/config"
	"youtube-app/internal/store"
)

// AuthHandler holds dependencies for auth handlers
type AuthHandler struct {
	GoogleOAuthConfig *oauth2.Config
	UserStore         *store.UserStore
	Cfg               *config.Config
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(googleOAuthConfig *oauth2.Config, userStore *store.UserStore, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		GoogleOAuthConfig: googleOAuthConfig,
		UserStore:         userStore,
		Cfg:               cfg,
	}
}

// Login redirects user to Google for login
func (h *AuthHandler) Login(c echo.Context) error {
	// Generate a random state string for CSRF protection
	b := make([]byte, 16)
	rand.Read(b)
	state := base64.URLEncoding.EncodeToString(b)

	// Set the state in a cookie
	cookie := new(http.Cookie)
	cookie.Name = "oauthstate"
	cookie.Value = state
	cookie.Expires = time.Now().Add(20 * time.Minute)
	cookie.HttpOnly = true
	c.SetCookie(cookie)

	url := h.GoogleOAuthConfig.AuthCodeURL(state)
	return c.Redirect(http.StatusTemporaryRedirect, url)
}

// Callback handles the redirect from Google
func (h *AuthHandler) Callback(c echo.Context) error {
	// Check state cookie
	stateCookie, err := c.Cookie("oauthstate")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "state cookie not found"})
	}
	if c.QueryParam("state") != stateCookie.Value {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid state parameter"})
	}

	// Exchange authorization code for a token
	code := c.QueryParam("code")
	token, err := h.GoogleOAuthConfig.Exchange(context.Background(), code)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to exchange token"})
	}

	// Get user info from Google
	client := h.GoogleOAuthConfig.Client(context.Background(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get user info"})
	}
	defer resp.Body.Close()

	userData, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to read user data"})
	}

	var googleUser googleapi.Userinfo
	if err := json.Unmarshal(userData, &googleUser); err != nil {
	    return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to unmarshal user data"})
	}

	// Find or create user in our database
	user, err := h.UserStore.FindOrCreateByGoogle(context.Background(), &googleUser, h.Cfg.AdminEmails)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to process user"})
	}

	// Create JWT token
	jwtToken, err := auth.CreateToken(user, h.Cfg.JWTSecretKey)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create token"})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"token": jwtToken,
	})
}

// Profile returns the currently logged in user's profile
func (h *AuthHandler) Profile(c echo.Context) error {
	// User claims are extracted by the JWT middleware and put into context
	userClaims := c.Get("user").(*jwt.Token)
	claims := userClaims.Claims.(*auth.JWTClaims)
	userID := claims.UserID

	// Get fresh user data from DB
	user, err := h.UserStore.FindByID(context.Background(), userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
	}

	return c.JSON(http.StatusOK, user)
}
