package db

import (
	"database/sql"
	"fmt"
	"time"

	"mal/internal/model"

	_ "modernc.org/sqlite"
)

// DB 全局数据库实例
var DB *sql.DB

// Init 初始化数据库连接并建表
func Init(dbPath string) error {
	var err error
	DB, err = sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("打开数据库失败: %w", err)
	}

	// 连接池配置（SQLite 建议单连接）
	DB.SetMaxOpenConns(1)
	DB.SetConnMaxLifetime(time.Hour)

	// 建表
	if err := createTable(); err != nil {
		return fmt.Errorf("建表失败: %w", err)
	}

	// 兼容旧数据库：添加各列
	DB.Exec("ALTER TABLE anime ADD COLUMN watch_date TEXT NOT NULL DEFAULT ''")
	DB.Exec("ALTER TABLE anime ADD COLUMN position INTEGER NOT NULL DEFAULT 0")
	DB.Exec("ALTER TABLE anime ADD COLUMN leaderboard_position INTEGER NOT NULL DEFAULT 0")
	DB.Exec("ALTER TABLE anime ADD COLUMN play_link TEXT NOT NULL DEFAULT ''")

	return nil
}

// createTable 创建 anime 表
func createTable() error {
	sqlStmt := `
		CREATE TABLE IF NOT EXISTS anime (
			id                   INTEGER PRIMARY KEY AUTOINCREMENT,
			title                TEXT    NOT NULL,
			category             TEXT    NOT NULL DEFAULT 'wantwatch',
			rating               INTEGER NOT NULL DEFAULT 0,
			note                 TEXT    NOT NULL DEFAULT '',
			poster               TEXT    NOT NULL DEFAULT '',
			watch_date           TEXT    NOT NULL DEFAULT '',
			play_link            TEXT    NOT NULL DEFAULT '',
			position             INTEGER NOT NULL DEFAULT 0,
			leaderboard_position INTEGER NOT NULL DEFAULT 0,
			created_at           TEXT    NOT NULL DEFAULT (datetime('now', 'localtime'))
		);
		`
	_, err := DB.Exec(sqlStmt)
	return err
}

// Close 关闭数据库连接
func Close() {
	if DB != nil {
		DB.Close()
	}
}

// ========== 基础 CRUD 函数 ==========

// 全字段扫描列表（用于 SELECT 查询）
const listQuery = "SELECT id, title, category, rating, note, poster, watch_date, play_link, position, leaderboard_position, created_at FROM anime"
const getQuery = "SELECT id, title, category, rating, note, poster, watch_date, play_link, position, leaderboard_position, created_at FROM anime WHERE id = ?"

func scanAnime(rows *sql.Rows) (*model.Anime, error) {
	var a model.Anime
	err := rows.Scan(&a.ID, &a.Title, &a.Category, &a.Rating, &a.Note, &a.Poster, &a.WatchDate,
		&a.PlayLink, &a.Position, &a.LeaderboardPosition, &a.CreatedAt)
	return &a, err
}

func scanAnimeRow(row *sql.Row) (*model.Anime, error) {
	var a model.Anime
	err := row.Scan(&a.ID, &a.Title, &a.Category, &a.Rating, &a.Note, &a.Poster, &a.WatchDate,
		&a.PlayLink, &a.Position, &a.LeaderboardPosition, &a.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &a, err
}

// ListAnime 获取番剧列表，可按分类过滤
func ListAnime(category string) ([]model.Anime, error) {
	var rows *sql.Rows
	var err error

	if category == "" {
		// 排行榜：按 leaderboard_position 降序（新→旧）
		rows, err = DB.Query(listQuery + " ORDER BY rating DESC, leaderboard_position DESC")
	} else {
		// 主页：按月份降序（晚→早），同月内按 position 升序
		rows, err = DB.Query(listQuery+" WHERE category = ? ORDER BY watch_date DESC, position ASC, created_at DESC", category)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Anime
	for rows.Next() {
		a, err := scanAnime(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *a)
	}
	return list, rows.Err()
}

// GetAnime 获取单个番剧
func GetAnime(id int64) (*model.Anime, error) {
	return scanAnimeRow(DB.QueryRow(getQuery, id))
}

// CreateAnime 创建番剧
func CreateAnime(a *model.Anime) (int64, error) {
	result, err := DB.Exec(
		"INSERT INTO anime (title, category, rating, note, poster, watch_date, play_link, position, leaderboard_position) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		a.Title, a.Category, a.Rating, a.Note, a.Poster, a.WatchDate, a.PlayLink, a.Position, a.LeaderboardPosition,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// UpdateAnime 更新番剧所有字段
func UpdateAnime(id int64, a *model.Anime) error {
	_, err := DB.Exec(
		"UPDATE anime SET title=?, category=?, rating=?, note=?, poster=?, watch_date=?, play_link=?, position=?, leaderboard_position=? WHERE id=?",
		a.Title, a.Category, a.Rating, a.Note, a.Poster, a.WatchDate, a.PlayLink, a.Position, a.LeaderboardPosition, id,
	)
	return err
}

// DeleteAnime 删除番剧
func DeleteAnime(id int64) error {
	_, err := DB.Exec("DELETE FROM anime WHERE id = ?", id)
	return err
}

// ========== 排序相关函数 ==========

// UpdatePositions 批量更新主页排序位置（事务保证原子性）
func UpdatePositions(items []struct {
	ID       int64 `json:"id"`
	Position int   `json:"position"`
}) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, item := range items {
		if _, err := tx.Exec("UPDATE anime SET position=? WHERE id=?", item.Position, item.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// UpdateLeaderboardPositions 批量更新排行榜排序位置（事务保证原子性）
func UpdateLeaderboardPositions(items []struct {
	ID       int64 `json:"id"`
	Position int   `json:"position"`
}) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, item := range items {
		if _, err := tx.Exec("UPDATE anime SET leaderboard_position=? WHERE id=?", item.Position, item.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetMaxPosition 获取某分类最大 position（用于新卡片插入末尾）
func GetMaxPosition(category string) int {
	var maxPos int
	err := DB.QueryRow(
		"SELECT COALESCE(MAX(position), -1) FROM anime WHERE category = ?", category,
	).Scan(&maxPos)
	if err != nil {
		return 0
	}
	return maxPos + 1
}

// GetMaxLeaderboardPosition 获取排行榜最大 leaderboard_position
func GetMaxLeaderboardPosition() int {
	var maxPos int
	err := DB.QueryRow(
		"SELECT COALESCE(MAX(leaderboard_position), -1) FROM anime",
	).Scan(&maxPos)
	if err != nil {
		return 0
	}
	return maxPos + 1
}

// ShiftPositionsForWatchDate 将同分类+同月内所有 position >= 当前值的项 +1
// 用于新卡片插入月份组开头时，为 position 0 空出位置
func ShiftPositionsForWatchDate(category, watchDate string) error {
	_, err := DB.Exec(
		"UPDATE anime SET position = position + 1 WHERE category = ? AND watch_date = ?",
		category, watchDate,
	)
	return err
}

// CompactPositions 删除后压缩同分类 position（消除空位）
func CompactPositions(category string) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.Query(
		"SELECT id FROM anime WHERE category = ? ORDER BY position ASC", category,
	)
	if err != nil {
		return err
	}
	defer rows.Close()

	i := 0
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE anime SET position=? WHERE id=?", i, id); err != nil {
			return err
		}
		i++
	}
	rows.Close()
	return tx.Commit()
}
