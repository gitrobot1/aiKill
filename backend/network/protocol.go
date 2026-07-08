package network

import (
	"encoding/json"
	"log"

	"aiKill/backend/engine"
)

// ============================================================
// WebSocket 消息协议
// 客户端 ↔ 服务端 JSON 通信
// ============================================================

// ClientMessage 客户端发来的消息
type ClientMessage struct {
	Type    string                 `json:"type"`
	Data    json.RawMessage        `json:"data,omitempty"`
	RoomID  string                 `json:"room_id,omitempty"`
	Payload map[string]interface{} `json:"-"`
}

// ParseClientMessage 解析客户端消息
func ParseClientMessage(raw []byte) (*ClientMessage, error) {
	var msg ClientMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		return nil, err
	}
	if msg.Data != nil {
		var payload map[string]interface{}
		if err := json.Unmarshal(msg.Data, &payload); err == nil {
			msg.Payload = payload
		}
	}
	return &msg, nil
}

// ============================================================
// 消息类型常量
// ============================================================

const (
	MsgCreateRoom  = "create_room"
	MsgJoinRoom    = "join_room"
	MsgLeaveRoom   = "leave_room"
	MsgReady       = "ready"
	MsgStartGame   = "start_game"
	MsgPlayCard    = "play_card"
	MsgUseSkill    = "use_skill"
	MsgCancel      = "cancel"
	MsgSelectTarget = "select_target"
	MsgSelectCards = "select_cards"
	MsgChat        = "chat"

	MsgStateSync   = "state_sync"
	MsgEvent       = "event"
	MsgPrompt      = "prompt"
	MsgRoomUpdate  = "room_update"
	MsgChatMessage = "chat_message"
	MsgError       = "error"
	MsgGameOver    = "game_over"
)

// ============================================================
// 玩家 WebSocket 连接（封装 engine.PlayerConn）
// ============================================================

// WsPlayerConn 扩展引擎的 PlayerConn，添加实际的 WebSocket 操作
type WsPlayerConn struct {
	*engine.PlayerConn
	wsConn interface{ WriteMessage(int, []byte) error; Close() error }
}

// NewWsPlayerConn 创建 WebSocket 玩家连接
func NewWsPlayerConn(wsConn interface{ WriteMessage(int, []byte) error; Close() error }) *WsPlayerConn {
	pc := &engine.PlayerConn{
		Send: make(chan []byte, 64),
	}
	return &WsPlayerConn{
		PlayerConn: pc,
		wsConn:     wsConn,
	}
}

// SendMessage 发送消息给客户端
func (pc *WsPlayerConn) SendMessage(msg engine.ServerMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("[Network:SendMessage] marshal error err=%v", err)
		return
	}
	select {
	case pc.Send <- data:
	default:
		log.Printf("[Network:SendMessage] send channel full player=%d", pc.PlayerID)
	}
}

// SendStateSync 发送状态同步
func (pc *WsPlayerConn) SendStateSync(state interface{}) {
	pc.SendMessage(engine.ServerMessage{Type: MsgStateSync, Data: state})
}

// SendPrompt 发送交互提示
func (pc *WsPlayerConn) SendPrompt(prompt interface{}) {
	pc.SendMessage(engine.ServerMessage{Type: MsgPrompt, Data: prompt})
}

// SendEvent 发送游戏事件
func (pc *WsPlayerConn) SendEvent(event interface{}) {
	pc.SendMessage(engine.ServerMessage{Type: MsgEvent, Data: event})
}

// SendError 发送错误消息
func (pc *WsPlayerConn) SendError(message string) {
	pc.SendMessage(engine.ServerMessage{
		Type: MsgError,
		Data: map[string]string{"message": message},
	})
}
