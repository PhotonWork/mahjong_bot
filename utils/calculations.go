package utils

import (
	"log"
	"math"
	"sort"
	"time"
	"mahjong_bot/data"
)
func ParseRankPoints(score int) float64 {
	return float64(score-30000) / 1000.0
}

// 计算马点PT（考虑同分平分）
func CalculateUmaPoints(scores []int) []float64 {
    // 基础马点：1位+50.0, 2位+10.0, 3位-10.0, 4位-30.0
    baseUma := []float64{50.0, 10.0, -10.0, -30.0}
    
    // 创建分数和索引的配对
    type scoreIndex struct {
        score int
        index int
    }
    
    pairs := make([]scoreIndex, len(scores))
    for i, score := range scores {
        pairs[i] = scoreIndex{score: score, index: i}
    }
    
    // 按分数降序排序
    sort.Slice(pairs, func(i, j int) bool {
        return pairs[i].score > pairs[j].score
    })
    
    // 计算马点
    umaPoints := make([]float64, len(scores))
    
    i := 0
    for i < len(pairs) {
        // 找到同分的范围
        j := i
        for j < len(pairs) && pairs[j].score == pairs[i].score {
            j++
        }
        
        sameScoreCount := j - i
        
        if sameScoreCount == 1 {
            // 单独分数，直接使用基础马点
            umaPoints[pairs[i].index] = baseUma[i]
        } else {
            // 同分组，计算平均马点
            totalUma := 0.0
            for k := i; k < j; k++ {
                totalUma += baseUma[k]
            }
            averageUma := totalUma / float64(sameScoreCount)
            
            // 分配给同分组的每个玩家
            for k := i; k < j; k++ {
                umaPoints[pairs[k].index] = averageUma
            }
            
            log.Printf("同分处理: %d人同分，排名位置%d-%d，平均马点%.1f", 
                sameScoreCount, i+1, j, averageUma)
        }
        
        i = j
    }
    
    return umaPoints
}

// 计算排名（考虑同分，用于统计）
func CalculateRankings(scores []int) []int {
    type scoreIndex struct {
        score int
        index int
    }
    
    pairs := make([]scoreIndex, len(scores))
    for i, score := range scores {
        pairs[i] = scoreIndex{score: score, index: i}
    }
    
    sort.Slice(pairs, func(i, j int) bool {
        return pairs[i].score > pairs[j].score
    })
    
    rankings := make([]int, len(scores))
    currentRank := 1
    
    for i := 0; i < len(pairs); {
        j := i
        for j < len(pairs) && pairs[j].score == pairs[i].score {
            j++
        }
        
        sameScoreCount := j - i
        // 同分时，使用平均排名
        avgRank := float64(currentRank+currentRank+sameScoreCount-1) / 2.0
        
        for k := i; k < j; k++ {
            rankings[pairs[k].index] = int(math.Round(avgRank))
        }
        
        currentRank += sameScoreCount
        i = j
    }
    
    return rankings
}

// 计算PT - 完全重写，处理同分情况
func CalculatePT(scores []int) []float64 {
    // 计算每个玩家的持点PT
    holdingPTs := make([]float64, len(scores))
    for i := 0; i < len(scores); i++ {
        holdingPTs[i] = ParseRankPoints(scores[i])
    }
    
    // 计算马点PT（考虑同分平分）
    umaPTs := CalculateUmaPoints(scores)
    
    // 总PT = 持点PT + 马点PT
    pts := make([]float64, len(scores))
    for i := 0; i < len(scores); i++ {
        pts[i] = holdingPTs[i] + umaPTs[i]
    }
    
    return pts
}
//更新用户信息
func UpdateUserStats(userID string, pt float64, rank int) {
	stats, exists := data.MahjongData.UserStats[userID]
	if !exists {
		stats = data.UserStats{
			UserID: userID,
			RankCount: [4]int{0, 0, 0, 0},
		}
	}
	
	stats.TotalPT += pt
	stats.TotalMatches++
	if rank >= 1 && rank <= 4 {
		stats.RankCount[rank-1]++
	}
	stats.LastUpdated = time.Now()
	
	data.MahjongData.UserStats[userID] = stats
}
//更新惩罚信息
func UpdateUserPunishStats(userID string, punishPT float64) {
	stats, exists := data.MahjongData.UserStats[userID]
	if !exists {
		stats = data.UserStats{
			UserID: userID,
			RankCount: [4]int{0, 0, 0, 0},
		}
	}
	
	// 直接扣除总PT
	stats.TotalPT += punishPT
	stats.LastUpdated = time.Now()
	
	data.MahjongData.UserStats[userID] = stats
}
// 为删除操作更新用户统计（减去PT和次数）
func UpdateUserStatsForDeletion(userID string, pt float64, rank int) {
	data.DataLock.Lock()
	defer data.DataLock.Unlock()
	
	stats, exists := data.MahjongData.UserStats[userID]
	if !exists {
		return // 如果用户统计不存在，无需操作
	}
	
	// 减去PT，减少对局数
	stats.TotalPT -= pt
	stats.TotalMatches--
	
	// 更新顺位计数
	if rank >= 1 && rank <= 4 {
		stats.RankCount[rank-1]--
		// 确保计数不为负
		if stats.RankCount[rank-1] < 0 {
			stats.RankCount[rank-1] = 0
		}
	}
	
	stats.LastUpdated = time.Now()
	
	// 如果对局数为0，可以选择删除统计记录，或者保留
	if stats.TotalMatches <= 0 {
		delete(data.MahjongData.UserStats, userID)
	} else {
		data.MahjongData.UserStats[userID] = stats
	}
}