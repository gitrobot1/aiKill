package main

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

type Bot struct {
	Name     string
	Conn     *websocket.Conn
	RoomID   string
	MyID     int
	MySeat   int
	Hand     []cardInfo
	HP       int
	Prompt   string
	Targets  []targetInfo
	TurnSeat int
	Over     bool
	Done     chan struct{}
	lastSend time.Time
	triedIDs map[int]bool
	seenLogs map[string]bool // 已打印过的 game_log 条目
}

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
	log.Println("=== 双人对杀 ===")

	bot1 := &Bot{Name: "BotA", Done: make(chan struct{}), seenLogs: make(map[string]bool)}
	bot2 := &Bot{Name: "BotB", Done: make(chan struct{}), seenLogs: make(map[string]bool)}

	var err error
	bot1.Conn, _, err = websocket.DefaultDialer.Dial("ws://localhost:8091/ws", nil)
	if err != nil { log.Fatalf("BotA 连接失败: %v", err) }
	defer bot1.Conn.Close()
	bot2.Conn, _, err = websocket.DefaultDialer.Dial("ws://localhost:8091/ws", nil)
	if err != nil { log.Fatalf("BotB 连接失败: %v", err) }
	defer bot2.Conn.Close()

	send(bot1.Conn, "create_room", map[string]interface{}{
		"player_name":  "BotA",
		"mode":         "1v1",
		"fill_with_ai": false,
	})
	roomID := waitRoomUpdate(bot1)
	bot1.RoomID = roomID
	send(bot2.Conn, "join_room", map[string]interface{}{
		"room_id": roomID,
		"name":    "BotB",
	})
	bot2.RoomID = roomID

	time.Sleep(300 * time.Millisecond)
	send(bot1.Conn, "ready", nil)
	send(bot2.Conn, "ready", nil)
	time.Sleep(300 * time.Millisecond)
	send(bot1.Conn, "start_game", nil)
	log.Println("游戏开始！")

	go readLoop(bot1)
	go readLoop(bot2)

	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-bot1.Done:
			log.Printf("🏆 BotB 获胜")
			return
		case <-bot2.Done:
			log.Printf("🏆 BotA 获胜")
			return
		case <-ticker.C:
			processBot(bot1)
			processBot(bot2)
		}
	}
}

func processBot(bot *Bot) {
	if bot.Over || bot.HP <= 0 || bot.TurnSeat != bot.MySeat {
		return
	}
	if time.Since(bot.lastSend) < 400*time.Millisecond {
		return
	}
	switch bot.Prompt {
	case "play_card":
		autoPlayCard(bot)
	case "discard":
		autoDiscard(bot)
	}
}

func autoPlayCard(bot *Bot) {
	log.Printf("[%s] 手牌:%d 已试:%d HP:%d", bot.Name, len(bot.Hand), len(bot.triedIDs), bot.HP)
	if len(bot.Hand) == 0 {
		log.Printf("[%s] 无手牌，结束 (HP:%d)", bot.Name, bot.HP)
		send(bot.Conn, "cancel", nil)
		bot.triedIDs = nil // 清空
		return
	}

	card := pickCard(bot)
	if card == nil {
		log.Printf("[%s] 无可出牌，结束 (HP:%d)", bot.Name, bot.HP)
		send(bot.Conn, "cancel", nil)
		bot.triedIDs = nil // 清空，避免下次看到旧状态
		return
	}

	targetID := 0
	if card.NeedsTarget && len(bot.Targets) > 0 {
		targetID = bot.Targets[0].ID
		log.Printf("[%s] %s%s%d → 对方", bot.Name, card.Suit, card.Name, card.Number)
	} else {
		log.Printf("[%s] %s%s%d", bot.Name, card.Suit, card.Name, card.Number)
	}

	send(bot.Conn, "play_card", map[string]interface{}{
		"card_ids": []int{card.ID},
		"targets":  []int{targetID},
	})
	if bot.triedIDs == nil {
		bot.triedIDs = make(map[int]bool)
	}
	bot.triedIDs[card.ID] = true
	bot.lastSend = time.Now()
}

