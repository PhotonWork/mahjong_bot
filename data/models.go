package data
import "time"
type User struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Register time.Time `json:"register_time"`
}

type Match struct {
	ID        string    `json:"id"`
	Players   []string  `json:"players"`
	Scores    []int     `json:"scores"`
	PTs       []float64 `json:"pts"`
	Rankings  []int     `json:"rankings"`
	// Timestamp time.Time `json:"timestamp"`
	Timestamp time.Time `json:"date"`
}
type PunishRecord struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	UserName  string    `json:"user_name"`
	Reason    string    `json:"reason"`
	PunishPT  float64   `json:"punish_pt"`
	Date      time.Time `json:"date"`
	Timestamp time.Time `json:"timestamp"`
}
type YakumanRecord struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	UserName  string    `json:"user_name"`
	Yakuman   string    `json:"yakuman"`
	Date      time.Time `json:"date"`
	Timestamp time.Time `json:"timestamp"`
}

type AnecdoteRecord struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	UserName  string    `json:"user_name"`
	Content   string    `json:"content"`
	Date      time.Time `json:"date"`
	Timestamp time.Time `json:"timestamp"`
}

type BotData struct {
	Users      map[string]User          `json:"users"`
	Matches    map[string]Match         `json:"matches"`
	Yakumans   map[string]YakumanRecord `json:"yakumans"`
	Anecdotes  map[string]AnecdoteRecord `json:"anecdotes"`
	UserStats  map[string]UserStats     `json:"user_stats"`
	Punishes   map[string]PunishRecord  `json:"punishes"`
}

type UserStats struct {
	UserID        string    `json:"user_id"`
	TotalPT       float64   `json:"total_pt"`
	TotalMatches  int       `json:"total_matches"`
	RankCount     [4]int    `json:"rank_count"`
	LastUpdated   time.Time `json:"last_updated"`
}