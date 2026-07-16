# 开发日志

## 2026-07-16 — v1.2.1 播放按钮样式优化

### 播放按钮调整（4 轮迭代）
1. **初始调整**：颜色 `#D4687E`、直径翻倍 36→72px、位置改为卡片右下角
2. **缩小**：用户反馈太大，缩小 1/3（72→48px）
3. **改色**：匹配 FAB 添加按钮色值（`bg-primary-600` `#E88398`）
4. **响应式对齐**：从绝对定位改为 flex 布局 → `items-end` 底部对齐
   - 按钮下端与日期下端齐平
   - 固定尺寸 36px mobile / 40px desktop（`w-9 h-9 md:w-10 md:h-10`）
   - SVG 图标同步缩放

### 版本号
- v1.2.0 → **v1.2.1**（package.json / main.go / App.tsx 页脚）

### 发布
- `release/mal-v1.2.1/` + `mal-v1.2.1.zip`（4.7MB）

### 待办
- 无

---

## 2026-07-16 — v1.2.0 播放链接 + 短评气泡

### 新功能：播放链接
- 数据库新增 `play_link TEXT NOT NULL DEFAULT ''` 列（ALTER TABLE + CREATE TABLE）
- Go model 新增 `PlayLink` 字段（`json:"play_link"`）
- API handler 新增 `play_link` 字段输入和校验（非空时须以 `http://` 或 `https://` 开头，最长 2000 字符）
- 前端 AnimeCard：
  - 有播放链接的卡片，海报右下角显示粉色圆形 ▶ 播放按钮
  - 按钮 hover 放大 + 阴影加深
  - 点击播放按钮通过 `e.stopPropagation()` 阻止冒泡，`<a target="_blank">` 新标签页打开
- 前端 AnimeModal：新增「播放链接」输入框（`<input type="url">`，放在短评下方）

### 短评交互优化
- 短评不再直接显示在卡片上，改为点击评分数字弹出气泡展示
- 气泡：白色圆角卡片 + 小三角指示器，Framer Motion 淡入淡出（opacity + scale, 150ms）
- 点击气泡外部或再次点击评分关闭气泡
- 无短评的卡片点击评分无反应

### 版本号
- v1.1.1 → **v1.2.0**（package.json / main.go / App.tsx 页脚）

### 待办
- 无

---

## 2026-07-13

### 完成
- 项目需求沟通确认（番剧收藏库，Go + React，本地部署，苹果风 UI）
- 制定分阶段开发计划（7 阶段渐进式开发）
- 初始化 git 仓库
- 创建项目目录结构
- 编写 CLAUDE.md AI 助手指引
- 编写 docs/ 标准文档（需求、技术、设计、API、执行计划）

- 阶段 1 完成：Go 后端骨架（go mod + SQLite + 基础路由 + 健康检查）
- 阶段 2 完成：Go API 实现（7 个接口全部可用，curl 测试通过）
- 阶段 3 完成：React 前端骨架
  - Vite + React 18 + TypeScript 项目创建
  - Tailwind CSS v3 + Framer Motion + PostCSS 安装配置
  - 自定义粉色主题（primary 系列色阶、apple 功能色、毛玻璃样式）
  - Vite 开发代理 /api → :2233
  - 类型定义 types.ts（Anime, Category, ApiResponse）
  - API Hook useAnime.ts（CRUD + 上传封装）
  - App.tsx 骨架：NavBar（毛玻璃+分类切换+下划线动画）、AnimeCard（海报+评分环）、EmptyState、FAB 按钮
  - 评分环 RatingCircle SVG 组件（颜色随分数 0-10 渐变）
  - 响应式网格（2→3→4 列）+ AnimatePresence
  - 添加 5 条测试数据
  - ✅ 所有验收通过：tsc 无报错、vite build 成功、API 代理正常
  - 调整分类标签顺序为 看过→在看→想看，默认进入「看过」