func pickCard(bot *Bot) *cardInfo {
	// 优先级：顺手/过河 > 无中 > 延迟 > AOE > 装备 > 酒 > 杀 > 其他锦囊 > 其他
	priorities := [][]string{
		{"顺手牵羊", "过河拆桥"},
		{"无中生有"},
		{"乐不思蜀", "兵粮寸断", "闪电"},
		{"南蛮入侵", "万箭齐发"},
		{}, // 装备（isEquip）
		{"酒"},
		{"杀"},
	}

	for _, names := range priorities {
		if len(names) == 0 {
			// 装备
			for i := range bot.Hand {
				if !bot.triedIDs[bot.Hand[i].ID] && isEquip(bot.Hand[i].Name) {
					return &bot.Hand[i]
				}
			}
		} else {
			for i := range bot.Hand {
				if bot.triedIDs[bot.Hand[i].ID] {
					continue
				}
				for _, n := range names {
					if bot.Hand[i].Name == n {
						// 杀需要目标
						if n == "杀" && len(bot.Targets) == 0 {
							continue
						}
						return &bot.Hand[i]
					}
				}
			}
		}
	}
	// 其他锦囊（需要目标）
	for i := range bot.Hand {
		if !bot.triedIDs[bot.Hand[i].ID] && bot.Hand[i].NeedsTarget && len(bot.Targets) > 0 {
			return &bot.Hand[i]
		}
	}
	// 其他不需要目标的
	for i := range bot.Hand {
		if !bot.triedIDs[bot.Hand[i].ID] && !bot.Hand[i].NeedsTarget {
			return &bot.Hand[i]
		}
	}
	return nil
}

func autoDiscard(bot *Bot) {
	if len(bot.Hand) == 0 {
		return
	}
	minIdx := 0
	for i := range bot.Hand {
		if bot.Hand[i].Number < bot.Hand[minIdx].Number {
			minIdx = i
		}
	}
	log.Printf("[%s] 弃牌: %s%s%d", bot.Name, bot.Hand[minIdx].Suit, bot.Hand[minIdx].Name, bot.Hand[minIdx].Number)
	send(bot.Conn, "select_cards", map[string]interface{}{
		"card_ids": []int{bot.Hand[minIdx].ID},
	})
	bot.lastSend = time.Now()
}

func isEquip(name string) bool {
	switch name {
	case "诸葛连弩", "青釭剑", "丈八蛇矛", "贯石斧", "青龙偃月刀",
		"雌雄双股剑", "寒冰剑", "方天画戟", "麒麟弓",
		"八卦阵", "仁王盾",
		"的卢", "绝影", "爪黄飞电", "骅骝",
		"大宛", "紫骍", "赤兔":
		return true
	}
	return false
}

func waitRoomUpdate(bot *Bot) string {
	for {
		_, raw, _ := bot.Conn.ReadMessage()
		var msg struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		json.Unmarshal(raw, &msg)
		if msg.Type == "room_update" {
			var data struct{ RoomID string `json:"room_id"` }
			json.Unmarshal(msg.Data, &data)
			return data.RoomID
		}
	}
}

func readLoop(bot *Bot) {
	for {
		_, raw, err := bot.Conn.ReadMessage()
		if err != nil {
			return
		}
		var msg struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		json.Unmarshal(raw, &msg)
		switch msg.Type {
		case "state_sync":
			var state struct {
				Phase    string `json:"phase"`
				TurnSeat int    `json:"turn_seat"`
				MyID     int    `json:"my_id"`
				MyHand   []cardInfo `json:"my_hand"`
				GameLog  []string `json:"game_log"`
				Players  []struct {
					ID   int    `json:"id"`
					Name string `json:"name"`
					Seat int    `json:"seat"`
					HP   int    `json:"hp"`
				} `json:"players"`
				Prompt *struct {
					Type    string `json:"type"`
					Options []struct {
						Targets []targetInfo `json:"targets"`
					} `json:"options"`
				} `json:"prompt"`
			}
			json.Unmarshal(msg.Data, &state)

			// 打印新的 game_log 条目
			for _, entry := range state.GameLog {
				if !bot.seenLogs[entry] {
					log.Printf("  %s", entry)
					bot.seenLogs[entry] = true
				}
			}

			// 回合变化 → 重置 triedIDs + 打印分隔线
			if bot.TurnSeat != 0 && bot.TurnSeat != state.TurnSeat {
				bot.triedIDs = make(map[int]bool)
				log.Printf("━━━ %s 回合结束 (HP:%d/%d) ━━━", bot.Name, bot.HP, 4)
			}
			bot.TurnSeat = state.TurnSeat
			bot.MyID = state.MyID
			bot.Hand = state.MyHand
			for _, p := range state.Players {
				if p.ID == state.MyID {
					bot.MySeat = p.Seat
					bot.HP = p.HP
				}
			}
			if state.Prompt != nil {
				bot.Prompt = state.Prompt.Type
				if len(state.Prompt.Options) > 0 {
					bot.Targets = state.Prompt.Options[0].Targets
				}
			} else {
				bot.Prompt = ""
				bot.Targets = nil
			}
		case "game_over":
			var o struct{ Message string `json:"message"` }
			json.Unmarshal(msg.Data, &o)
			log.Printf("🏆 %s", o.Message)
			bot.Over = true
			close(bot.Done)
		}
	}
}

func send(conn *websocket.Conn, msgType string, data interface{}) {
	msg := map[string]interface{}{"type": msgType}
	if data != nil {
		msg["data"] = data
	}
	b, _ := json.Marshal(msg)
	conn.WriteMessage(websocket.TextMessage, b)
}
