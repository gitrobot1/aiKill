package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/gorilla/websocket"
)

var conn *websocket.Conn

func main() {
	log.SetFlags(0)
	fmt.Println("=== aiKill CLI 测试客户端 ===")
	fmt.Println()

	// 连接 WebSocket
	var err error
	url := "ws://localhost:8091/ws"
	conn, _, err = websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer conn.Close()

	fmt.Println("✓ 已连接到服务器")
	fmt.Println()

	// 输入昵称
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("昵称: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	if name == "" {
		name = "测试玩家"
	}

	// 创建房间（1v1 单机）
	createRoom(name, "1v1")
	fmt.Printf("✓ 创建房间: %s (1v1 单机模式)\n", name)

	// 读取消息循环
	go readMessages()

	// 交互循环
	fmt.Println()
	fmt.Println("命令: play <卡牌ID> [目标ID] | end | quit")
	fmt.Println()

	for {
		fmt.Print("> ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		switch {
		case line == "quit" || line == "exit":
			fmt.Println("退出")
			return
		case line == "end":
			send("cancel", nil)
			fmt.Println("→ 结束出牌")
		case strings.HasPrefix(line, "play"):
			parts := strings.Fields(line)
			if len(parts) < 2 {
				fmt.Println("用法: play <卡牌ID> [目标ID]")
				continue
			}
			cardID, _ := strconv.Atoi(parts[1])
			targetID := 0
			if len(parts) >= 3 {
				targetID, _ = strconv.Atoi(parts[2])
			}
			send("play_card", map[string]interface{}{
				"card_ids": []int{cardID},
				"targets":  []int{targetID},
			})
			fmt.Printf("→ 出牌: card=%d target=%d\n", cardID, targetID)
		default:
			fmt.Println("未知命令. 可用: play <卡牌ID> [目标ID] | end | quit")
		}
	}
}

func createRoom(name, mode string) {
	send("create_room", map[string]interface{}{
		"player_name":  name,
		"mode":         mode,
		"fill_with_ai": true,
	})
}

func send(msgType string, data interface{}) {
	msg := map[string]interface{}{
		"type": msgType,
	}
	if data != nil {
		msg["data"] = data
	}
	b, _ := json.Marshal(msg)
	conn.WriteMessage(websocket.TextMessage, b)
}

func readMessages() {
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			log.Printf("读取消息失败: %v", err)
			return
		}

		var msg struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "state_sync":
			handleStateSync(msg.Data)
		case "room_update":
			handleRoomUpdate(msg.Data)
		case "error":
			var errData struct{ Message string `json:"message"` }
			json.Unmarshal(msg.Data, &errData)
			fmt.Printf("❌ 错误: %s\n", errData.Message)
		case "game_over":
			var overData struct {
				Winner  string `json:"winner"`
				Message string `json:"message"`
			}
			json.Unmarshal(msg.Data, &overData)
			fmt.Printf("\n🏆 游戏结束: %s\n", overData.Message)
		}
	}
}

