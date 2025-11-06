package data
import (
	"encoding/json"
	"os"
	"log"
	"sync"
	// "mahjong_bot/data"
)
var (
	MahjongData BotData
	DataLock    sync.RWMutex
)
func FindUserByName(name string) *User {
	for _, user := range MahjongData.Users {
		if user.Name == name {
			return &user
		}
	}
	return nil
}
// 初始化函数
func InitMahjongBot() {
	MahjongData = BotData{
		Users:     make(map[string]User),
		Matches:   make(map[string]Match),
		Yakumans:  make(map[string]YakumanRecord),
		Anecdotes: make(map[string]AnecdoteRecord),
		UserStats: make(map[string]UserStats),
		Punishes:  make(map[string]PunishRecord),
	}
	LoadMahjongData()
}
// 数据持久化 - 不包含锁，由调用者保证线程安全
func SaveMahjongDataUnlocked() {
	file, err := json.MarshalIndent(MahjongData, "", "  ")
	if err != nil {
		log.Printf("序列化数据失败: %v", err)
		return
	}

	err = os.WriteFile("mahjong_bot_data.json", file, 0644)
	if err != nil {
		log.Printf("保存数据失败: %v", err)
	}
}

// 数据持久化 - 公开接口，包含锁
func saveMahjongData() {
	DataLock.Lock()
	defer DataLock.Unlock()
	SaveMahjongDataUnlocked()
}

func LoadMahjongData() {
	DataLock.Lock()
	defer DataLock.Unlock()

	file, err := os.ReadFile("mahjong_bot_data.json")
	if err != nil {
		if os.IsNotExist(err) {
			log.Println("麻将数据文件不存在，创建新数据文件")
			// 直接保存，不需要再次获取锁
			SaveMahjongDataUnlocked()
		} else {
			log.Printf("读取麻将数据文件失败: %v", err)
		}
		return
	}

	err = json.Unmarshal(file, &MahjongData)
	if err != nil {
		log.Printf("解析麻将数据文件失败: %v", err)
	}
}

