package models

import (
	"time"
)

type LocationType string

const (
	LocationDivision LocationType = "division"
	LocationDistrict LocationType = "district"
	LocationThana    LocationType = "thana"
)

type UserRole string

const (
	RoleReader          UserRole = "reader"
	RoleJournalist      UserRole = "journalist"
	RoleThanaManager    UserRole = "thana_manager"
	RoleDistrictManager UserRole = "district_manager"
	RoleAdmin           UserRole = "admin"
)

type ArticleStatus string

const (
	StatusDraft           ArticleStatus = "draft"
	StatusInProgress      ArticleStatus = "in_progress"
	StatusSubmitted       ArticleStatus = "submitted"
	StatusPendingThana    ArticleStatus = "pending_thana"
	StatusPendingDistrict ArticleStatus = "pending_district"
	StatusPublished       ArticleStatus = "published"
	StatusRejected        ArticleStatus = "rejected"
	StatusArchived        ArticleStatus = "archived"
)

type Location struct {
	ID        int          `json:"id"`
	Name      string       `json:"name"`
	Type      LocationType `json:"type"`
	ParentID  *int         `json:"parent_id,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
}

type User struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         UserRole  `json:"role"`
	LocationID   *int      `json:"location_id,omitempty"`
	TotalPoints  int       `json:"total_points"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type Article struct {
	ID             int           `json:"id"`
	Title          string        `json:"title"`
	Headline       string        `json:"headline"`
	SubHeadline    string        `json:"sub_headline"`
	Content        string        `json:"content"`
	Status         ArticleStatus `json:"status"`
	AuthorID       int           `json:"author_id"`
	AuthorName     string        `json:"author_name,omitempty"`
	LocationID     int           `json:"location_id"`
	LocationName   string        `json:"location_name,omitempty"`
	CategoryID     *int          `json:"category_id,omitempty"`
	CategoryName   string        `json:"category_name,omitempty"`
	SeoTitle       string        `json:"seo_title"`
	SeoDescription string        `json:"seo_description"`
	Slug           string        `json:"slug"`
	ThumbnailUrl   string        `json:"thumbnail_url"`
	Tags           []string      `json:"tags"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

type ApprovalLog struct {
	ID          int           `json:"id"`
	ArticleID   int           `json:"article_id"`
	ManagerID   int           `json:"manager_id"`
	ManagerName string        `json:"manager_name,omitempty"`
	FromStatus  ArticleStatus `json:"from_status"`
	ToStatus    ArticleStatus `json:"to_status"`
	ActionNote  string        `json:"action_note"`
	CreatedAt   time.Time     `json:"created_at"`
}

type GamificationLedger struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	ArticleID *int      `json:"article_id,omitempty"`
	Points    int       `json:"points"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type LeaderboardEntry struct {
	Rank         int    `json:"rank"`
	UserID       int    `json:"user_id"`
	Name         string `json:"name"`
	TotalPoints  int    `json:"total_points"`
	LocationID   *int   `json:"location_id,omitempty"`
	LocationName string `json:"location_name,omitempty"`
}

// DTOs
type RegisterRequest struct {
	Name       string   `json:"name"`
	Email      string   `json:"email"`
	Password   string   `json:"password"`
	Role       UserRole `json:"role"`
	LocationID *int     `json:"location_id"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type CreateArticleRequest struct {
	Title          string   `json:"title"`
	Headline       string   `json:"headline"`
	SubHeadline    string   `json:"sub_headline"`
	Content        string   `json:"content"`
	LocationID     int      `json:"location_id"`
	CategoryID     *int     `json:"category_id"`
	SeoTitle       string   `json:"seo_title"`
	SeoDescription string   `json:"seo_description"`
	ThumbnailUrl   string   `json:"thumbnail_url"`
	Tags           []string `json:"tags"`
}

type UpdateArticleRequest struct {
	Title          string   `json:"title"`
	Headline       string   `json:"headline"`
	SubHeadline    string   `json:"sub_headline"`
	Content        string   `json:"content"`
	CategoryID     *int     `json:"category_id"`
	SeoTitle       string   `json:"seo_title"`
	SeoDescription string   `json:"seo_description"`
	ThumbnailUrl   string   `json:"thumbnail_url"`
	Tags           []string `json:"tags"`
}

type ApprovalRequest struct {
	Note string `json:"note"`
}

type EditorMediaFile struct {
	Url string `json:"url"`
}

type EditorMediaResponse struct {
	Success int             `json:"success"`
	File    EditorMediaFile `json:"file"`
}
