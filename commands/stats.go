package commands

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"mahjong_bot/data"
	// "mahjong_bot/utils"
)

// 处理insight命令
func handleInsight(args []string) string {
	if len(args) < 1 {
		return "用法: /insight pt [用户名] 或 /insight 役满 [用户名/役满名] 或 /insight 奇闻"
	}
	
	switch args[0] {
	case "pt":
		if len(args) != 2 {
			return "用法: /insight pt [用户名]"
		}
		return handleSearchPT(args[1])
	case "役满":
		return handleSearchYakuman(args[1:])
	case "奇闻":
		return handleSearchAnecdote()
	default:
		return "未知的搜索类型，支持: pt, 役满, 奇闻"
	}
}

// 处理PT查询
func handleSearchPT(userName string) string {
	data.DataLock.RLock()
	defer data.DataLock.RUnlock()
	
	user := data.FindUserByName(userName)
	if user == nil {
		return fmt.Sprintf("用户 %s 未找到", userName)
	}
	
	stats, exists := data.MahjongData.UserStats[user.ID]
	if !exists || stats.TotalMatches == 0 {
		return fmt.Sprintf("用户 %s 暂无对局记录", userName)
	}
	
	// 获取该用户的惩罚记录
	var punishRecords []data.PunishRecord
	for _, punish := range data.MahjongData.Punishes {
		if punish.UserID == user.ID {
			punishRecords = append(punishRecords, punish)
		}
	}
	
	// 计算总惩罚PT
	totalPunishPT := 0.0
	for _, punish := range punishRecords {
		totalPunishPT += punish.PunishPT
	}
	
	avgRank := 0.0
	rankRates := [4]float64{}
	for i, count := range stats.RankCount {
		rate := float64(count) / float64(stats.TotalMatches) * 100
		rankRates[i] = rate
		avgRank += float64(i+1) * float64(count)
	}
	avgRank /= float64(stats.TotalMatches)
	
	// 计算实际PT（对局PT + 惩罚PT）
	actualPT := stats.TotalPT
	
	result := fmt.Sprintf("用户 %s 的统计信息:\n", userName)
	result += fmt.Sprintf("总对局数: %d\n", stats.TotalMatches)
	result += fmt.Sprintf("对局总PT: %.1f\n", actualPT - totalPunishPT)
	result += fmt.Sprintf("惩罚总PT: %.1f\n", totalPunishPT)
	result += fmt.Sprintf("实际总PT: %.1f\n", actualPT)
	result += fmt.Sprintf("平均PT: %.1f\n", actualPT/float64(stats.TotalMatches))
	result += fmt.Sprintf("平均顺位: %.2f\n", avgRank)
	result += fmt.Sprintf("顺位分布:\n")
	result += fmt.Sprintf("  一位率: %.1f%% (%d次)\n", rankRates[0], stats.RankCount[0])
	result += fmt.Sprintf("  二位率: %.1f%% (%d次)\n", rankRates[1], stats.RankCount[1])
	result += fmt.Sprintf("  三位率: %.1f%% (%d次)\n", rankRates[2], stats.RankCount[2])
	result += fmt.Sprintf("  四位率: %.1f%% (%d次)\n", rankRates[3], stats.RankCount[3])
	
	// 显示惩罚记录
	if len(punishRecords) > 0 {
		result += fmt.Sprintf("\n惩罚记录 (%d次):\n", len(punishRecords))
		sort.Slice(punishRecords, func(i, j int) bool {
			return punishRecords[i].Date.After(punishRecords[j].Date)
		})
		
		for _, punish := range punishRecords {
			result += fmt.Sprintf("  • %s: %s (%.1fPT)\n", 
				punish.Date.Format("2006/1/2"), punish.Reason, punish.PunishPT)
		}
	}
	
	return result
}

