package store

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
	"google.golang.org/api/oauth2/v2"
	"youtube-app/internal/models"
)

// UserStore handles database operations for users
type UserStore struct {
	DB *pgxpool.Pool
}

// NewUserStore creates a new UserStore
func NewUserStore(db *pgxpool.Pool) *UserStore {
	return &UserStore{DB: db}
}

// FindOrCreateByGoogle finds an existing user or creates a new one based on Google profile
func (s *UserStore) FindOrCreateByGoogle(ctx context.Context, googleUser *oauth2.Userinfo, adminEmails []string) (*models.User, error) {
	user := &models.User{}

	// Check if user exists
	query := "SELECT id, google_id, email, name, role, created_at FROM users WHERE email = $1"
	err := s.DB.QueryRow(ctx, query, strings.ToLower(googleUser.Email)).Scan(&user.ID, &user.GoogleID, &user.Email, &user.Name, &user.Role, &user.CreatedAt)

	if (err != nil && err == pgx.ErrNoRows) { // User does not exist, create them
		// Determine role
		role := "member"
		for _, adminEmail := range adminEmails {
			if strings.EqualFold(googleUser.Email, adminEmail) {
				role = "admin"
				break
			}
		}

		createQuery := "INSERT INTO users (google_id, email, name, role) VALUES ($1, $2, $3, $4) RETURNING id, created_at"
		err = s.DB.QueryRow(ctx, createQuery, googleUser.Id, strings.ToLower(googleUser.Email), googleUser.Name, role).Scan(&user.ID, &user.CreatedAt)
		if err != nil {
			return nil, err
		}
		user.GoogleID = googleUser.Id
		user.Email = strings.ToLower(googleUser.Email)
		user.Name = googleUser.Name
		user.Role = role
		return user, nil

	} else if err != nil { // Another error occurred
		return nil, err
	}

	// User exists
	return user, nil
}

// FindByID finds a user by their ID
func (s *UserStore) FindByID(ctx context.Context, id int) (*models.User, error) {
	user := &models.User{}
	query := "SELECT id, google_id, email, name, role, created_at FROM users WHERE id = $1"
	err := s.DB.QueryRow(ctx, query, id).Scan(&user.ID, &user.GoogleID, &user.Email, &user.Name, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}
