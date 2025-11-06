package commands

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"mahjong_bot/data"
	"mahjong_bot/utils"
)

// 处理record命令
func handleRecord(args []string) string {
	if len(args) < 1 {
		return "用法: /record 役满 [用户名] [役满名] [日期] 或 /record 奇闻 [用户名] [内容] [日期]"
	}
	
	switch args[0] {
	case "役满":
		if len(args) != 4 {
			return "用法: /record 役满 [用户名] [役满名称] [日期(YYYY/MM/DD)]"
		}
		return handleRecordYakuman(args[1:])
	case "奇闻":
		if len(args) != 4 {
			return "用法: /record 奇闻 [用户名] [内容] [日期(YYYY/MM/DD)]"
		}
		return handleRecordAnecdote(args[1:])
	default:
		return "未知的记录类型，支持: 役满, 奇闻"
	}
}

// 处理役满记录
func handleRecordYakuman(args []string) string {
	data.DataLock.Lock()
	defer data.DataLock.Unlock()
	
	if len(args) != 3 {
		return "参数错误。正确格式: /record 役满 [用户名] [役满名称] [日期(YYYY/MM/DD)]"
	}
	
	userName := args[0]
	yakuman := args[1]
	dateStr := args[2]
	
	user := data.FindUserByName(userName)
	if user == nil {
		return fmt.Sprintf("用户 %s 未注册", userName)
	}
	
	date, err := time.Parse("2006/1/2", dateStr)
	if err != nil {
		return "日期格式错误，请使用 YYYY/MM/DD 格式"
	}
	
	record := data.YakumanRecord{
		ID:        utils.GenerateMahjongID(),
		UserID:    user.ID,
		UserName:  user.Name,
		Yakuman:   yakuman,
		Date:      date,
		Timestamp: time.Now(),
	}
	
	data.MahjongData.Yakumans[record.ID] = record
	data.SaveMahjongDataUnlocked()
	
	return fmt.Sprintf("成功记录 %s 达成役满: %s (时间: %s)", user.Name, yakuman, date.Format("2006年1月2日"))
}

// 处理役满查询
func handleSearchYakuman(args []string) string {
	data.DataLock.RLock()
	defer data.DataLock.RUnlock()
	
	if len(args) == 0 {
		if len(data.MahjongData.Yakumans) == 0 {
			return "暂无役满记录"
		}
		
		result := "所有役满记录:\n"
		records := make([]data.YakumanRecord, 0, len(data.MahjongData.Yakumans))
		for _, record := range data.MahjongData.Yakumans {
			records = append(records, record)
		}
		
		sort.Slice(records, func(i, j int) bool {
			return records[i].Date.After(records[j].Date)
		})
		
		for _, record := range records {
			result += fmt.Sprintf("• %s - %s (%s)\n", record.UserName, record.Yakuman, record.Date.Format("2006/1/2"))
		}
		return result
	}
	
	arg := args[0]
	
	user := data.FindUserByName(arg)
	if user != nil {
		var userRecords []data.YakumanRecord
		for _, record := range data.MahjongData.Yakumans {
			if record.UserID == user.ID {
				userRecords = append(userRecords, record)
			}
		}
		
		if len(userRecords) == 0 {
			return fmt.Sprintf("用户 %s 暂无役满记录", user.Name)
		}
		
		result := fmt.Sprintf("用户 %s 的役满记录:\n", user.Name)
		sort.Slice(userRecords, func(i, j int) bool {
			return userRecords[i].Date.After(userRecords[j].Date)
		})
		
		for _, record := range userRecords {
			result += fmt.Sprintf("• %s (%s)\n", record.Yakuman, record.Date.Format("2006/1/2"))
		}
		return result
	}
	
	var yakumanRecords []data.YakumanRecord
	for _, record := range data.MahjongData.Yakumans {
		if strings.Contains(record.Yakuman, arg) {
			yakumanRecords = append(yakumanRecords, record)
		}
	}
	
	if len(yakumanRecords) == 0 {
		return fmt.Sprintf("暂无役满 %s 的记录", arg)
	}
	
	result := fmt.Sprintf("役满 %s 的达成记录:\n", arg)
	sort.Slice(yakumanRecords, func(i, j int) bool {
		return yakumanRecords[i].Date.After(yakumanRecords[j].Date)
	})
	
	for _, record := range yakumanRecords {
		result += fmt.Sprintf("• %s - %s\n", record.UserName, record.Date.Format("2006/1/2"))
	}
	return result
}

// 处理奇闻记录
func handleRecordAnecdote(args []string) string {
	data.DataLock.Lock()
	defer data.DataLock.Unlock()
	
	if len(args) != 3 {
		return "参数错误。正确格式: /record 奇闻 [用户名] [内容] [日期(YYYY/MM/DD)]"
	}
	
	userName := args[0]
	content := args[1]
	dateStr := args[2]
	
	user := data.FindUserByName(userName)
	if user == nil {
		return fmt.Sprintf("用户 %s 未注册", userName)
	}
	
	date, err := time.Parse("2006/1/2", dateStr)
	if err != nil {
		return "日期格式错误，请使用 YYYY/MM/DD 格式"
	}
	
	record := data.AnecdoteRecord{
		ID:        utils.GenerateMahjongID(),
		UserID:    user.ID,
		UserName:  user.Name,
		Content:   content,
		Date:      date,
		Timestamp: time.Now(),
	}
	
	data.MahjongData.Anecdotes[record.ID] = record
	data.SaveMahjongDataUnlocked()
	
	return fmt.Sprintf("成功记录 %s 的奇闻: %s", user.Name, content)
}

// 处理奇闻查询
func handleSearchAnecdote() string {
	data.DataLock.RLock()
	defer data.DataLock.RUnlock()
	
	if len(data.MahjongData.Anecdotes) == 0 {
		return "暂无奇闻记录"
	}
	
	result := "所有奇闻记录:\n"
	records := make([]data.AnecdoteRecord, 0, len(data.MahjongData.Anecdotes))
	for _, record := range data.MahjongData.Anecdotes {
		records = append(records, record)
	}
	
	sort.Slice(records, func(i, j int) bool {
		return records[i].Date.After(records[j].Date)
	})
	
	for _, record := range records {
		result += fmt.Sprintf("• %s - %s (%s)\n", record.UserName, record.Content, record.Date.Format("2006/1/2"))
	}
	return result
}