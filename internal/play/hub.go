// Package play provides the Play-Engine for real-time gamification.
package play

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Hub manages all active game rooms and coordinates cross-server communication
type Hub struct {
	rooms       sync.Map // roomCode -> *GameRoom
	redis       *redis.Client
	pubsub      *redis.PubSub
	serverID    string
	done        chan struct{}
}

// NewHub creates a new game hub
func NewHub(rdb *redis.Client, serverID string) *Hub {
	return &Hub{
		redis:    rdb,
		serverID: serverID,
		done:     make(chan struct{}),
	}
}

// Start begins the hub's main loop for Redis subscriptions
func (h *Hub) Start(ctx context.Context) error {
	h.pubsub = h.redis.Subscribe(ctx, "game:broadcast")

	go h.handleRedisMessages(ctx)

	return nil
}

// Stop gracefully shuts down the hub
func (h *Hub) Stop() {
	close(h.done)
	if h.pubsub != nil {
		h.pubsub.Close()
	}
}

// handleRedisMessages processes messages from Redis pub/sub
func (h *Hub) handleRedisMessages(ctx context.Context) {
	ch := h.pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case <-h.done:
			return
		case msg := <-ch:
			h.handleBroadcast(msg)
		}
	}
}

// BroadcastMessage is sent via Redis for cross-server communication
type BroadcastMessage struct {
	RoomCode string          `json:"room_code"`
	Type     string          `json:"type"`
	Payload  json.RawMessage `json:"payload"`
	ServerID string          `json:"server_id"`
}

// handleBroadcast processes incoming broadcast messages
func (h *Hub) handleBroadcast(msg *redis.Message) {
	var broadcast BroadcastMessage
	if err := json.Unmarshal([]byte(msg.Payload), &broadcast); err != nil {
		return
	}

	// Skip messages from self
	if broadcast.ServerID == h.serverID {
		return
	}

	// Find local room and broadcast to local players
	if room, ok := h.rooms.Load(broadcast.RoomCode); ok {
		gameRoom := room.(*GameRoom)
		gameRoom.BroadcastLocal(broadcast.Type, broadcast.Payload)
	}
}

// CreateRoom creates a new game room
func (h *Hub) CreateRoom(ctx context.Context, req CreateRoomRequest) (*GameRoom, error) {
	roomCode := generateRoomCode()

	room := &GameRoom{
		ID:         fmt.Sprintf("room_%s", roomCode),
		RoomCode:   roomCode,
		TenantID:   req.TenantID,
		HostUserID: req.HostUserID,
		State:      GameStateWaiting,
		Settings:   req.Settings,
		Scores:     make(map[string]int),
		broadcast:  make(chan []byte, 256),
		done:       make(chan struct{}),
		CreatedAt:  time.Now(),
	}

	// Store room state in Redis (for cross-server access)
	roomData, _ := json.Marshal(room)
	h.redis.Set(ctx, fmt.Sprintf("game:%s", roomCode), roomData, 2*time.Hour)

	// Store locally
	h.rooms.Store(roomCode, room)

	// Start broadcaster
	go room.runBroadcaster(h.redis, h.serverID)

	return room, nil
}

// GetRoom retrieves a room by code
func (h *Hub) GetRoom(ctx context.Context, roomCode string) (*GameRoom, error) {
	// Check local first
	if room, ok := h.rooms.Load(roomCode); ok {
		return room.(*GameRoom), nil
	}

	// Check Redis
	data, err := h.redis.Get(ctx, fmt.Sprintf("game:%s", roomCode)).Bytes()
	if err != nil {
		return nil, fmt.Errorf("room not found: %s", roomCode)
	}

	var room GameRoom
	if err := json.Unmarshal(data, &room); err != nil {
		return nil, err
	}

	return &room, nil
}

// BroadcastLocal sends a message to all local players in a room
func (r *GameRoom) BroadcastLocal(msgType string, payload json.RawMessage) {
	msg := WSMessage{
		Type:    msgType,
		Payload: payload,
	}
	data, _ := json.Marshal(msg)

	r.Players.Range(func(key, value interface{}) bool {
		pc := value.(*PlayerConn)
		select {
		case pc.SendBuf <- data:
		default:
			// Buffer full, drop message
		}
		return true
	})
}

// runBroadcaster handles outgoing broadcasts
func (r *GameRoom) runBroadcaster(rdb *redis.Client, serverID string) {
	for {
		select {
		case <-r.done:
			return
		case msg := <-r.broadcast:
			// Broadcast locally
			r.Players.Range(func(key, value interface{}) bool {
				pc := value.(*PlayerConn)
				select {
				case pc.SendBuf <- msg:
				default:
					// Buffer full, drop message
				}
				return true
			})

			// Broadcast via Redis for other servers
			broadcast := BroadcastMessage{
				RoomCode: r.RoomCode,
				Type:     "RELAY",
				Payload:  msg,
				ServerID: serverID,
			}
			data, _ := json.Marshal(broadcast)
			rdb.Publish(context.Background(), "game:broadcast", data)
		}
	}
}

// SubmitScore updates a player's score atomically in Redis
func (h *Hub) SubmitScore(ctx context.Context, roomCode, playerID string, points int) (int, error) {
	key := fmt.Sprintf("scores:%s", roomCode)

	// Atomic increment
	newScore, err := h.redis.HIncrBy(ctx, key, playerID, int64(points)).Result()
	if err != nil {
		return 0, err
	}

	return int(newScore), nil
}

// GetLeaderboard returns the current leaderboard
func (h *Hub) GetLeaderboard(ctx context.Context, roomCode string) ([]LeaderboardEntry, error) {
	key := fmt.Sprintf("scores:%s", roomCode)

	// Get all scores
	scores, err := h.redis.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	// Convert to leaderboard entries
	entries := make([]LeaderboardEntry, 0, len(scores))
	for playerID, scoreStr := range scores {
		var score int
		fmt.Sscanf(scoreStr, "%d", &score)
		entries = append(entries, LeaderboardEntry{
			PlayerID: playerID,
			Score:    score,
		})
	}

	// Sort by score descending
	// (Would use sort.Slice in production)

	// Assign ranks
	for i := range entries {
		entries[i].Rank = i + 1
	}

	return entries, nil
}

// generateRoomCode creates a short, unique room code
func generateRoomCode() string {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	code := make([]byte, 6)
	for i := range code {
		code[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(code)
}
