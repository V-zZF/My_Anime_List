# 技术规范

## 技术选型

| 层面 | 选择 | 版本 | 理由 |
|------|------|------|------|
| 后端语言 | Go | ≥1.22 | 编译为单文件 .exe，内存 ~10MB，新路由语法 |
| HTTP 路由 | `net/http` 标准库 | — | Go 1.22 原生支持路径参数，零第三方框架 |
| 数据库 | modernc.org/sqlite | — | 纯 Go 实现，无需 CGO，跨平台编译无痛 |
| 前端框架 | React | 18 | 组件化，生态丰富 |
| 类型系统 | TypeScript | 5.x | 类型安全 |
| 构建工具 | Vite | 5.x | 极速 HMR，ESBuild 打包 |
| CSS 框架 | Tailwind CSS | 3.x | 原子化 CSS，主题定制灵活 |
| 动画库 | Framer Motion | 11.x | 声明式动画，Spring 物理引擎 |
| 前端嵌入 | Go `embed` 标准库 | — | 编译时内嵌 dist，单文件分发 |

## 架构设计

```
┌─────────────────────────────────────────────┐
│              anime-server.exe                │
│                                             │
│  ┌─────────────────────────────────────┐    │
│  │         Go net/http (:2233)          │    │
│  │                                     │    │
│  │  /api/anime      →  handler/anime   │    │
│  │  /api/upload     →  handler/upload  │    │
│  │  /api/posters/*  →  静态文件服务     │    │
│  │  /*              →  SPA fallback    │    │
│  └──────────┬──────────────────────────┘    │
│             │                                │
│  ┌──────────▼──────────────────────────┐    │
│  │         internal/db/sqlite          │    │
│  │  ┌──────────────────────────────┐   │    │
│  │  │        SQLite (anime.db)     │   │    │
│  │  └──────────────────────────────┘   │    │
│  └─────────────────────────────────────┘    │
│                                             │
│  ┌─────────────────────────────────────┐    │
│  │     frontend/dist/ (//go:embed)      │    │
│  │  ┌──────────────────────────────┐   │    │
│  │  │      React SPA (静态文件)    │   │    │
│  │  └──────────────────────────────┘   │    │
│  └─────────────────────────────────────┘    │
└─────────────────────────────────────────────┘
```

## 数据模型

### SQLite 表结构

```sql
CREATE TABLE IF NOT EXISTS anime (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    title            TEXT    NOT NULL,
    category         TEXT    NOT NULL DEFAULT 'wantwatch',
    rating           INTEGER NOT NULL DEFAULT 0,
    note             TEXT    NOT NULL DEFAULT '',
    poster           TEXT    NOT NULL DEFAULT '',
    watch_date       TEXT    NOT NULL DEFAULT '',
    play_link        TEXT    NOT NULL DEFAULT '',
    position         INTEGER NOT NULL DEFAULT 0,
    created_at       TEXT    NOT NULL DEFAULT (datetime('now', 'localtime'))
);

-- category 约束：CHECK(category IN ('watched', 'watching', 'wantwatch'))
-- rating 约束：CHECK(rating >= 0 AND rating <= 10)
-- watch_date 格式：YYYY-MM（如 2026-07），空字符串表示未设置
-- position：排序位置，越小越靠前（用于分类内排序和排行榜同分组内排序）
```

### Go 结构体

```go
type Anime struct {
    ID        int64  `json:"id"`
    Title     string `json:"title"`
    Category  string `json:"category"`
    Rating    int    `json:"rating"`
    Note      string `json:"note"`
    Poster    string `json:"poster"`
    WatchDate string `json:"watch_date"`
    PlayLink  string `json:"play_link"`
    Position  int    `json:"position"`
    CreatedAt string `json:"created_at"`
}
```

### TypeScript 接口

```typescript
interface Anime {
  id: number;
  title: string;
  category: 'watched' | 'watching' | 'wantwatch';
  rating: number;   // 0-10, 0 = 未评分
  note: string;
  poster: string;   // 海报文件名（空字符串 = 无海报）
  watch_date: string; // 观看年月 YYYY-MM，空字符串 = 未设置
  play_link: string;
  position: number;   // 排序位置，越小越靠前
  created_at: string;
}
```

