// Package play provides the Play-Engine for real-time gamification.
package play

import (
	"context"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// GameState represents the current state of a game
type GameState string

const (
	GameStateWaiting  GameState = "waiting"
	GameStateActive   GameState = "active"
	GameStateQuestion GameState = "question"
	GameStateResults  GameState = "results"
	GameStateFinished GameState = "finished"
)

// GameEngine provides real-time game functionality
type GameEngine interface {
	// Room Management
	CreateRoom(ctx context.Context, req CreateRoomRequest) (*GameRoom, error)
	GetRoom(ctx context.Context, roomCode string) (*GameRoom, error)
	JoinRoom(ctx context.Context, roomCode string, player Player) error
	LeaveRoom(ctx context.Context, roomCode string, playerID string) error

	// Game Flow
	StartGame(ctx context.Context, roomCode string, hostID string) error
	NextQuestion(ctx context.Context, roomCode string) (*Question, error)
	EndGame(ctx context.Context, roomCode string) (*GameResult, error)

	// Real-time
	SubmitAnswer(ctx context.Context, roomCode string, playerID string, answer Answer) (*AnswerResult, error)
	GetLeaderboard(ctx context.Context, roomCode string) ([]LeaderboardEntry, error)

	// WebSocket
	HandleConnection(ctx context.Context, conn *websocket.Conn, auth PlayerAuth) error
}

// CreateRoomRequest defines the input for creating a game room
type CreateRoomRequest struct {
	TenantID    string       `json:"tenant_id"`
	HostUserID  string       `json:"host_user_id"`
	QuestionIDs []string     `json:"question_ids"`
	Settings    RoomSettings `json:"settings"`
}

// RoomSettings configures game behavior
type RoomSettings struct {
	TimePerQuestion  time.Duration `json:"time_per_question"`
	PointsPerCorrect int           `json:"points_per_correct"`
	StreakBonus      bool          `json:"streak_bonus"`
	ShowLeaderboard  bool          `json:"show_leaderboard"`
	MaxPlayers       int           `json:"max_players"`
}

// GameRoom represents an active game session
type GameRoom struct {
	ID          string       `json:"id"`
	RoomCode    string       `json:"room_code"`
	TenantID    string       `json:"tenant_id"`
	HostUserID  string       `json:"host_user_id"`
	State       GameState    `json:"state"`
	Settings    RoomSettings `json:"settings"`
	Questions   []Question   `json:"questions"`
	CurrentQ    int          `json:"current_question"`
	Players     sync.Map     // playerID -> *PlayerConn
	Scores      map[string]int
	scoreMu     sync.RWMutex
	broadcast   chan []byte
	done        chan struct{}
	CreatedAt   time.Time `json:"created_at"`
	StartedAt   time.Time `json:"started_at,omitempty"`
}

// Player represents a game participant
type Player struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// PlayerConn wraps a player's WebSocket connection
type PlayerConn struct {
	Player
	Conn    *websocket.Conn
	SendBuf chan []byte
}

// PlayerAuth holds authentication info for WebSocket connections
type PlayerAuth struct {
	PlayerID string
	RoomCode string
	TenantID string
}

// Question represents a game question
type Question struct {
	ID       string   `json:"id"`
	Index    int      `json:"index"`
	Content  string   `json:"content"`
	Options  []Option `json:"options"`
	TimeLimit time.Duration `json:"time_limit"`
}

// Option represents an answer option
type Option struct {
	Key     string `json:"key"`
	Content string `json:"content"`
}

// Answer represents a player's submitted answer
type Answer struct {
	QuestionIndex int       `json:"question_index"`
	SelectedKey   string    `json:"selected_key"` // A, B, C, D
	SubmittedAt   time.Time `json:"submitted_at"`
}

// AnswerResult is returned after answer submission
type AnswerResult struct {
	Correct      bool `json:"correct"`
	PointsEarned int  `json:"points_earned"`
	StreakCount  int  `json:"streak_count"`
	NewTotal     int  `json:"new_total"`
	Rank         int  `json:"rank"`
}

// LeaderboardEntry represents a player's position
type LeaderboardEntry struct {
	Rank      int    `json:"rank"`
	PlayerID  string `json:"player_id"`
	Name      string `json:"name"`
	Score     int    `json:"score"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// GameResult is returned when a game ends
type GameResult struct {
	RoomCode     string             `json:"room_code"`
	TotalPlayers int                `json:"total_players"`
	Leaderboard  []LeaderboardEntry `json:"leaderboard"`
	Duration     time.Duration      `json:"duration"`
}

// WSMessage represents a WebSocket message
type WSMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// Message types
const (
	WSTypeJoin         = "JOIN"
	WSTypeLeave        = "LEAVE"
	WSTypeStart        = "START"
	WSTypeQuestion     = "QUESTION"
	WSTypeAnswer       = "ANSWER"
	WSTypeScoreUpdate  = "SCORE_UPDATE"
	WSTypeLeaderboard  = "LEADERBOARD"
	WSTypeEnd          = "END"
	WSTypeError        = "ERROR"
	WSTypePing         = "PING"
	WSTypePong         = "PONG"
)
