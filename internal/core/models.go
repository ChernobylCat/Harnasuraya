// Package core provides Core-Admin functionality (School OS)
package core

import (
	"time"

	"github.com/google/uuid"
)

// Tenant represents a school or organization in the multi-tenant system
type Tenant struct {
	ID        uuid.UUID        `json:"id" db:"id"`
	Name      string           `json:"name" db:"name"`
	Subdomain string           `json:"subdomain" db:"subdomain"`
	Plan      string           `json:"plan" db:"plan"` // free, pro, enterprise
	Settings  TenantSettings   `json:"settings" db:"settings"`
	CreatedAt time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt time.Time        `json:"updated_at" db:"updated_at"`
}

// TenantSettings holds tenant-specific configuration
type TenantSettings struct {
	Branding    BrandingSettings `json:"branding"`
	Features    FeatureFlags     `json:"features"`
	AcademicYear string          `json:"academic_year"`
}

// BrandingSettings for white-labeling
type BrandingSettings struct {
	LogoURL     string `json:"logo_url"`
	PrimaryColor string `json:"primary_color"`
	AccentColor  string `json:"accent_color"`
}

// FeatureFlags for tenant-specific features
type FeatureFlags struct {
	GameModeEnabled   bool `json:"game_mode_enabled"`
	OCREnabled        bool `json:"ocr_enabled"`
	AdvancedReports   bool `json:"advanced_reports"`
	APIAccessEnabled  bool `json:"api_access_enabled"`
}

// User represents a student, teacher, or admin
type User struct {
	ID              uuid.UUID     `json:"id" db:"id"`
	TenantID        uuid.UUID     `json:"tenant_id" db:"tenant_id"`
	Email           string        `json:"email" db:"email"`
	Name            string        `json:"name" db:"name"`
	Role            UserRole      `json:"role" db:"role"`
	XPTotal         int           `json:"xp_total" db:"xp_total"`
	AvatarInventory []string      `json:"avatar_inventory" db:"avatar_inventory"`
	CreatedAt       time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at" db:"updated_at"`
}

// UserRole defines the type of user
type UserRole string

const (
	UserRoleStudent UserRole = "student"
	UserRoleTeacher UserRole = "teacher"
	UserRoleAdmin   UserRole = "admin"
)

// Class represents a classroom or section
type Class struct {
	ID        uuid.UUID `json:"id" db:"id"`
	TenantID  uuid.UUID `json:"tenant_id" db:"tenant_id"`
	Name      string    `json:"name" db:"name"`
	Grade     int       `json:"grade" db:"grade"`
	Section   string    `json:"section" db:"section"`
	TeacherID uuid.UUID `json:"teacher_id" db:"teacher_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Question represents a question in the question bank
type Question struct {
	ID               uuid.UUID       `json:"id" db:"id"`
	TenantID         uuid.UUID       `json:"tenant_id" db:"tenant_id"`
	CreatedBy        uuid.UUID       `json:"created_by" db:"created_by"`
	Content          QuestionContent `json:"content" db:"content"`
	Difficulty       string          `json:"difficulty" db:"difficulty"` // easy, medium, hard
	Tags             []string        `json:"tags" db:"tags"`
	SourceDocumentID *uuid.UUID      `json:"source_document_id,omitempty" db:"source_document_id"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at" db:"updated_at"`
}

// QuestionContent holds the structured question content
type QuestionContent struct {
	Text       string          `json:"text"`
	LaTeX      string          `json:"latex,omitempty"`
	Images     []QuestionImage `json:"images,omitempty"`
	Options    []QuestionOption `json:"options"`
	CorrectKey string          `json:"correct_key"`
}

// QuestionImage represents an embedded image
type QuestionImage struct {
	URL      string `json:"url"`
	AltText  string `json:"alt_text"`
	Position string `json:"position"` // inline, block
}