// 处理月度统计
func handleList(timeArg string) string {
	data.DataLock.RLock()
	defer data.DataLock.RUnlock()
	
	// 解析时间
	var targetTime time.Time
	var err error
	
	if timeArg == "" {
		// 默认当月
		now := time.Now()
		targetTime = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	} else {
		targetTime, err = time.Parse("2006/1", timeArg)
		if err != nil {
			return "时间格式错误，请使用 YYYY/MM 格式，例如: /list 2025/11"
		}
	}
	
	// 计算时间范围
	startOfMonth := time.Date(targetTime.Year(), targetTime.Month(), 1, 0, 0, 0, 0, time.Local)
	endOfMonth := startOfMonth.AddDate(0, 1, -1).Add(23 * time.Hour + 59 * time.Minute + 59 * time.Second)
	
	// 收集该月的对局
	monthMatches := make([]data.Match, 0)
	for _, match := range data.MahjongData.Matches {
		if match.Timestamp.After(startOfMonth) && match.Timestamp.Before(endOfMonth) {
			monthMatches = append(monthMatches, match)
		}
	}
	
	// 收集该月的惩罚记录
	monthPunishes := make(map[string][]data.PunishRecord)
	for _, punish := range data.MahjongData.Punishes {
		if punish.Date.After(startOfMonth) && punish.Date.Before(endOfMonth) {
			monthPunishes[punish.UserName] = append(monthPunishes[punish.UserName], punish)
		}
	}
	
	if len(monthMatches) == 0 && len(monthPunishes) == 0 {
		return fmt.Sprintf("%d年%d月暂无对局记录和惩罚记录", targetTime.Year(), targetTime.Month())
	}
	
	// 统计玩家数据
	type PlayerMonthStats struct {
		UserName      string
		MatchPT       float64
		PunishPT      float64
		ActualPT      float64
		MatchCount    int
		RankCount     [4]int
		TotalRank     float64
		BestPT        float64
		WorstPT       float64
		PunishCount   int
		PunishReasons []string
	}
	
	playerStats := make(map[string]*PlayerMonthStats)
	
	// 初始化所有已注册用户
	for _, user := range data.MahjongData.Users {
		playerStats[user.Name] = &PlayerMonthStats{
			UserName: user.Name,
			WorstPT:  1000.0,
		}
	}
	
	// 统计对局数据
	for _, match := range monthMatches {
		for i, player := range match.Players {
			stats, exists := playerStats[player]
			if !exists {
				stats = &PlayerMonthStats{
					UserName: player,
					WorstPT:  1000.0,
				}
				playerStats[player] = stats
			}
			
			stats.MatchPT += match.PTs[i]
			stats.MatchCount++
			
			rank := match.Rankings[i] - 1
			if rank >= 0 && rank < 4 {
				stats.RankCount[rank]++
			}
			
			stats.TotalRank += float64(match.Rankings[i])
			
			if match.PTs[i] > stats.BestPT {
				stats.BestPT = match.PTs[i]
			}
			if match.PTs[i] < stats.WorstPT {
				stats.WorstPT = match.PTs[i]
			}
		}
	}
	
	// 统计惩罚数据
	for userName, punishes := range monthPunishes {
		stats, exists := playerStats[userName]
		if !exists {
			stats = &PlayerMonthStats{
				UserName: userName,
			}
			playerStats[userName] = stats
		}
		
		for _, punish := range punishes {
			stats.PunishPT += punish.PunishPT
			stats.PunishCount++
			stats.PunishReasons = append(stats.PunishReasons, 
				fmt.Sprintf("%s(%.1fPT)", punish.Reason, punish.PunishPT))
		}
	}
	
	// 计算实际PT
	for _, stats := range playerStats {
		stats.ActualPT = stats.MatchPT + stats.PunishPT
	}
	
	// 转换为切片并排序
	statsList := make([]*PlayerMonthStats, 0, len(playerStats))
	for _, stats := range playerStats {
		if stats.MatchCount > 0 || stats.PunishCount > 0 {
			statsList = append(statsList, stats)
		}
	}
	
	// 按实际PT降序排序
	sort.Slice(statsList, func(i, j int) bool {
		return statsList[i].ActualPT > statsList[j].ActualPT
	})
	
	// 生成结果
	result := fmt.Sprintf("📊 %d年%d月PT统计\n", targetTime.Year(), targetTime.Month())
	result += fmt.Sprintf("对局数: %d | 惩罚记录: %d\n\n", len(monthMatches), len(monthPunishes))
	
	for i, stats := range statsList {
		if stats.MatchCount == 0 && stats.PunishCount == 0 {
			continue
		}
		
		avgPT := 0.0
		avgRank := 0.0
		if stats.MatchCount > 0 {
			avgPT = stats.MatchPT / float64(stats.MatchCount)
			avgRank = stats.TotalRank / float64(stats.MatchCount)
		}
		
		medal := ""
		switch i {
		case 0:
			medal = "🥇"
		case 1:
			medal = "🥈"
		case 2:
			medal = "🥉"
		}
		
		result += fmt.Sprintf("%s%d. %s\n", medal, i+1, stats.UserName)
		result += fmt.Sprintf("   对局PT: %.1f | 惩罚PT: %.1f\n", stats.MatchPT, stats.PunishPT)
		result += fmt.Sprintf("   实际PT: %.1f | 平均PT: %.1f\n", stats.ActualPT, avgPT)
		
		if stats.MatchCount > 0 {
			result += fmt.Sprintf("   对局数: %d | 平均顺位: %.2f\n", stats.MatchCount, avgRank)
			result += fmt.Sprintf("   顺位分布: 1位%d次 2位%d次 3位%d次 4位%d次\n", 
				stats.RankCount[0], stats.RankCount[1], stats.RankCount[2], stats.RankCount[3])
			result += fmt.Sprintf("   最佳PT: %.1f | 最差PT: %.1f\n", stats.BestPT, stats.WorstPT)
		} else {
			result += "   对局数: 0 | 平均顺位: 无\n"
		}
		
		if stats.PunishCount > 0 {
			result += fmt.Sprintf("   惩罚记录: %d次 %s\n", stats.PunishCount, strings.Join(stats.PunishReasons, ", "))
		}
		
		result += "\n"
	}
	
	result += fmt.Sprintf("本月共进行 %d 场对局，记录 %d 次惩罚", len(monthMatches), len(monthPunishes))
	return result
}

