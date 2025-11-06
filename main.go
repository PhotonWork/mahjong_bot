// main.go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"mahjong_bot/commands"
	"mahjong_bot/data"
)

var (
	httpClient = &http.Client{Timeout: 30 * time.Second}
	
	// Token 配置
	wsToken  = "yU||m$2e[ou4%wOm"
	httpToken = "&,psaiIHeWz>SxQz"
	
	// WebSocket 连接
	wsConn *websocket.Conn
	
	// 机器人自己的ID
	botSelfID int64 = 107831892
)

// 发送群消息的请求结构
type GroupMessageRequest struct {
	GroupID string        `json:"group_id"`
	Message []interface{} `json:"message"`
}

// WebSocket消息结构 (根据实际消息格式调整)
type WSMessage struct {
	SelfID      int64  `json:"self_id"`
	UserID      int64  `json:"user_id"`
	Time        int64  `json:"time"`
	MessageID   int64  `json:"message_id"`
	MessageSeq  int64  `json:"message_seq"`
	RealID      int64  `json:"real_id"`
	MessageType string `json:"message_type"`
	Sender      struct {
		UserID   int64  `json:"user_id"`
		Nickname string `json:"nickname"`
		Card     string `json:"card"`
		Role     string `json:"role"`
	} `json:"sender"`
	RawMessage string `json:"raw_message"`
	SubType    string `json:"sub_type"`
	Message    []struct {
		Type string `json:"type"`
		Data struct {
			QQ   string `json:"qq,omitempty"`
			Text string `json:"text,omitempty"`
		} `json:"data"`
	} `json:"message"`
	PostType  string `json:"post_type"`
	GroupID   int64  `json:"group_id"`
	GroupName string `json:"group_name"`
}

// 发送群消息到机器人框架的HTTP服务器
func sendGroupMessage(groupID int64, message string) error {
	// 构建消息数组
	messageSegments := []interface{}{
		map[string]interface{}{
			"type": "text",
			"data": map[string]string{
				"text": message,
			},
		},
	}

	request := GroupMessageRequest{
		GroupID: fmt.Sprintf("%d", groupID),
		Message: messageSegments,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %v", err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequest(
		"POST", 
		"http://127.0.0.1:3000/send_group_msg", 
		bytes.NewReader(jsonData),
	)
	if err != nil {
		return fmt.Errorf("创建HTTP请求失败: %v", err)
	}
	
	// 添加 Authorization Header
	req.Header.Set("Authorization", "Bearer "+httpToken)
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("发送HTTP请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP请求返回错误状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	log.Printf("成功发送消息到群 %d: %s", groupID, message)
	return nil
}

// 连接到机器人框架的WebSocket服务器
func connectToWebSocket() error {
	// 构建带token的WebSocket URL (仍然使用查询参数)
	wsURL := fmt.Sprintf("ws://127.0.0.1:3001/?access_token=%s", wsToken)
	
	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}
	
	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		return fmt.Errorf("连接WebSocket服务器失败: %v", err)
	}
	
	wsConn = conn
	log.Println("成功连接到机器人框架的WebSocket服务器")
	return nil
}

// 监听WebSocket消息
func listenWebSocket() {
	defer func() {
		if wsConn != nil {
			wsConn.Close()
		}
	}()

	for {
		if wsConn == nil {
			log.Println("WebSocket连接不存在，尝试重新连接...")
			if err := connectToWebSocket(); err != nil {
				log.Printf("重新连接失败: %v，5秒后重试", err)
				time.Sleep(5 * time.Second)
				continue
			}
		}

		_, messageBytes, err := wsConn.ReadMessage()
		if err != nil {
			log.Printf("读取WebSocket消息失败: %v", err)
			wsConn = nil
			time.Sleep(5 * time.Second)
			continue
		}

		// 解析消息
		var message WSMessage
		if err := json.Unmarshal(messageBytes, &message); err != nil {
			log.Printf("解析WebSocket消息失败: %v", err)
			continue
		}

		// 只处理群消息
		if message.PostType == "message" && message.MessageType == "group" {
			log.Printf("收到群消息: 群号=%d, 用户=%d, 原始消息=%s", 
				message.GroupID, message.UserID, message.RawMessage)
			
			go handleGroupMessage(&message)
		}
	}
}