- 阶段 4 完成：React UI 组件
  - 组件拆分：RatingCircle / AnimeCard / NavBar / EmptyState / Toast / AnimeModal
  - RatingCircle：提取为独立组件，支持自定义 size/strokeWidth/label
  - AnimeCard：点击触发编辑，hover 海报放大效果
  - Toast：spring 动画弹出/消失，自动 2.5s 消失，success/error 双色
  - AnimeModal：添加/编辑双模式，海报上传（点击上传+悬停更换+预览）、片名输入、分类分段选择器、1-10 评分按钮（颜色随分数变化）、短评 textarea + 字数统计
  - 移动端适配：Bottom Sheet 模式（从底部滑入+拖拽指示条+顶部圆角），桌面端居中弹性弹窗
  - 完整 CRUD 流程：添加→Toast 反馈+自动跳转分类、编辑→保存更新、删除→确认删除
  - FAB 添加按钮（右下角粉色圆形 56px，hover/tap 动效）
  - ✅ 所有验收通过：tsc 零报错、vite build 成功、CRUD 端到端测试通过

- 阶段 5 完成：动画与动效
  - 评分环入场动画：圆环从 0 绘制到目标值（800ms cubic-bezier 缓动），数字递增（600ms easeOut count-up），useCountUp 自定义 Hook
  - 卡片网格 stagger 入场：容器 staggerChildren: 0.05 + delayChildren: 0.1，每张卡片错落入场
  - 卡片悬浮抬起：whileHover y: -4px + 阴影加深 + 海报图片放大 5%
  - 卡片点击反馈：whileTap scale: 0.97
  - 卡片退出动画：缩小 0.85 + 淡出（200ms easeIn）
  - 删除过渡优化：AnimatePresence mode="popLayout" 其他卡片平滑填补空位
  - 导航栏入场：从上方滑入（spring, delay 0.05s）
  - 分类标签：whileHover scale 1.05 + whileTap 0.95
  - 评分按钮：whileHover scale 1.15 + whileTap 0.9（弹窗内）
  - 分类选择按钮：whileHover scale 1.03 + whileTap 0.96
  - EmptyState 入场：emoji 弹性放大 + 文字淡入上移
  - FAB 按钮：入场弹性弹出（delay 0.3s spring）
  - 加载动画：渐变粉色圆环 spinner
  - 海报底部渐变遮罩（衬托信息文字）
  - ✅ tsc 零报错、vite build 成功

- 全局端口变更：9527 → 2233（main.go、vite.config、CLAUDE.md、全部 docs/）

- 阶段 6 完成：联调与嵌入
  - Go `//go:embed frontend/dist` 嵌入 React SPA
  - `fs.Sub` 提取子文件系统 + `http.FileServerFS` 提供前端静态资源
  - spaHandler：先匹配文件，不存在则 fallback 到 index.html（支持前端路由）
  - Go build `-ldflags="-s -w"` 瘦身 → anime-server.exe（11MB，低于 15MB 目标）
  - 验证：前端 HTML/JS/CSS 正常返回、API CRUD 正常、SPA 路由 fallback 正常、静态资源 200
  - 单文件即可运行，数据库和 posters 目录自动创建

- 阶段 7 完成：打包与部署
  - `build.bat`：一键构建（npm build → go build），带错误提示
  - `start.bat`：启动脚本，显示本机 IP 地址方便局域网访问
  - `start.vbs`：静默启动（无控制台窗口），开机自启用
  - `install-startup.bat`：设置开机自启（PowerShell 创建快捷方式到启动文件夹）
  - `uninstall-startup.bat`：取消开机自启（删除启动文件夹快捷方式）
  - `README.md`：完整用户指南（安装、使用、开机自启、备份、常见问题）
  - ✅ 构建验证通过，前端/API/静态资源全部正常

### 项目完成 🎉
- 7 阶段全部完成，单文件 .exe（11MB）可交付使用

