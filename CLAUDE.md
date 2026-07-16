# 番剧收藏库 — AI 助手指引

基于 Go + React 的本地番剧收藏管理 Web 应用，局域网访问，苹果风格 UI，淡粉主色调。

## 标准文档索引

开发前务必先阅读对应文档：

| 文档 | 路径 | 用途 |
|------|------|------|
| 需求规格 | [docs/requirements.md](docs/requirements.md) | 功能需求、用户故事、验收标准 |
| 技术规范 | [docs/tech-spec.md](docs/tech-spec.md) | 技术选型、架构设计、数据模型 |
| 设计规范 | [docs/design-guide.md](docs/design-guide.md) | UI 配色、动效参数、交互规则、组件规范 |
| API 文档 | [docs/api-spec.md](docs/api-spec.md) | REST API 接口定义、请求/响应格式 |
| 执行计划 | [docs/implementation.md](docs/implementation.md) | 分阶段开发步骤与验收标准 |
| 开发日志 | [DEVLOG.md](DEVLOG.md) | 每次开发的完成记录与待办事项 |

## 开发工作流

1. **开始前**：阅读 `DEVLOG.md` 了解当前进度和待办
2. **修改前**：阅读对应的 `docs/` 标准文档（需求 → 技术 → 设计 → API）
3. **修改时**：遵循 [design-guide.md](docs/design-guide.md) 的 UI 规范
4. **修改后**：**务必**更新 `DEVLOG.md` 记录完成事项，同步更新涉及的 `docs/` 标准文档
5. **每阶段结束**：对照 [implementation.md](docs/implementation.md) 验收标准确认，勾选完成项

## 技术栈速查

| 层 | 技术 |
|----|------|
| 后端 | Go 1.24+, 仅用标准库 `net/http` |
| 数据库 | `modernc.org/sqlite`（纯 Go，无 CGO） |
| 前端 | React 19 + TypeScript + Vite |
| 样式 | Tailwind CSS v3 |
| 动画 | Framer Motion v12 |
| 拖拽 | @dnd-kit（自由跟随光标 + 实时让位） |
| 构建 | Go `embed` 内嵌前端 dist → 单 .exe |

## 常用命令

```bash
# 后端开发
go run .                        # 启动 Go 服务 (:2233)

# 前端开发
cd frontend
npm run dev                     # 启动 Vite 开发服务器 (:5173)

# 构建
./build.bat                     # 一键构建单文件 .exe

# 启动
./start.bat                     # 静默启动服务
```

## 项目端口

- 后端 API：`2233`
- 前端开发：`5173`（Vite 默认，代理 API 到 2233）

## 前端组件速查

| 组件 | 文件 | 用途 |
|------|------|------|
| App | [App.tsx](frontend/src/App.tsx) | 主应用壳：状态管理、视图切换、分类筛选、弹窗、FAB |
| NavBar | [frontend/src/components/NavBar.tsx](frontend/src/components/NavBar.tsx) | 毛玻璃导航栏：分类标签切换 + 编辑模式切换 + 排行榜入口，支持普通/排行榜双模式 |
| SortableCard | [frontend/src/components/SortableCard.tsx](frontend/src/components/SortableCard.tsx) | 可拖拽卡片容器：封装 @dnd-kit `useSortable` + Framer Motion 入场/退场 |
| AnimeCard | [frontend/src/components/AnimeCard.tsx](frontend/src/components/AnimeCard.tsx) | 卡片纯展示：海报 + 片名(2行) + 纯数字评分(可点击查看短评气泡) + 播放按钮(右下角粉色圆形) + 观看日期 |
| AnimeModal | [frontend/src/components/AnimeModal.tsx](frontend/src/components/AnimeModal.tsx) | 添加/编辑弹窗（桌面：弹性缩放，移动端：Bottom Sheet） |
| LeaderBoard | [frontend/src/components/LeaderBoard.tsx](frontend/src/components/LeaderBoard.tsx) | 评分排行榜：纵向列表、排序切换、排名标记、独立 fetch、同分拖拽排序（使用 position） |
| RatingCircle | [frontend/src/components/RatingCircle.tsx](frontend/src/components/RatingCircle.tsx) | SVG 评分环 + count-up 动画（仅弹窗内使用） |
| EmptyState | [frontend/src/components/EmptyState.tsx](frontend/src/components/EmptyState.tsx) | 空状态占位引导（已不再使用，App.tsx 内联替代） |
| Toast | [frontend/src/components/Toast.tsx](frontend/src/components/Toast.tsx) | 操作反馈通知（success/error） |
| useAnime | [frontend/src/hooks/useAnime.ts](frontend/src/hooks/useAnime.ts) | API Hook：CRUD + 上传 + `request` + reorder |
| useDragSensor | [frontend/src/hooks/useDragSensor.ts](frontend/src/hooks/useDragSensor.ts) | PointerSensor，移动 5px 容差激活 |

## 页面/视图模式

应用使用 **State 驱动视图切换**（无路由库），`App.tsx` 中 `showLeaderboard` 状态控制：
- `false` → 分类浏览主页（看过/在看/想看三个分类标签，每分类内含独立 DndContext）
- `true` → 排行榜页面（NavBar 显示返回按钮 + 标题）
- 页面过渡：`AnimatePresence mode="wait"` + 左右滑动（spring: stiffness 250, damping 24）

如需添加新页面，沿用此模式：在 App.tsx 新增视图 state，条件渲染对应组件。

## 拖拽排序

使用 `@dnd-kit/core` + `@dnd-kit/sortable`（自由跟随光标，实时让位动画）：
- 主页：每个分类拥有独立的 `DndContext` + `SortableContext`，限制同分类内拖拽
- 排行榜：`LeaderBoard` 拥有独立 `DndContext`，限制同评分组内拖拽
- `SortableCard` 封装 `useSortable`，套在 `AnimeCard` 外层
- **编辑模式开关**：NavBar「✏️ 排序」→「✅ 完成」，普通模式卡片不可拖，排序模式自由拖拽
- **拖拽传感器**：`PointerSensor` (distance: 5)
- `useSortable({ disabled: !isEditing })` 控制拖拽开关
- 排序模式下卡片左上角显示 ⠿ 手柄、隐藏 FAB；点击卡片不弹编辑窗
- `handleDragEnd`：`arrayMove()` 计算新顺序 → 乐观更新 state → `PUT /api/anime/reorder` 持久化

## 评分显示

- 卡片/排行榜：纯整数数字 + "分"（如 `8分`），颜色用 `getRatingColor()` 映射
- 短评：点击评分数字弹出气泡展示（Framer Motion 淡入淡出），点击外部关闭
- 未评分显示 `--`（不加"分"）
- 弹窗内：保留 `RatingCircle` SVG 圆环（评分预览用）

## 编码约定

- Go 代码注释使用中文，变量/函数使用英文命名
- React 组件使用 PascalCase，文件名与组件名一致
- Tailwind 中复用颜色使用 `theme.extend.colors` 定义
- Framer Motion 动画参数参考 [docs/design-guide.md](docs/design-guide.md)