// 检查消息是否@了机器人
func isMentionedBot(message *WSMessage) bool {
	for _, msgSegment := range message.Message {
		if msgSegment.Type == "at" {
			// 检查at的QQ号是否等于机器人自己的ID
			if msgSegment.Data.QQ != "" {
				atQQ, err := strconv.ParseInt(msgSegment.Data.QQ, 10, 64)
				if err == nil && atQQ == botSelfID {
					return true
				}
			}
		}
	}
	return false
}

// 提取消息中的纯文本内容（去除@机器人的部分）
func extractTextContent(message *WSMessage) string {
	var textParts []string
	
	for _, msgSegment := range message.Message {
		if msgSegment.Type == "text" && msgSegment.Data.Text != "" {
			text := strings.TrimSpace(msgSegment.Data.Text)
			if text != "" {
				textParts = append(textParts, text)
			}
		}
	}
	
	return strings.Join(textParts, " ")
}

// 处理群消息
func handleGroupMessage(message *WSMessage) {
	// 检查是否@了机器人
	// if !isMentionedBot(message) {
	// 	return
	// }
	
	// 提取纯文本内容
	textContent := extractTextContent(message)
	log.Printf("消息: %s", textContent)
	if textContent == "" {
		log.Printf("消息中未找到有效文本内容")
		return
	}
	
	//log.Printf("处理被@的消息: 用户=%s, 内容=%s", message.Sender.Nickname, textContent)
	
	// 检查是否包含麻将机器人命令
	if strings.HasPrefix(textContent, "/register") || 
	   strings.HasPrefix(textContent, "/match") || 
	   strings.HasPrefix(textContent, "/insight") || 
	   strings.HasPrefix(textContent, "/record") || 
	   strings.HasPrefix(textContent, "/help") ||
	   strings.HasPrefix(textContent, "/rank") ||
	   strings.HasPrefix(textContent, "/list") ||
	   strings.HasPrefix(textContent, "/punish") {
		
		log.Printf("处理麻将命令: %s", textContent)
		
		// 处理麻将命令
		response := commands.HandleMahjongCommand(textContent)
		
		// 通过HTTP服务器发送回复
		if err := sendGroupMessage(message.GroupID, response); err != nil {
			log.Printf("发送群消息失败: %v", err)
		}
	}
	// if isMentionedBot(message){
	// 	// 如果不是麻将命令，可以提供帮助信息
	// 	helpMsg := "请使用以下命令:\n" +
	// 		"/register [用户名] - 注册用户\n" +
	// 		"/match [用户1] [用户2] [用户3] [用户4] [点数1] [点数2] [点数3] [点数4] - 记录对局\n" +
	// 		"/insight pt [用户名] - 查询统计\n" +
	// 		"/record 役满 [用户名] [役满名称] [日期] - 记录役满\n" +
	// 		"/record 奇闻 [用户名] [内容] [日期] - 记录奇闻\n" +
	// 		"/insight 役满 - 查询役满记录\n" +
	// 		"/insight 奇闻 - 查询奇闻记录\n" +
	// 		"/help - 查看详细帮助"
		
	// 	if err := sendGroupMessage(message.GroupID, helpMsg); err != nil {
	// 		log.Printf("发送帮助消息失败: %v", err)
	// 	}
	// }
}

// 健康检查HTTP服务器（可选，用于监控）
func startHealthServer() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		status := "connected"
		if wsConn == nil {
			status = "disconnected"
		}
		response := map[string]interface{}{
			"status":    "ok",
			"service":   "mahjong_bot",
			"version":   "1.0",
			"ws_status": status,
		}
		json.NewEncoder(w).Encode(response)
	})

	log.Println("启动健康检查服务器在 :8080")
	go func() {
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Printf("健康检查服务器启动失败: %v", err)
		}
	}()
}

func main() {
	// 初始化麻将机器人
	data.InitMahjongBot()
	log.Println("麻将记录机器人初始化完成")
	startHealthServer()
	// 连接到机器人框架的WebSocket服务器
	log.Printf("连接WebSocket服务器: ws://127.0.0.1:3001/?access_token=%s", wsToken)
	if err := connectToWebSocket(); err != nil {
		log.Fatalf("初始连接失败: %v", err)
	}
	// 开始监听WebSocket消息
	log.Println("开始监听WebSocket消息...")
	listenWebSocket()
}