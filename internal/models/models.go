package models

import "time"

// User represents a user in the database
type User struct {
	ID        int       `json:"id"`
	GoogleID  string    `json:"google_id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// Playlist represents a playlist in the database
type Playlist struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	CreatedBy   int       `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

// Video represents a video in a playlist
type Video struct {
	ID              int       `json:"id"`
	PlaylistID      int       `json:"playlist_id"`
	Title           string    `json:"title"`
	YouTubeVideoID  string    `json:"youtube_video_id"`
	OrderInPlaylist int       `json:"order_in_playlist"`
	CreatedAt       time.Time `json:"created_at"`
}

// UserPlaylistAccess represents a user's access to a playlist
type UserPlaylistAccess struct {
	UserID              int       `json:"user_id"`
	PlaylistID          int       `json:"playlist_id"`
	PaymentStatus       string    `json:"payment_status"`
	IPaymuTransactionID string    `json:"ipaymu_transaction_id"`
	GrantedAt           time.Time `json:"granted_at"`
}
