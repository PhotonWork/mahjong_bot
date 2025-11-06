
package commands

import (
	"fmt"
	"sort"
	"time"
	"mahjong_bot/data"
	"mahjong_bot/utils"
)

// 处理惩罚命令
func handlePunish(userName, reason, dateStr string) string {
	data.DataLock.Lock()
	defer data.DataLock.Unlock()
	
	user := data.FindUserByName(userName)
	if user == nil {
		return fmt.Sprintf("用户 %s 未注册", userName)
	}
	
	date, err := time.Parse("2006/1/2", dateStr)
	if err != nil {
		return "日期格式错误，请使用 YYYY/MM/DD 格式"
	}
	
	// 创建惩罚记录
	punishRecord := data.PunishRecord{
		ID:        utils.GenerateMahjongID(),
		UserID:    user.ID,
		UserName:  user.Name,
		Reason:    reason,
		PunishPT:  -20.0, // 固定扣除20PT
		Date:      date,
		Timestamp: time.Now(),
	}
	
	// 保存惩罚记录
	data.MahjongData.Punishes[punishRecord.ID] = punishRecord
	
	// 更新用户统计数据
	utils.UpdateUserPunishStats(user.ID, -20.0)
	
	data.SaveMahjongDataUnlocked()
	
	return fmt.Sprintf("⚠️ 已记录对 %s 的惩罚:\n原因: %s\n扣除PT: -20.0\n时间: %s\n惩罚ID:%s", 
		user.Name, reason, date.Format("2006年1月2日"),punishRecord.ID)
}

// 处理惩罚记录查询（可选功能）
func handleSearchPunish(args []string) string {
	data.DataLock.RLock()
	defer data.DataLock.RUnlock()
	
	if len(data.MahjongData.Punishes) == 0 {
		return "暂无惩罚记录"
	}
	
	// 转换为切片并排序
	records := make([]data.PunishRecord, 0, len(data.MahjongData.Punishes))
	for _, record := range data.MahjongData.Punishes {
		records = append(records, record)
	}
	
	sort.Slice(records, func(i, j int) bool {
		return records[i].Date.After(records[j].Date)
	})
	
	result := "所有惩罚记录:\n"
	for _, record := range records {
		result += fmt.Sprintf("• %s - %s: %s (%.1fPT)\n", 
			record.Date.Format("2006/1/2"), record.UserName, record.Reason, record.PunishPT)
	}
	
	return result
}