func handleStateSync(data json.RawMessage) {
	var state struct {
		Phase      string `json:"phase"`
		TurnSeat   int    `json:"turn_seat"`
		RoundNum   int    `json:"round_number"`
		DrawCount  int    `json:"draw_count"`
		DiscardCnt int    `json:"discard_count"`
		MyID       int    `json:"my_id"`
		MyRole     string `json:"my_role"`
		MyHand     []struct {
			ID     int    `json:"id"`
			Name   string `json:"name"`
			Suit   string `json:"suit"`
			Number int    `json:"number"`
		} `json:"my_hand"`
		Players []struct {
			ID               int    `json:"id"`
			Name             string `json:"name"`
			Seat             int    `json:"seat"`
			HP               int    `json:"hp"`
			MaxHP            int    `json:"max_hp"`
			HandCount        int    `json:"hand_count"`
			EquipWeapon      string `json:"equip_weapon"`
			EquipArmor       string `json:"equip_armor"`
			EquipPlusHorse   string `json:"equip_plus_horse"`
			EquipMinusHorse  string `json:"equip_minus_horse"`
			Chained          bool   `json:"chained"`
		} `json:"players"`
		Prompt *struct {
			Type    string `json:"type"`
			Message string `json:"message"`
			Options []struct {
				Cards   []struct {
					ID          int    `json:"id"`
					Name        string `json:"name"`
					Suit        string `json:"suit"`
					Number      int    `json:"number"`
					NeedsTarget bool   `json:"needs_target"`
				} `json:"cards"`
				Targets []struct {
					ID   int    `json:"id"`
					Name string `json:"name"`
				} `json:"targets"`
			} `json:"options"`
		} `json:"prompt"`
	}
	json.Unmarshal(data, &state)

	fmt.Println()
	fmt.Printf("━━━ 第%d轮 ━━━ %s ━━━\n", state.RoundNum, state.Phase)

	// 显示其他玩家
	for _, p := range state.Players {
		if p.ID == state.MyID {
			continue
		}
		status := ""
		if p.Seat == state.TurnSeat {
			status = " ← 当前回合"
		}
		fmt.Printf("  [%s] 座%d HP:%d/%d 手牌:%d %s%s\n",
			p.Name, p.Seat+1, p.HP, p.MaxHP, p.HandCount,
			equipStr(p.EquipWeapon, p.EquipArmor, p.EquipPlusHorse, p.EquipMinusHorse),
			status)
	}

	// 显示自己
	me := findMe(state.Players, state.MyID)
	if me != nil {
		fmt.Printf("\n  你 [%s] 座%d HP:%d/%d 身份:%s\n",
			me.Name, me.Seat+1, me.HP, me.MaxHP, state.MyRole)
		fmt.Printf("  装备: %s\n", equipStr(me.EquipWeapon, me.EquipArmor, me.EquipPlusHorse, me.EquipMinusHorse))
	}

	// 显示手牌
	if len(state.MyHand) > 0 {
		fmt.Print("  手牌: ")
		for i, c := range state.MyHand {
			fmt.Printf("[ID:%d %s%s%d]", c.ID, c.Suit, c.Name, c.Number)
			if i < len(state.MyHand)-1 {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}

	// 显示可选目标
	if state.Prompt != nil && len(state.Prompt.Options) > 0 {
		opts := state.Prompt.Options[0]
		if len(opts.Targets) > 0 {
			fmt.Print("  可选目标: ")
			for i, t := range opts.Targets {
				fmt.Printf("[%d:%s]", t.ID, t.Name)
				if i < len(opts.Targets)-1 {
					fmt.Print(" ")
				}
			}
			fmt.Println()
		}
		if state.Prompt.Message != "" {
			fmt.Printf("  提示: %s\n", state.Prompt.Message)
		}
	}

	fmt.Println()
}

func handleRoomUpdate(data json.RawMessage) {
	var room struct {
		RoomID  string `json:"room_id"`
		Players []struct {
			Name  string `json:"name"`
			Seat  int    `json:"seat"`
			Ready bool   `json:"ready"`
			IsAI  bool   `json:"is_ai"`
		} `json:"players"`
		Started bool `json:"started"`
	}
	json.Unmarshal(data, &room)
	fmt.Printf("房间: %s (已开始: %v)\n", room.RoomID, room.Started)
	for _, p := range room.Players {
		aiTag := ""
		if p.IsAI {
			aiTag = " [AI]"
		}
		fmt.Printf("  座%d: %s%s\n", p.Seat+1, p.Name, aiTag)
	}
}

func findMe(players []struct {
	ID               int    `json:"id"`
	Name             string `json:"name"`
	Seat             int    `json:"seat"`
	HP               int    `json:"hp"`
	MaxHP            int    `json:"max_hp"`
	HandCount        int    `json:"hand_count"`
	EquipWeapon      string `json:"equip_weapon"`
	EquipArmor       string `json:"equip_armor"`
	EquipPlusHorse   string `json:"equip_plus_horse"`
	EquipMinusHorse  string `json:"equip_minus_horse"`
	Chained          bool   `json:"chained"`
}, myID int) *struct {
	ID               int    `json:"id"`
	Name             string `json:"name"`
	Seat             int    `json:"seat"`
	HP               int    `json:"hp"`
	MaxHP            int    `json:"max_hp"`
	HandCount        int    `json:"hand_count"`
	EquipWeapon      string `json:"equip_weapon"`
	EquipArmor       string `json:"equip_armor"`
	EquipPlusHorse   string `json:"equip_plus_horse"`
	EquipMinusHorse  string `json:"equip_minus_horse"`
	Chained          bool   `json:"chained"`
} {
	for i := range players {
		if players[i].ID == myID {
			return &players[i]
		}
	}
	return nil
}

func equipStr(weapon, armor, plus, minus string) string {
	parts := []string{}
	if weapon != "" {
		parts = append(parts, "⚔"+weapon)
	}
	if armor != "" {
		parts = append(parts, "🛡"+armor)
	}
	if plus != "" {
		parts = append(parts, "+1马")
	}
	if minus != "" {
		parts = append(parts, "-1马")
	}
	if len(parts) == 0 {
		return ""
	}
	return " " + strings.Join(parts, " ")
}