## 排序规则

### 首页（分类浏览）

番剧按分类展示，排序规则：

```
ORDER BY position ASC, watch_date DESC, created_at DESC
```

- `position ASC`：按排序位置升序（越小越靠前）
- `watch_date DESC`：同 position 时按观看日期由晚到早
- 新建番剧 position = 0 排在最前面
- 拖拽排序仅限同一分类内，每个分类有独立的 DndContext
- 删除番剧后同分类后续位置自动压缩

### 排行榜

```
ORDER BY rating DESC/ASC, position ASC
```

- 按评分排序（用户可切换升降序）
- 未评分（rating=0）的番剧排在末尾
- 同评分组内按 `position ASC` 排序
- 拖拽仅限同评分组内，跨评分弹回

## 目录结构

```
anime-collection/
├── main.go                    # Go 入口、路由注册、embed
├── go.mod / go.sum
├── internal/
│   ├── db/
│   │   └── sqlite.go          # DB 初始化、CRUD 函数
│   ├── handler/
│   │   └── anime.go           # HTTP Handler（路由处理）
│   └── model/
│       └── anime.go           # Anime 结构体定义
├── frontend/
│   ├── src/
│   │   ├── App.tsx            # 主应用
│   │   ├── main.tsx           # React 入口
│   │   ├── types.ts           # TypeScript 类型
│   │   ├── index.css          # Tailwind + 全局样式
│   │   ├── components/
│   │   │   ├── NavBar.tsx
│   │   │   ├── AnimeCard.tsx
│   │   │   ├── LeaderBoard.tsx
│   │   │   ├── AnimeModal.tsx
│   │   │   ├── RatingCircle.tsx
│   │   │   ├── EmptyState.tsx
│   │   │   └── Toast.tsx
│   │   └── hooks/
│   │       └── useAnime.ts    # API 调用 Hook
│   ├── index.html
│   ├── package.json
│   ├── tsconfig.json
│   ├── vite.config.ts
│   ├── tailwind.config.js
│   └── postcss.config.js
├── docs/                      # 标准文档
├── build.bat                  # 构建脚本
├── start.bat                  # 启动脚本
├── CLAUDE.md                  # AI 助手指引
├── DEVLOG.md                  # 开发日志
├── README.md                  # 用户说明
└── .gitignore
```

## 依赖清单

### Go (go.mod)

```
module anime-collection
go 1.22
go 1.24
require modernc.org/sqlite v1.x
```

### Node (package.json)

```json
{
  "dependencies": {
    "react": "^18.x",
    "react-dom": "^18.x",
    "framer-motion": "^11.x",
    "@dnd-kit/core": "^6.x",
    "@dnd-kit/sortable": "^10.x",
    "@dnd-kit/utilities": "^3.x"
  },
  "devDependencies": {
    "@types/react": "^18.x",
    "@types/react-dom": "^18.x",
    "typescript": "^5.x",
    "vite": "^5.x",
    "@vitejs/plugin-react": "^4.x",
    "tailwindcss": "^3.x",
    "postcss": "^8.x",
    "autoprefixer": "^10.x"
  }
}
```

## 构建与运行

### 开发模式

```bash
# 终端 1：启动 Go 后端
go run .     # 监听 :2233

# 终端 2：启动前端 dev server
cd frontend && npm run dev   # 监听 :5173，API 代理到 :2233
```

### 生产构建

```bash
# 1. 构建前端
cd frontend && npm run build   # 输出 dist/

# 2. 编译 Go（内嵌 dist）
go build -ldflags="-s -w" -o anime-server.exe .

# 产物：anime-server.exe（单文件，约 11MB）
```

### 运行

```bash
# 直接双击 anime-server.exe
# 或命令行启动：
./anime-server.exe

# 浏览器访问 http://localhost:2233
```

## 安全考虑

- 无用户认证，依赖局域网隔离
- 文件上传限制：仅图片类型，最大 10MB
- SQL 参数化查询（防注入）
- 远程访问需配合反向代理（预留）