// 处理排行榜
func handleRank() string {
	data.DataLock.RLock()
	defer data.DataLock.RUnlock()
	
	if len(data.MahjongData.UserStats) == 0 {
		return "暂无玩家数据"
	}
	
	// 转换为切片
	type RankData struct {
		UserName    string
		MatchPT     float64
		PunishPT    float64
		ActualPT    float64
		AvgPT       float64
		MatchCount  int
		AvgRank     float64
		RankCount   [4]int
		PunishCount int
	}
	
	rankList := make([]RankData, 0, len(data.MahjongData.UserStats))
	
	for userID, stats := range data.MahjongData.UserStats {
		if stats.TotalMatches == 0 {
			continue
		}
		
		user, exists := data.MahjongData.Users[userID]
		if !exists {
			continue
		}
		
		// 计算惩罚PT
		punishPT := 0.0
		punishCount := 0
		for _, punish := range data.MahjongData.Punishes {
			if punish.UserID == userID {
				punishPT += punish.PunishPT
				punishCount++
			}
		}
		
		// 实际PT = 对局总PT + 惩罚PT
		actualPT := stats.TotalPT
		avgPT := actualPT / float64(stats.TotalMatches)
		
		avgRank := 0.0
		for i, count := range stats.RankCount {
			avgRank += float64(i+1) * float64(count)
		}
		avgRank /= float64(stats.TotalMatches)
		
		rankList = append(rankList, RankData{
			UserName:    user.Name,
			MatchPT:     stats.TotalPT - punishPT,
			PunishPT:    punishPT,
			ActualPT:    actualPT,
			AvgPT:       avgPT,
			MatchCount:  stats.TotalMatches,
			AvgRank:     avgRank,
			RankCount:   stats.RankCount,
			PunishCount: punishCount,
		})
	}
	
	if len(rankList) == 0 {
		return "暂无有效的玩家统计数据"
	}
	
	// 按实际PT降序排序
	sort.Slice(rankList, func(i, j int) bool {
		return rankList[i].ActualPT > rankList[j].ActualPT
	})
	
	// 生成排行榜
	result := "🏆 玩家排行榜 (按实际PT排序)\n\n"
	
	for i, data := range rankList {
		medal := ""
		switch i {
		case 0:
			medal = "🥇"
		case 1:
			medal = "🥈"
		case 2:
			medal = "🥉"
		}
		
		// 计算顺位率
		rankRates := [4]float64{}
		for j, count := range data.RankCount {
			rankRates[j] = float64(count) / float64(data.MatchCount) * 100
		}
		
		result += fmt.Sprintf("%s%d. %s\n", medal, i+1, data.UserName)
		result += fmt.Sprintf("   对局PT: %.1f | 惩罚PT: %.1f\n", data.MatchPT, data.PunishPT)
		result += fmt.Sprintf("   实际PT: %.1f | 平均PT: %.1f\n", data.ActualPT, data.AvgPT)
		result += fmt.Sprintf("   总对局: %d | 平均顺位: %.2f\n", data.MatchCount, data.AvgRank)
		result += fmt.Sprintf("   顺位率: 1位%.1f%% 2位%.1f%% 3位%.1f%% 4位%.1f%%\n", 
			rankRates[0], rankRates[1], rankRates[2], rankRates[3])
		
		if data.PunishCount > 0 {
			result += fmt.Sprintf("   累计惩罚: %d次\n", data.PunishCount)
		}
		
		if (i+1)%3 == 0 && i != len(rankList)-1 {
			result += "\n"
		} else if i != len(rankList)-1 {
			result += "   " + strings.Repeat("-", 40) + "\n"
		}
	}
	
	result += fmt.Sprintf("\n共 %d 名玩家上榜", len(rankList))
	return result
}