package network

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	ws "github.com/gorilla/websocket"

	"aiKill/backend/room"
)

var upgrader = ws.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Handler WebSocket 连接处理器
type Handler struct {
	Manager     *room.Manager
	connections map[*WsPlayerConn]bool
	mu          sync.RWMutex
}

// NewHandler 创建消息处理器
func NewHandler(manager *room.Manager) *Handler {
	return &Handler{
		Manager:     manager,
		connections: make(map[*WsPlayerConn]bool),
	}
}

// HandleWebSocket 处理 WebSocket 连接
func (h *Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[Network:WSUpgrade] error err=%v", err)
		return
	}

	playerConn := NewWsPlayerConn(conn)

	h.mu.Lock()
	h.connections[playerConn] = true
	h.mu.Unlock()

	log.Printf("[Network:WSConnect] new connection")

	go h.writePump(playerConn)
	go h.readPump(playerConn)
}

// readPump 读取客户端消息
func (h *Handler) readPump(pc *WsPlayerConn) {
	defer func() {
		pc.wsConn.(*ws.Conn).Close()
		h.mu.Lock()
		delete(h.connections, pc)
		h.mu.Unlock()
		if pc.RoomID != "" && pc.PlayerID > 0 {
			h.Manager.PlayerDisconnected(pc.RoomID, pc.PlayerID)
		}
		log.Printf("[Network:WSDisconnect] player=%d room=%s", pc.PlayerID, pc.RoomID)
	}()

	for {
		_, message, err := pc.wsConn.(*ws.Conn).ReadMessage()
		if err != nil {
			if ws.IsUnexpectedCloseError(err, ws.CloseGoingAway, ws.CloseNormalClosure) {
				log.Printf("[Network:WSReadError] err=%v", err)
			}
			break
		}

		msg, err := ParseClientMessage(message)
		if err != nil {
			log.Printf("[Network:WSParseError] err=%v", err)
			pc.SendError("消息格式错误")
			continue
		}

		h.dispatchMessage(pc, msg)
	}
}

// writePump 向客户端发送消息
func (h *Handler) writePump(pc *WsPlayerConn) {
	defer pc.wsConn.(*ws.Conn).Close()

	for {
		message, ok := <-pc.Send
		if !ok {
			pc.wsConn.(*ws.Conn).WriteMessage(ws.CloseMessage, []byte{})
			return
		}

		if err := pc.wsConn.(*ws.Conn).WriteMessage(ws.TextMessage, message); err != nil {
			log.Printf("[Network:WSWriteError] err=%v", err)
			return
		}
	}
}

// dispatchMessage 消息路由分发
func (h *Handler) dispatchMessage(pc *WsPlayerConn, msg *ClientMessage) {
	log.Printf("[Network:Dispatch] type=%s room=%s player=%d", msg.Type, msg.RoomID, pc.PlayerID)

	switch msg.Type {
	case MsgCreateRoom:
		h.handleCreateRoom(pc, msg)
	case MsgJoinRoom:
		h.handleJoinRoom(pc, msg)
	case MsgLeaveRoom:
		h.handleLeaveRoom(pc, msg)
	case MsgReady:
		h.handleReady(pc, msg)
	case MsgStartGame:
		h.handleStartGame(pc, msg)
	case MsgPlayCard:
		h.handlePlayCard(pc, msg)
	case MsgUseSkill:
		h.handleUseSkill(pc, msg)
	case MsgCancel:
		h.handleCancel(pc, msg)
	case MsgSelectCards:
		h.handleSelectCards(pc, msg)
	case MsgSelectTarget:
		h.handleSelectTarget(pc, msg)
	case MsgChat:
		h.handleChat(pc, msg)
	default:
		pc.SendError("未知消息类型: " + msg.Type)
	}
}

func (h *Handler) handleCreateRoom(pc *WsPlayerConn, msg *ClientMessage) {
	var config room.RoomConfig
	if msg.Data != nil {
		json.Unmarshal(msg.Data, &config)
	}
	if config.PlayerName == "" {
		config.PlayerName = "玩家"
	}
	roomID := h.Manager.CreateRoom(config)
	pc.RoomID = roomID
	err := h.Manager.JoinRoom(roomID, pc.PlayerConn, config.PlayerName)
	if err != nil {
		pc.SendError(err.Error())
		return
	}

	// 单机模式（fill_with_ai）：直接开始游戏，不等客户端再发 start_game
	if config.FillWithAI {
		h.Manager.StartGame(roomID, pc.PlayerID)
	}
}