// QuestionOption represents an answer option
type QuestionOption struct {
	Key   string `json:"key"` // A, B, C, D
	Text  string `json:"text"`
	LaTeX string `json:"latex,omitempty"`
}

// GameSession represents a game session record
type GameSession struct {
	ID         uuid.UUID         `json:"id" db:"id"`
	TenantID   uuid.UUID         `json:"tenant_id" db:"tenant_id"`
	HostUserID uuid.UUID         `json:"host_user_id" db:"host_user_id"`
	RoomCode   string            `json:"room_code" db:"room_code"`
	State      string            `json:"state" db:"state"` // waiting, active, finished
	Settings   GameSessionSettings `json:"settings" db:"settings"`
	StartedAt  *time.Time        `json:"started_at,omitempty" db:"started_at"`
	EndedAt    *time.Time        `json:"ended_at,omitempty" db:"ended_at"`
	CreatedAt  time.Time         `json:"created_at" db:"created_at"`
}

// GameSessionSettings for session configuration
type GameSessionSettings struct {
	TimePerQuestion  int  `json:"time_per_question"` // seconds
	PointsPerCorrect int  `json:"points_per_correct"`
	StreakBonus      bool `json:"streak_bonus"`
	ShowLeaderboard  bool `json:"show_leaderboard"`
	MaxPlayers       int  `json:"max_players"`
}

// GameParticipation records a player's game performance
type GameParticipation struct {
	ID            uuid.UUID `json:"id" db:"id"`
	GameSessionID uuid.UUID `json:"game_session_id" db:"game_session_id"`
	UserID        uuid.UUID `json:"user_id" db:"user_id"`
	FinalScore    int       `json:"final_score" db:"final_score"`
	CorrectCount  int       `json:"correct_count" db:"correct_count"`
	AvgResponseMs float64   `json:"avg_response_ms" db:"avg_response_ms"`
	JoinedAt      time.Time `json:"joined_at" db:"joined_at"`
}

// APIKey represents a developer API key
type APIKey struct {
	ID              uuid.UUID        `json:"id" db:"id"`
	DeveloperID     uuid.UUID        `json:"developer_id" db:"developer_id"`
	KeyHash         string           `json:"-" db:"key_hash"` // Never expose
	KeyPrefix       string           `json:"key_prefix" db:"key_prefix"` // sk_live_abc
	Name            string           `json:"name" db:"name"`
	RateLimitPerMin int              `json:"rate_limit_per_min" db:"rate_limit_per_min"`
	CreditBalance   int              `json:"credit_balance" db:"credit_balance"`
	Scopes          []string         `json:"scopes" db:"scopes"`
	TenantAccess    []TenantAccess   `json:"tenant_access" db:"-"`
	ExpiresAt       *time.Time       `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt       time.Time        `json:"created_at" db:"created_at"`
}

// TenantAccess defines which tenants an API key can access
type TenantAccess struct {
	TenantID    uuid.UUID `json:"tenant_id"`
	AccessLevel string    `json:"access_level"` // read, write, admin
}

// ReportCard represents a student's report card entry
type ReportCard struct {
	ID          uuid.UUID     `json:"id" db:"id"`
	TenantID    uuid.UUID     `json:"tenant_id" db:"tenant_id"`
	StudentID   uuid.UUID     `json:"student_id" db:"student_id"`
	Subject     string        `json:"subject" db:"subject"`
	Period      string        `json:"period" db:"period"` // Q1, Q2, Semester1, etc.
	Scores      ReportScores  `json:"scores" db:"scores"`
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at" db:"updated_at"`
}

// ReportScores holds L.P.T (Learning Progress Tracking) scores
type ReportScores struct {
	Knowledge   float64 `json:"knowledge"`    // K - Knowledge score
	Process     float64 `json:"process"`      // P - Process/Skills score
	Attitude    float64 `json:"attitude"`     // A - Attitude score
	Average     float64 `json:"average"`
	Grade       string  `json:"grade"`        // A, B, C, D, E
	Description string  `json:"description"`
}
