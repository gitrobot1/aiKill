package room

import (
	"fmt"
	"log"
	"math/rand"
	"sync"

	"aiKill/backend/ai"
	"aiKill/backend/card"
	"aiKill/backend/engine"
	"aiKill/backend/skill"
)

// ============================================================
// 房间管理器
// 管理所有房间的生命周期
// ============================================================

// RoomConfig 房间配置
type RoomConfig struct {
	PlayerName string `json:"player_name"`
	MaxPlayers int    `json:"max_players"`
	Mode       string `json:"mode"`        // "identity8"|"identity5"|"1v1"|"2v2"
	FillWithAI bool   `json:"fill_with_ai"`
}

// RoomInfo 房间信息（对外暴露）
type RoomInfo struct {
	RoomID      string `json:"room_id"`
	PlayerCount int    `json:"player_count"`
	MaxPlayers  int    `json:"max_players"`
	Status      string `json:"status"` // waiting, playing, finished
}

// Manager 房间管理器
type Manager struct {
	rooms    map[string]*Session
	mu       sync.RWMutex
	cardReg  *card.Registry
	skillReg *skill.Registry

	// 全局玩家 ID 自增
	nextPlayerID int
	playerIDMu   sync.Mutex
}

// NewManager 创建房间管理器
func NewManager(cardReg *card.Registry, skillReg *skill.Registry) *Manager {
	return &Manager{
		rooms:     make(map[string]*Session),
		cardReg:   cardReg,
		skillReg:  skillReg,
		nextPlayerID: 1,
	}
}

// CreateRoom 创建房间
func (m *Manager) CreateRoom(config RoomConfig) string {
	roomID := generateRoomID()
	m.mu.Lock()
	m.rooms[roomID] = NewSession(roomID, config, m.cardReg, m.skillReg, m)
	m.mu.Unlock()
	log.Printf("[Room:Create] room_id=%s max_players=%d", roomID, config.MaxPlayers)
	return roomID
}

// JoinRoom 加入房间
func (m *Manager) JoinRoom(roomID string, conn *engine.PlayerConn, name string) error {
	m.mu.RLock()
	session, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("房间不存在: %s", roomID)
	}
	return session.AddPlayer(conn, name)
}

// LeaveRoom 离开房间
func (m *Manager) LeaveRoom(roomID string, playerID int) {
	m.mu.RLock()
	session, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	session.RemovePlayer(playerID)
}

// PlayerReady 玩家准备
func (m *Manager) PlayerReady(roomID string, playerID int) {
	m.mu.RLock()
	session, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	session.PlayerReady(playerID)
}

// StartGame 开始游戏
func (m *Manager) StartGame(roomID string, playerID int) {
	m.mu.RLock()
	session, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	session.StartGame(playerID)
}

// PlayCard 出牌
func (m *Manager) PlayCard(roomID string, playerID int, cardIDs []int, targetIDs []int) {
	m.mu.RLock()
	session, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	session.PlayCard(playerID, cardIDs, targetIDs)
}

// UseSkill 使用技能
func (m *Manager) UseSkill(roomID string, playerID int, skillName string, targetIDs []int) {
	m.mu.RLock()
	session, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	session.UseSkill(playerID, skillName, targetIDs)
}

// CancelAction 取消操作
func (m *Manager) CancelAction(roomID string, playerID int) {
	m.mu.RLock()
	session, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	session.CancelAction(playerID)
}

// SelectCards 选择卡牌
func (m *Manager) SelectCards(roomID string, playerID int, cardIDs []int) {
	m.mu.RLock()
	session, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	session.SelectCards(playerID, cardIDs)
}

// SelectTarget 选择目标
func (m *Manager) SelectTarget(roomID string, playerID int, targetID int) {
	m.mu.RLock()
	session, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	session.SelectTarget(playerID, targetID)
}

// ChatMessage 聊天
func (m *Manager) ChatMessage(roomID string, playerID int, text string) {
	m.mu.RLock()
	session, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	session.ChatMessage(playerID, text)
}

// PlayerDisconnected 玩家断线
func (m *Manager) PlayerDisconnected(roomID string, playerID int) {
	m.mu.RLock()
	session, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	session.PlayerDisconnected(playerID)
}

// ListRooms 获取房间列表
func (m *Manager) ListRooms() []RoomInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	rooms := make([]RoomInfo, 0, len(m.rooms))
	for _, s := range m.rooms {
		rooms = append(rooms, RoomInfo{
			RoomID:      s.RoomID,
			PlayerCount: len(s.Players),
			MaxPlayers:  s.Config.MaxPlayers,
			Status:      s.Status(),
		})
	}
	return rooms
}

// GetRoomCount 获取房间数量
func (m *Manager) GetRoomCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.rooms)
}

// AllocatePlayerID 分配玩家 ID
func (m *Manager) AllocatePlayerID() int {
	m.playerIDMu.Lock()
	defer m.playerIDMu.Unlock()
	id := m.nextPlayerID
	m.nextPlayerID++
	return id
}

// AIPlayer 创建 AI 玩家
func (m *Manager) AIPlayer(name string) *ai.AIPlayer {
	return ai.NewAIPlayer(m.AllocatePlayerID(), name)
}

// generateRoomID 生成房间号
func generateRoomID() string {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
