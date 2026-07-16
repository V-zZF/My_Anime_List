package model

// Anime 番剧数据结构
type Anime struct {
	ID                  int64  `json:"id"`
	Title               string `json:"title"`
	Category            string `json:"category"`             // "watched" | "watching" | "wantwatch"
	Rating              int    `json:"rating"`               // 0-10, 0 表示未评分
	Note                string `json:"note"`                 // 个人短评
	Poster              string `json:"poster"`               // 海报文件名，空字符串表示无海报
	WatchDate           string `json:"watch_date"`           // 观看年月，格式 YYYY-MM，空字符串表示未设置
	PlayLink            string `json:"play_link"`            // 播放链接，空字符串表示未设置
	Position            int    `json:"position"`             // 主页排序位置（同分类内），越小越靠前
	LeaderboardPosition int    `json:"leaderboard_position"` // 排行榜排序位置，越大越靠前
	CreatedAt           string `json:"created_at"`
}

// 分类常量
const (
	categoryWatched   = "watched"
	categoryWatching  = "watching"
	categoryWantWatch = "wantwatch"
)

// ValidCategory 检查分类是否合法
func ValidCategory(c string) bool {
	return c == categoryWatched || c == categoryWatching || c == categoryWantWatch
}

// ValidRating 检查评分是否合法
func ValidRating(r int) bool {
	return r >= 0 && r <= 10
}