func (h *Handler) handleJoinRoom(pc *WsPlayerConn, msg *ClientMessage) {
	var payload struct {
		RoomID string `json:"room_id"`
		Name   string `json:"name"`
	}
	if msg.Data != nil {
		json.Unmarshal(msg.Data, &payload)
	}
	if payload.Name == "" {
		payload.Name = "玩家"
	}
	pc.RoomID = payload.RoomID
	err := h.Manager.JoinRoom(payload.RoomID, pc.PlayerConn, payload.Name)
	if err != nil {
		pc.SendError(err.Error())
		return
	}
}

func (h *Handler) handleLeaveRoom(pc *WsPlayerConn, msg *ClientMessage) {
	if pc.RoomID != "" {
		h.Manager.LeaveRoom(pc.RoomID, pc.PlayerID)
		pc.RoomID = ""
		pc.PlayerID = 0
	}
}

func (h *Handler) handleReady(pc *WsPlayerConn, msg *ClientMessage) {
	if pc.RoomID == "" {
		pc.SendError("不在任何房间中")
		return
	}
	h.Manager.PlayerReady(pc.RoomID, pc.PlayerID)
}

func (h *Handler) handleStartGame(pc *WsPlayerConn, msg *ClientMessage) {
	if pc.RoomID == "" {
		pc.SendError("不在任何房间中")
		return
	}
	h.Manager.StartGame(pc.RoomID, pc.PlayerID)
}

func (h *Handler) handlePlayCard(pc *WsPlayerConn, msg *ClientMessage) {
	if pc.RoomID == "" {
		log.Printf("[Handler:PlayCard] no room, player=%d", pc.PlayerID)
		return
	}
	var payload struct {
		CardIDs []int `json:"card_ids"`
		Targets []int `json:"targets"`
	}
	if msg.Data != nil {
		json.Unmarshal(msg.Data, &payload)
	}
	log.Printf("[Handler:PlayCard] room=%s player=%d card_ids=%v targets=%v", pc.RoomID, pc.PlayerID, payload.CardIDs, payload.Targets)
	h.Manager.PlayCard(pc.RoomID, pc.PlayerID, payload.CardIDs, payload.Targets)
}

func (h *Handler) handleUseSkill(pc *WsPlayerConn, msg *ClientMessage) {
	if pc.RoomID == "" {
		return
	}
	var payload struct {
		SkillName string `json:"skill"`
		Targets   []int  `json:"targets"`
	}
	if msg.Data != nil {
		json.Unmarshal(msg.Data, &payload)
	}
	h.Manager.UseSkill(pc.RoomID, pc.PlayerID, payload.SkillName, payload.Targets)
}

func (h *Handler) handleCancel(pc *WsPlayerConn, msg *ClientMessage) {
	if pc.RoomID == "" {
		return
	}
	h.Manager.CancelAction(pc.RoomID, pc.PlayerID)
}

func (h *Handler) handleSelectCards(pc *WsPlayerConn, msg *ClientMessage) {
	if pc.RoomID == "" {
		return
	}
	var payload struct {
		CardIDs []int `json:"card_ids"`
	}
	if msg.Data != nil {
		json.Unmarshal(msg.Data, &payload)
	}
	h.Manager.SelectCards(pc.RoomID, pc.PlayerID, payload.CardIDs)
}

func (h *Handler) handleSelectTarget(pc *WsPlayerConn, msg *ClientMessage) {
	if pc.RoomID == "" {
		return
	}
	var payload struct {
		TargetID int `json:"target_id"`
	}
	if msg.Data != nil {
		json.Unmarshal(msg.Data, &payload)
	}
	h.Manager.SelectTarget(pc.RoomID, pc.PlayerID, payload.TargetID)
}

func (h *Handler) handleChat(pc *WsPlayerConn, msg *ClientMessage) {
	if pc.RoomID == "" {
		return
	}
	var payload struct {
		Text string `json:"text"`
	}
	if msg.Data != nil {
		json.Unmarshal(msg.Data, &payload)
	}
	h.Manager.ChatMessage(pc.RoomID, pc.PlayerID, payload.Text)
}
