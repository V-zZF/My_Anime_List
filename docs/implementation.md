# 分阶段执行计划

## 概述

本文件定义番剧收藏库的 7 阶段渐进开发计划。每阶段有明确的**输入**（依赖前一阶段的产出）、**产出**（本阶段交付物）和**验收标准**（如何确认完成）。

**原则**：一次只做一件事，每阶段做完停下来确认。

---

## 阶段 0：工程骨架 ✅

**目标**：搭好项目"骨架"，此后所有开发有章可循

| 项 | 内容 | 状态 |
|----|------|------|
| 初始化 git | `git init`，创建 `.gitignore` | ✅ |
| 创建目录结构 | `docs/`, `internal/`, `frontend/` 等 | ✅ |
| 编写 CLAUDE.md | AI 助手指引 | ✅ |
| 编写 DEVLOG.md | 开发日志 | ✅ |
| 编写 docs/requirements.md | 需求规格 | ✅ |
| 编写 docs/tech-spec.md | 技术选型与架构 | ✅ |
| 编写 docs/design-guide.md | UI 设计规范 | ✅ |
| 编写 docs/api-spec.md | API 接口文档 | ✅ |
| 编写 docs/implementation.md | 本文件 | ✅ |

---

## 阶段 1：Go 后端骨架

**目标**：Go 服务能启动，数据库能建表

**前置依赖**：阶段 0（目录结构就绪）

### 任务清单

- [x] 初始化 Go module（`go mod init anime-collection`）
- [x] 安装 modernc.org/sqlite 依赖
- [x] 编写 `internal/model/anime.go`（Anime 结构体 + JSON 标签）
- [x] 编写 `internal/db/sqlite.go`（初始化连接、建表、插入测试数据）
- [x] 编写 `main.go`（启动 HTTP 服务 :2233，注册路由占位，健康检查端点）
- [x] 确认 `go run .` 启动成功，`anime.db` 自动创建

### 验收标准

1. `go run .` 无报错启动
2. 浏览器访问 `http://localhost:2233/api/health` 返回 `{"ok":true}`
3. `anime.db` 文件存在于项目根目录
4. 数据库 `anime` 表结构正确（可用 SQLite 工具查看）

---

## 阶段 2：Go API 实现

**目标**：所有后端 API 可用，curl 能测通

**前置依赖**：阶段 1（数据库就绪）

### 任务清单

- [x] 编写 `internal/handler/anime.go`：
  - `GET /api/anime` — 列表查询（支持 `?category=` 过滤）
  - `GET /api/anime/{id}` — 单条查询
  - `POST /api/anime` — 创建（JSON body 校验）
  - `PUT /api/anime/{id}` — 更新（部分字段更新）
  - `DELETE /api/anime/{id}` — 删除（级联删除海报文件）
- [x] 编写文件上传 Handler：
  - `POST /api/upload` — multipart 接收、类型校验、重命名、保存
- [x] 静态文件：`GET /api/posters/{filename}` 提供图片
- [x] SPA fallback：非 `/api` 请求返回占位页
- [x] CORS 处理：开发模式允许跨域

### 验收标准

```bash
# 创建番剧
curl -X POST http://localhost:2233/api/anime \
  -H "Content-Type: application/json" \
  -d '{"title":"测试番剧","category":"watching","rating":8}'

# 查询列表
curl http://localhost:2233/api/anime?category=watching

# 更新
curl -X PUT http://localhost:2233/api/anime/1 \
  -H "Content-Type: application/json" \
  -d '{"rating":9}'

# 删除
curl -X DELETE http://localhost:2233/api/anime/1
```

---

## 阶段 3：React 前端骨架

**目标**：前端项目能跑，页面渲染出基础结构

**前置依赖**：阶段 2（API 可用）

### 任务清单

- [x] Vite 创建 React + TypeScript 项目
- [x] 安装 Tailwind CSS + Framer Motion + PostCSS
- [x] 配置 Tailwind（粉色主题、字体、圆角）
- [x] 配置 Vite（代理 `/api` → `localhost:2233`）
- [x] 编写 `types.ts`（Anime 接口）
- [x] 编写 `hooks/useAnime.ts`（fetch 封装）
- [x] 编写 `App.tsx` 骨架（导航栏占位 + 三分类内容区）
- [x] 确认 `npm run dev` 正常，页面可访问

### 验收标准

1. `npm run dev` 启动，浏览器访问 `http://localhost:5173`
2. 页面显示导航栏占位和三个分类标签
3. 浏览器 DevTools Network 确认 API 代理正常
4. 控制台无报错

---

## 阶段 4：React UI 组件

**目标**：所有功能组件完成，交互可用（还差动画）

**前置依赖**：阶段 3（前端骨架）

### 任务清单