### UI 细节优化
- 导航栏 tab 下划线居中修复：`left-1/2 -translate-x-1/2` → `left-0 right-0 mx-auto`
- 片名显示两行：`line-clamp-2`，高度不够时省略号截断
- 短评显示两行：`line-clamp-2`，和片名一致
- 页脚署名：页面底部灰色小字 "Made by VzZF"

### 观看年月功能
- 数据库：`watch_date TEXT NOT NULL DEFAULT ''` + `ALTER TABLE` 兼容旧数据
- Go model/handler：新增 `WatchDate` 字段 + `validWatchDate()` YYYY-MM 格式校验
- 前端弹窗：`<input type="month">` 浏览器原生年月选择器
- 前端卡片：`📅 2026-07` 灰色小字显示（仅设有日期时显示）
- 排序逻辑：`ORDER BY watch_date DESC, created_at DESC`（由晚到早）
- ✅ go build 通过、API CRUD 测试通过、排序正确

### 排序 Bug 修复
- 根因：`useAnime.ts` 中 `create()` 无条件 prepend、`update()` 原地替换，破坏了服务端的 `watch_date DESC` 排序
- 修复：新增 `sortByWatchDate()` 本地排序函数，`create`/`update` 乐观更新后调用排序
- ✅ tsc 零报错、修复后新增/编辑番剧排序正确

### 评分排行榜
- 入口：NavBar 右上角"🏆 排行"按钮
- 页面切换：State 驱动视图切换 + Framer Motion 左右滑动过渡
- 排行榜模式：NavBar 切换为"← 返回 | 🏆 评分排行榜"布局
- LeaderBoard 组件（新建）：
  - 纵向列表，每项：海报缩略图 + 排名 + 片名 + 观看日期 + 评分环
  - 前三名金/银/铜排名标记
  - 排序切换按钮（从高到低 / 从低到高）
  - Stagger 入场动画
  - 点击条目可打开编辑弹窗
  - 无评分番剧排在末尾
- 数据流：LeaderBoard 独立 fetch 全部番剧，前端按 rating 排序
- 排行榜模式下隐藏 FAB 添加按钮
- ✅ tsc 零报错、vite build 成功、go build 成功

### 文档补全
- DEVLOG.md：记录排序修复 + 排行榜功能
- docs/requirements.md：补充 watch_date + 排行榜需求
- docs/tech-spec.md：补充 watch_date 字段
- docs/design-guide.md：补充 LeaderBoard 组件规范
- docs/api-spec.md：补充 watch_date 示例
- docs/implementation.md：更新阶段勾选 + 新增排行榜阶段
- CLAUDE.md：补充 LeaderBoard 组件说明

### 待办
- 无（所有阶段已完成）

---

## 2026-07-14 — v1.1.0

### 拖动排序
- 新增 `position` 字段全栈（SQLite ALTER TABLE + Go model + handler + 类型）
- 新增 `PUT /api/anime/reorder` 批量排序接口
- 新建卡片 position=0 自动排最前面
- 排序规则：`ORDER BY position ASC, watch_date DESC, created_at DESC`
- 前端使用 Framer Motion `<Reorder.Group>` + `<Reorder.Item>`（零新依赖）
- 拖动时卡片放大 + 阴影加深，松手后批量持久化
- 按分类独立排序（看过/在看/想看各自排列）

### UI 优化
- 片名对齐：`min-h-[2.75rem]` 保证不足两行的标题也占两行空间
- 去评分圆环：卡片和排行榜改为纯整数数字（颜色随分值变化），弹窗保留圆环预览
- 排行榜评分：`text-2xl font-bold` 大号醒目数字
- 六列布局：`xl:grid-cols-5 2xl:grid-cols-6`，容器 `max-w-[1600px]`

### 版本号
- v1.0.0 → **v1.1.0**（package.json / main.go / App.tsx 页脚）

### 待办
- 无

---

## 2026-07-14 — v1.2.0

