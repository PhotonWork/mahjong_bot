package commands
import "strings"
// 命令处理函数
func HandleMahjongCommand(message string) string {
	parts := strings.Fields(message)
	if len(parts) == 0 {
		return "请输入有效命令"
	}
	
	command := parts[0]
	args := parts[1:]
	
	switch command {
	case "/register":
		if len(args) != 1 {
			return "用法: /register [用户名]"
		}
		return handleRegister(args[0])
		
	case "/match":
		if len(args) < 8 {
			return "用法: /match [用户1] [用户2] [用户3] [用户4] [点数1] [点数2] [点数3] [点数4]"
		}
		return handleMatch(args)
		
	case "/insight":
		if len(args) < 1 {
			return "用法: /insight pt [用户名] 或 /insight 役满 [用户名/役满名] 或 /insight 奇闻 /insight 惩罚 [用户名]"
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
		case "惩罚":
			return handleSearchPunish(args[1:])
		default:
			return "未知的搜索类型，支持: pt, 役满, 奇闻"
		}
		
	case "/record":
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
		
	case "/list":
		if len(args) > 1 {
			return "用法: /list [时间(YYYY/MM)]"
		}
		
		timeArg := ""
		if len(args) == 1 {
			timeArg = args[0]
		}
		return handleList(timeArg)
		
	case "/rank":
		return handleRank()
	case "/delete":
		return HandleDelete(args)
	case "/punish":
		if len(args) != 3 {
			return "用法: /punish [选手] [惩罚原因] [日期(YYYY/MM/DD)]"
		}
		return handlePunish(args[0], args[1], args[2])	
	case "/help":
		return GetHelpMessage() 
	default:
		return "未知命令，输入 /help 查看帮助"
	}
}

func GetHelpMessage() string {
	return `麻将对局记录机器人使用说明:

1. 注册用户
   /register [用户名]

2. 记录对局
   /match [用户1] [用户2] [用户3] [用户4] [点数1] [点数2] [点数3] [点数4] [日期(可选)]

3. 查询统计
   /insight pt [用户名]
   /list [时间(YYYY/MM)] - 查看月度PT统计
   /rank - 查看玩家排行榜

4. 役满记录
   /record 役满 [用户名] [役满名称] [日期]
   /insight 役满 [用户名/役满名称]
   /insight 役满 (查看所有)

5. 奇闻记录
   /record 奇闻 [用户名] [内容] [日期]
   /insight 奇闻

6. 惩罚记录
   /punish [选手] [惩罚原因] [日期]

7. 删除记录
   /delete match [对局ID] - 删除对局记录
   /delete punish [惩罚ID] - 删除惩罚记录
   /delete list matches - 查看所有对局记录及ID
   /delete list punishes - 查看所有惩罚记录及ID

示例:
/register 张三
/match 张三 李四 王五 赵六 35000 28000 24000 13000
/insight pt 张三
/list 2025/11
/rank
/record 役满 张三 四暗刻 2025/11/6
/record 奇闻 张三 单骑绝张岭上开花 2025/11/6
/punish 张三 迟到 2025/11/6
/delete list matches
/delete match 123456789`
}