package main

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

var conn *websocket.Conn
var myID int
var currentPhase string
var handCards []cardInfo
var promptType string
var targets []targetInfo
var done chan bool
var totalPlays int

type cardInfo struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Suit        string `json:"suit"`
	Number      int    `json:"number"`
	NeedsTarget bool   `json:"needs_target"`
}

type targetInfo struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	log.SetFlags(log.Ltime)
	log.Println("=== aiKill 自动测试 ===")

	var err error
	conn, _, err = websocket.DefaultDialer.Dial("ws://localhost:8091/ws", nil)
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer conn.Close()

	done = make(chan bool)

	send("create_room", map[string]interface{}{
		"player_name":  "AutoBot",
		"mode":         "1v1",
		"fill_with_ai": true,
	})

	go readLoop()

	select {
	case <-done:
		log.Printf("测试完成，共出牌 %d 次", totalPlays)
	case <-time.After(120 * time.Second):
		log.Printf("超时，共出牌 %d 次", totalPlays)
	}
}

func readLoop() {
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			log.Printf("读取失败: %v", err)
			done <- true
			return
		}

		var msg struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		json.Unmarshal(raw, &msg)

		switch msg.Type {
		case "state_sync":
			handleStateSync(msg.Data)
		case "error":
			var e struct{ Message string `json:"message"` }
			json.Unmarshal(msg.Data, &e)
			log.Printf("❌ %s", e.Message)
		case "game_over":
			var o struct {
				Winner  string `json:"winner"`
				Message string `json:"message"`
			}
			json.Unmarshal(msg.Data, &o)
			log.Printf("🏆 %s", o.Message)
			done <- true
		}
	}
}

func handleStateSync(data json.RawMessage) {
	var state struct {
		Phase    string `json:"phase"`
		TurnSeat int    `json:"turn_seat"`
		MyID     int    `json:"my_id"`
		MyHand   []cardInfo `json:"my_hand"`
		Players  []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
			Seat int    `json:"seat"`
			HP   int    `json:"hp"`
		} `json:"players"`
		Prompt *struct {
			Type    string `json:"type"`
			Message string `json:"message"`
			Options []struct {
				Cards   []cardInfo   `json:"cards"`
				Targets []targetInfo `json:"targets"`
			} `json:"options"`
		} `json:"prompt"`
	}
	json.Unmarshal(data, &state)

	myID = state.MyID
	currentPhase = state.Phase
	handCards = state.MyHand

	if state.Prompt != nil {
		promptType = state.Prompt.Type
		if len(state.Prompt.Options) > 0 {
			targets = state.Prompt.Options[0].Targets
		}
	} else {
		promptType = ""
		targets = nil
	}

	// 只在人类回合处理
	if state.TurnSeat != findMySeat(state.Players, state.MyID) {
		return
	}

	autoPlay()
}

func findMySeat(players []struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Seat int    `json:"seat"`
	HP   int    `json:"hp"`
}, myID int) int {
	for _, p := range players {
		if p.ID == myID {
			return p.Seat
		}
	}
	return -1
}

func autoPlay() {
	switch promptType {
	case "play_card":
		autoPlayCard()
	case "discard":
		autoDiscard()
	}
}

func autoPlayCard() {
	if len(handCards) == 0 {
		log.Printf("→ 结束出牌（无手牌），已出 %d 次", totalPlays)
		send("cancel", nil)
		return
	}

	// 按顺序测试每种牌型：先出需要目标的牌（验证目标选择），再出不需要目标的牌
	// 分类出牌
	card := pickNextCard()
	if card == nil {
		log.Printf("→ 结束出牌（无可出牌），已出 %d 次", totalPlays)
		send("cancel", nil)
		return
	}

	var targetID int
	needsTarget := card.NeedsTarget

	if needsTarget && len(targets) > 0 {
		targetID = targets[0].ID
		log.Printf("→ [%d] 出牌: %s (ID:%d) 目标:%d", totalPlays+1, card.Name, card.ID, targetID)
	} else {
		log.Printf("→ [%d] 出牌: %s (ID:%d) 无目标", totalPlays+1, card.Name, card.ID)
	}

	totalPlays++

	// 延迟一下避免太快
	time.Sleep(100 * time.Millisecond)

	send("play_card", map[string]interface{}{
		"card_ids": []int{card.ID},
		"targets":  []int{targetID},
	})
}

// pickNextCard 按顺序选牌：先选需要目标的牌（锦囊/杀），再选不需要目标的牌（装备/桃）
func pickNextCard() *cardInfo {
	if len(handCards) == 0 {
		return nil
	}

	// 1. 优先选需要目标的牌（测试目标选择流程）
	for i := range handCards {
		if handCards[i].NeedsTarget && len(targets) > 0 {
			return &handCards[i]
		}
	}

	// 2. 选不需要目标的牌
	for i := range handCards {
		if !handCards[i].NeedsTarget {
			return &handCards[i]
		}
	}

	// 3. 需要目标但没可选目标 → 结束
	return nil
}

func autoDiscard() {
	if len(handCards) == 0 {
		return
	}
	// 弃点数最小的牌
	minIdx := 0
	for i := range handCards {
		if handCards[i].Number < handCards[minIdx].Number {
			minIdx = i
		}
	}
	log.Printf("→ 弃牌: %s (ID:%d)", handCards[minIdx].Name, handCards[minIdx].ID)

	time.Sleep(100 * time.Millisecond)

	send("select_cards", map[string]interface{}{
		"card_ids": []int{handCards[minIdx].ID},
	})
}

func send(msgType string, data interface{}) {
	msg := map[string]interface{}{"type": msgType}
	if data != nil {
		msg["data"] = data
	}
	b, _ := json.Marshal(msg)
	conn.WriteMessage(websocket.TextMessage, b)
}