- [x] `NavBar.tsx` — 毛玻璃导航栏 + 三段分类切换 + 下划线指示器
- [x] `AnimeCard.tsx` — 海报 + 片名（可编辑）+ 评分环 + 短评预览
- [x] `RatingCircle.tsx` — SVG 圆形评分进度环
- [x] `AnimeModal.tsx` — 添加/编辑弹窗（上传海报、表单字段）
- [x] `EmptyState.tsx` — 空分类引导
- [x] `Toast.tsx` — 操作反馈提示
- [x] 移动端适配（Bottom Sheet、FAB 按钮、响应式列数）

### 验收标准

1. 所有组件渲染正确
2. 能添加番剧（含上传海报）
3. 能编辑片名、评分、分类
4. 能删除番剧
5. 分类切换正常，数据隔离
6. 手机端布局正常

---

## 阶段 5：动画与动效

**目标**：苹果级流畅动效

**前置依赖**：阶段 4（UI 组件完成）

### 任务清单

- [x] 卡片入场 Stagger（`AnimatePresence` + `variants`）
- [x] 弹窗 Spring 弹性动画 + 毛玻璃遮罩渐现
- [x] 删除过渡（卡片缩小 + 淡出）
- [x] 分类切换卡片重新排列（`layout` 动画）
- [x] 评分环入场动画（圆环从 0 绘制到目标值）
- [x] 下划线滑动动画
- [x] 按钮 hover/active 微交互
- [x] Toast 弹出/消失动画

### 验收标准

1. 所有动效流畅，60fps 无卡顿
2. 弹窗出现/消失自然，有弹性感
3. 添加/删除卡片有过渡动画
4. 评分环数字递增动画正确
5. 分类切换时指示器平滑滑动

---

## 阶段 6：联调与嵌入

**目标**：前后端合并为单个 .exe

**前置依赖**：阶段 5（前端完成）

### 任务清单

- [x] 前端 `npm run build` 生成 dist
- [x] Go 端使用 `//go:embed frontend/dist` 嵌入静态文件
- [x] 调整 SPA fallback 逻辑指向内嵌文件
- [x] 联调测试：启动 .exe → 浏览器 → 完整功能走通
- [x] 后端参数校验完善
- [x] 错误处理补全（文件不存在、数据库错误等）
- [x] 边界测试（空数据、大图片、特殊字符、长文本）

### 验收标准

1. `go build` 生成 `anime-server.exe`
2. 双击 exe 启动，浏览器访问 `http://localhost:2233`
3. 所有功能正常（添加/编辑/删除/上传/分类切换）
4. 仅一个 .exe 文件即可运行（数据库和海报目录自动创建）

---

## 阶段 7：打包与部署

**目标**：交付成品 + 说明文档

**前置依赖**：阶段 6（单 exe 可用）

### 任务清单

- [x] 编写 `build.bat`（一键构建：npm build → go build）
- [x] 编写 `start.bat`（静默启动 .exe）
- [x] 编写 `README.md`（用户使用说明）
- [x] 验证开机启动（startup 文件夹 + start.bat）
- [x] 资源占用测试（.exe <15MB, 内存 <20MB）
- [x] 局域网多设备访问测试
- [x] 最终清理（删除临时文件，确认 .gitignore）

### 验收标准

1. `build.bat` 执行成功，生成 `anime-server.exe`
2. `start.bat` 静默启动，无命令行窗口
3. README 按步骤操作能跑通
4. 开机自启验证通过
5. .exe 大小 <15MB，内存 <20MB
6. 手机/平板连同一 WiFi 能访问

---

## 阶段 8：排序修复 + 评分排行榜 + 文档补全

**目标**：修复观看日期排序 Bug、添加评分排行榜页面、文档同步更新

**前置依赖**：阶段 7（打包完成）

### 任务清单

- [x] 修复 `useAnime.ts` 中 create/update 破坏排序的 Bug（`sortByWatchDate` 本地排序）
- [x] 导出 `request` 函数供 LeaderBoard 组件独立请求数据
- [x] 新建 `LeaderBoard.tsx` 组件（纵向列表、评分排序、排名标记）
- [x] NavBar 右上角添加"🏆 排行"入口按钮
- [x] NavBar 排行榜模式（返回按钮 + 标题切换）
- [x] App.tsx 页面过渡动画（左右滑动）
- [x] 排行榜模式下隐藏 FAB 按钮
- [x] 更新 `docs/requirements.md`（补充 watch_date + 排行榜需求）
- [x] 更新 `docs/tech-spec.md`（补充 watch_date 字段 + LeaderBoard 组件）
- [x] 更新 `docs/design-guide.md`（补充 LeaderBoard 组件规范）
- [x] 更新 `docs/api-spec.md`（补充 watch_date 到接口示例）
- [x] 更新 `docs/implementation.md`（勾选已完成阶段 + 新增阶段 8）
- [x] 更新 `DEVLOG.md`（记录排序修复 + 排行榜）
- [x] 更新 `CLAUDE.md`（补充 LeaderBoard 组件说明）

### 验收标准