### 拖拽体验重构
- **替换拖拽库**：Framer Motion `<Reorder.Group>` → `@dnd-kit/core` + `@dnd-kit/sortable`
  - 卡片自由跟随光标移动（X/Y 均不限）
  - 其他卡片实时让位动画
  - 新增 `SortableCard` 组件（封装 `useSortable` + 入场/退场动效）
  - AnimeCard 改为纯展示组件（移除 Framer Motion 外层）

### 编辑模式开关（替换长按方案）
- **问题**：长按拖拽与浏览器原生行为冲突（iOS 放大镜、Android 长按菜单）
- **方案**：NavBar 新增「✏️ 排序」→「✅ 完成」编辑模式切换按钮
  - 普通模式：点击卡片 → 编辑弹窗，卡片不可拖拽
  - 排序模式：点击卡片无反应，卡片可自由拖拽
  - 卡片左上角显示 ⠿ 拖拽手柄（编辑模式专属）
  - 编辑模式下隐藏 FAB 添加按钮和排行榜入口
  - 切换视图自动退出编辑模式
- `PointerSensor` + `activationConstraint: { distance: 5 }`（移动 5px 即拖拽，无延迟）
- `useSortable({ disabled: !isEditing })` 控制拖拽开关

### 排行榜拖拽排序
- 排行榜同样使用编辑模式开关（NavBar 右侧 ✏️/✅ 按钮）
- 排序规则：`rating DESC/ASC, position ASC`（同分内按 position 排列）
- **仅限同评分组内拖拽**：跨评分拖动自然弹回
- 拖拽后只更新该评分组的 position，不改变相邻分组

### 评分加「分」字
- 卡片：`8分`（数字 `text-lg font-bold`，"分" `text-xs`）
- 排行榜：`9分`（数字 `text-2xl font-bold`，"分" `text-sm`）
- 未评分保持 `--`（不加"分"）

### 新增依赖
- `@dnd-kit/core` `@dnd-kit/sortable` `@dnd-kit/utilities`（合计 ~40KB gzipped）

### 版本号
- v1.1.0 → **v1.2.0**（package.json / main.go / App.tsx 页脚）

### 待办
- 无

## 2026-07-16 — v1.1.1

### Bug 修复：分类保存卡死
- **症状**：编辑番剧分类后点保存，按钮一直转圈，系统卡死
- **根因**：`internal/db/sqlite.go` `CompactPositions()` 死锁
  - `SetMaxOpenConns(1)` 只有一条连接
  - 函数先 `DB.Query()` 打开 rows 占住连接，再 `DB.Begin()` 等连接 → 同 goroutine 死锁
- **修复**：先 `DB.Begin()` 启动事务，再 `tx.Query()` 查询，读写在同一事务内完成
- **影响范围**：仅改分类时触发（`anime.go` 有 `if existing.Category != oldCategory` 守卫）

### Bug 修复：排序模式原位卡片不消失
- **症状**：排序编辑模式拖动卡片时，原位卡片仍可见（应消失，只保留跟随光标的克隆体）
- **根因**：`SortableCard.tsx` CSS 类 `opacity-0` 被 Framer Motion `animate="visible"` 内联 `opacity: 1` 覆盖
- **修复**：`animate` 改为动态值 `animate={isDragging ? { opacity: 0 } : "visible"}`
- **附带修复**：`LeaderBoard.tsx` 同样改为 `animate={isDragging ? { opacity: 0 } : undefined}`

### 版本号
- v1.1.0 → **v1.1.1**（package.json / main.go / App.tsx 页脚）

### 版本
- **当前版本：v1.1.1**
  - `frontend/package.json` → `"version": "1.1.1"`
  - `main.go` → `const appVersion = "1.1.1"`（启动日志 + `/api/version` 端点）
  - `App.tsx` 页脚 → `Made by VzZF · v1.1.1`

### 备注
- 端口：2233
- Go 版本：1.26.5
- Go 代理：已配置镜像加速
- 编译产物：mal.exe（11MB）
