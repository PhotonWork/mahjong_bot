package commands
import (
	"fmt"
	"strconv"
	// "strings"
	"time"
	"mahjong_bot/data"
	"mahjong_bot/utils"
)
// 处理用户注册
func handleRegister(userName string) string {
	data.DataLock.Lock()
	defer data.DataLock.Unlock()
	
	if data.FindUserByName(userName) != nil {
		return fmt.Sprintf("用户 %s 已经注册过了", userName)
	}
	
	user := data.User{
		ID:       utils.GenerateMahjongID(),
		Name:     userName,
		Register: time.Now(),
	}
	
	data.MahjongData.Users[user.ID] = user
	data.SaveMahjongDataUnlocked()
	
	return fmt.Sprintf("成功注册用户: %s", userName)
}
func handleMatch(args []string) string {
	data.DataLock.Lock()
	defer data.DataLock.Unlock()
	
	// if len(args) < 8 {
	// 	return "参数错误。正确格式: /match [用户1] [用户2] [用户3] [用户4] [点数1] [点数2] [点数3] [点数4] [日期(可选)]"
	// }
	matchtime := time.Now()
	players := make([]string, 4)
	userNames := args[0:4]
	userIDs := make([]string, 4)
	if len(args)==9{
		var err error
		matchtime, err = time.Parse("2006/1/2", args[8])
		if err != nil {
			return "日期格式错误，请使用 YYYY/MM/DD 格式"
		}
		if matchtime.After(time.Now()) {
			return "日期不能晚于当前时间"
		}
	}
	for i, userName := range userNames {
		user := data.FindUserByName(userName)
		if user == nil {
			return fmt.Sprintf("用户 %s 未注册，请先使用 /register 注册", userName)
		}
		players[i] = user.Name
		userIDs[i] = user.ID
	}
	
	scores := make([]int, 4)
	var checksum = 0
	for i := 0; i < 4; i++ {
		score, err := strconv.Atoi(args[4+i])
		checksum += score
		if err != nil {
			return fmt.Sprintf("分数格式错误: %s", args[4+i])
		}
		scores[i] = score
	}
	if(checksum==1000){
		for i :=0 ;i<4 ;i++{
			scores[i] = scores[i]*100 
		}
	}
	if checksum != 100000 {
		return "点数错误 总分不为100000"
	}
	
	pts := utils.CalculatePT(scores)
	rankings := utils.CalculateRankings(scores)
	
	match := data.Match{
		ID:        utils.GenerateMahjongID(),
		Players:   players,
		Scores:    scores,
		PTs:       pts,
		Rankings:  rankings,
		Timestamp: matchtime,
	}
	
	data.MahjongData.Matches[match.ID] = match
	
	for i, userID := range userIDs {
		utils.UpdateUserStats(userID, pts[i], rankings[i])
	}
	
	data.SaveMahjongDataUnlocked()
	
	result := "对局记录完成！\n"
	for i, player := range players {
		rankSymbol := ""
		switch rankings[i] {
		case 1:
			rankSymbol = "🥇"
		case 2:
			rankSymbol = "🥈"
		case 3:
			rankSymbol = "🥉"
		case 4:
			rankSymbol = "💀"
		}
		result += fmt.Sprintf("%s %s: %d点 → %.1fPT (持点%.1f + 马点%.1f)\n", 
			rankSymbol, player, scores[i], pts[i], utils.ParseRankPoints(scores[i]), pts[i]-utils.ParseRankPoints(scores[i]))
	}
	result += fmt.Sprintf("对局ID: %s",match.ID)
	
	return result
}