package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

func main() {
	dbPath := "anime.db"
	if len(os.Args) > 1 {
		dbPath = os.Args[1]
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	// 查询所有有海报的番剧
	rows, err := db.Query("SELECT id, title, poster FROM anime WHERE poster != ''")
	if err != nil {
		log.Fatalf("查询失败: %v", err)
	}
	defer rows.Close()

	type record struct {
		ID     int64
		Title  string
		Poster string
	}
	var records []record
	for rows.Next() {
		var r record
		if err := rows.Scan(&r.ID, &r.Title, &r.Poster); err != nil {
			log.Fatalf("扫描失败: %v", err)
		}
		records = append(records, r)
	}

	renamed := 0
	skipped := 0
	for _, r := range records {
		ext := filepath.Ext(r.Poster)
		baseName := sanitizeFilename(r.Title)
		newFilename := baseName + ext

		// 同名则跳过
		if newFilename == r.Poster {
			skipped++
			continue
		}

		oldPath := filepath.Join("posters", r.Poster)

		// 原文件不存在 → 只更新 DB
		if _, err := os.Stat(oldPath); os.IsNotExist(err) {
			db.Exec("UPDATE anime SET poster=? WHERE id=?", newFilename, r.ID)
			fmt.Printf("⚠️  id=%d 原文件不存在，仅更新DB: %s → %s\n", r.ID, r.Poster, newFilename)
			skipped++
			continue
		}

		// 处理同名冲突
		finalName := newFilename
		counter := 2
		for {
			testPath := filepath.Join("posters", finalName)
			if _, err := os.Stat(testPath); os.IsNotExist(err) {
				break
			}
			baseOnly := strings.TrimSuffix(newFilename, ext)
			finalName = fmt.Sprintf("%s_%d%s", baseOnly, counter, ext)
			counter++
			if counter > 1000 {
				break
			}
		}

		newPath := filepath.Join("posters", finalName)
		if err := os.Rename(oldPath, newPath); err != nil {
			fmt.Printf("❌ id=%d 重命名失败: %v\n", r.ID, err)
			skipped++
			continue
		}

		// 更新 DB
		if _, err := db.Exec("UPDATE anime SET poster=? WHERE id=?", finalName, r.ID); err != nil {
			fmt.Printf("❌ id=%d DB更新失败: %v\n", r.ID, err)
			skipped++
			continue
		}

		fmt.Printf("✅ id=%d: %s → %s\n", r.ID, r.Poster, finalName)
		renamed++
	}

	fmt.Printf("\n━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("迁移完成: %d 已重命名, %d 已跳过\n", renamed, skipped)
}

// sanitizeFilename 将番剧名转为安全文件名
func sanitizeFilename(title string) string {
	result := strings.ReplaceAll(title, " ", "_")

	// 替换 Windows 文件名非法字符
	var builder strings.Builder
	builder.Grow(len(result))
	for _, r := range result {
		switch r {
		case '<', '>', ':', '"', '/', '\\', '|', '?', '*':
			builder.WriteRune('-')
		default:
			builder.WriteRune(r)
		}
	}

	s := builder.String()
	if utf8.RuneCountInString(s) > 200 {
		runes := []rune(s)
		s = string(runes[:200])
	}

	// 去除首尾空格和点（Windows 限制）
	s = strings.TrimLeft(s, " .")
	if s == "" {
		s = "unnamed"
	}

	return s
}

// 检测是否为随机 hex 文件名
var hexPattern = regexp.MustCompile(`^[0-9a-f]{16}\.\w+$`)

func _isRandomHex(filename string) bool {
	return hexPattern.MatchString(filename)
}

func _mustAtoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