1. 新增/编辑番剧后列表保持按 watch_date 由晚到早排序
2. 右上角"排行"按钮可见，点击进入排行榜页面
3. 排行榜纵向列表，评分从高到低排列，前三名有特殊标记
4. 正序/倒序切换正常
5. "返回"按钮回到分类页面，页面过渡动画流畅
6. tsc 零报错、vite build 成功、go build 成功

---

## 阶段 9：拖动排序 + UI 优化

**目标**：卡片拖拽排序、片名对齐、评分纯数字、六列布局

**前置依赖**：阶段 8（排行榜完成）

### 任务清单

- [x] 数据库 `position` 字段（ALTER TABLE + CREATE TABLE）
- [x] Go model/handler 增加 Position 字段
- [x] 新增 `PUT /api/anime/reorder` 批量排序接口
- [x] 前端 types + hook 增加 position + reorder 函数
- [x] Framer Motion `<Reorder.Group>` 拖拽排序
- [x] 片名 `min-h-[2.75rem]` 对齐
- [x] 卡片评分去圆环改纯数字
- [x] 排行榜评分大号醒目数字
- [x] 六列布局 `xl:grid-cols-5 2xl:grid-cols-6`
- [x] 版本号 v1.0.0 → v1.1.0

### 验收标准

1. 拖动卡片到新位置，松手后位置持久化
2. `go build` + `tsc` + `vite build` 全通过
3. 片名短标题留两行空间对齐
4. 卡片和排行榜显示整数评分（无圆环）
5. 宽屏 1536px+ 显示 6 列

---

## 阶段 10：拖拽重构 + 长按激活 + 排行榜拖拽 + 评分加「分」

**目标**：@dnd-kit 替换 Framer Motion Reorder，自由跟随拖拽 + 长按激活 + 排行榜同分排序

**前置依赖**：阶段 9（拖动排序已完成）

### 任务清单

- [x] 安装 `@dnd-kit/core` `@dnd-kit/sortable` `@dnd-kit/utilities`
- [x] 新建 `SortableCard.tsx`（封装 `useSortable` + 入场/退场动效）
- [x] 重构 `AnimeCard.tsx`（移除 Framer Motion 外层，改纯展示组件）
- [x] 重写 `App.tsx` 拖拽：`DndContext` + `SortableContext` + 编辑模式开关（✏️/✅ 按钮）
- [x] 重构 `LeaderBoard.tsx`：@dnd-kit 拖拽 + 同分限制弹回 + 编辑模式 + 评分加「分」
- [x] 评分数字后加「分」字（`AnimeCard` + `LeaderBoard`，未评分保持 `--`）
- [x] 版本号 v1.1.0 → v1.2.0

### 验收标准

1. 卡片自由跟随光标/手指移动（不限 X/Y），其他卡片实时让位
2. 编辑模式开关：点「✏️ 排序」进入排序模式，卡片显示 ⠿ 手柄可自由拖拽；点「✅ 完成」退出
3. 排行榜仅限同评分组内拖拽，跨评分自然弹回
4. 已评分显示 `8分`，未评分显示 `--`
5. tsc 零报错、vite build 成功、go build 成功

---

## 阶段 11：播放链接 + 短评气泡

**目标**：新增播放链接字段，短评改为点击评分弹出气泡；版本 v1.1.1 → v1.2.0

**前置依赖**：阶段 10（拖拽重构完成）

### 任务清单

- [x] 数据库 migration：添加 `play_link` 字段
- [x] Go model + handler：增加 `PlayLink` 字段与校验
- [x] 前端 types.ts：增加 `play_link` 类型
- [x] AnimeCard：海报右下角粉色圆形播放按钮（有链接时显示），评分数字可点击弹出短评气泡
- [x] AnimeModal：新增「播放链接」URL 输入框
- [x] 版本号 v1.1.1 → v1.2.0
- [x] 文档更新：requirements + tech-spec + design-guide + api-spec + implementation + CLAUDE.md

### 验收标准

1. 添加/编辑番剧时可填写播放链接，保存后卡片海报右下角显示粉色 ▶ 圆形按钮
2. 有短评的卡片，点击评分数字弹出白色圆角气泡显示短评，点击外部关闭
3. 无播放链接时按钮不显示，无短评时点击评分无气泡
4. 弹窗中「播放链接」输入框正常工作
5. tsc 零报错、vite build 成功、go build 成功

---

## 里程碑总览

```
阶段 0  ✅ 工程骨架
阶段 1  ✅ Go 后端骨架
阶段 2  ✅ Go API 实现
阶段 3  ✅ React 前端骨架
阶段 4  ✅ React UI 组件
阶段 5  ✅ 动画与动效
阶段 6  ✅ 联调与嵌入
阶段 7  ✅ 打包与部署
阶段 8  ✅ 排序修复 + 排行榜 + 文档补全
阶段 9  ✅ 拖动排序 + UI 优化
阶段 10 ✅ 拖拽重构 + 长按激活 + 排行榜拖拽 + 评分加「分」
阶段 11 ✅ 播放链接 + 短评气泡
```