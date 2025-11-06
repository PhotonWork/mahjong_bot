package utils
import (
	"fmt"
	"time"
	// "mahjong_bot/data"
)
func GenerateMahjongID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}



