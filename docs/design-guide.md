# UI 设计规范

## 设计原则

遵循 Apple Human Interface Guidelines 核心理念：**清晰、顺从、深度**。

- 信息层级分明，减少视觉噪音
- 圆角 + 柔和阴影营造物理质感
- 毛玻璃效果传达层级关系
- 弹性动画模拟真实物理
- 交互反馈即时且可预测

---

## 配色方案

### 主色系（淡粉）

| 用途 | 色值 | Tailwind |
|------|------|----------|
| 主色 | `#F8A5B6` | `primary` |
| 主色浅 | `#FDE8ED` | `primary-100` |
| 主色深（hover） | `#E88398` | `primary-600` |
| 主色更深（active） | `#D4687E` | `primary-700` |

### 中性色

| 用途 | 色值 | Tailwind |
|------|------|----------|
| 页面背景 | `#FAFAFA` | 暖白 |
| 卡片背景 | `#FFFFFF` | 纯白 |
| 毛玻璃背景 | `rgba(255,255,255,0.72)` | — |
| 主文字 | `#2D2D2D` | `text-gray-800` |
| 次要文字 | `#8E8E93` | 苹果灰 |
| 边框/分割线 | `#E5E5EA` | 浅灰 |

### 功能色

| 用途 | 色值 |
|------|------|
| 成功 | `#34C759`（苹果绿） |
| 警告 | `#FF9500`（苹果橙） |
| 错误 | `#FF3B30`（苹果红） |
| 未评分 | `#C7C7CC`（浅灰） |

### 评分环颜色映射

| 分数范围 | 颜色 |
|----------|------|
| 0（未评分） | `#E5E5EA` |
| 1-3 | `#C7C7CC` |
| 4-5 | `#F8A5B6`（浅粉） |
| 6-7 | `#F08080`（珊瑚粉） |
| 8-9 | `#E88398`（深粉） |
| 10 | `#E2556B`（红粉，满分特别色） |

---

## 字体

| 用途 | 字体 | 备选 |
|------|------|------|
| 标题/导航 | `-apple-system, BlinkMacSystemFont` | 系统默认，苹方 |
| 正文 | `"PingFang SC", "Hiragino Sans GB"` | 中文字体优先 |
| 数字/评分 | `"SF Pro Display", -apple-system` | 等宽数字 |

Tailwind 配置：
```js
fontFamily: {
  sans: ['-apple-system', 'BlinkMacSystemFont', '"PingFang SC"', '"Hiragino Sans GB"', 'sans-serif'],
  mono: ['"SF Mono"', 'Menlo', 'monospace'],
}
```

---

## 圆角规范

| 元素 | 圆角 | 说明 |
|------|------|------|
| 大卡片 | `18px` (`rounded-[18px]`) | 海报卡片 |
| 小卡片/按钮 | `14px` (`rounded-2xl`) | 标签、小按钮 |
| 弹窗 | `24px` (`rounded-3xl`) | 模态框 |
| 输入框 | `12px` (`rounded-xl`) | 表单控件 |
| 圆形元素 | `50%` (`rounded-full`) | 评分环、头像 |

---

## 阴影规范

```js
// 卡片默认
boxShadow: '0 2px 8px rgba(0,0,0,0.06)'

// 卡片 hover（上浮）
boxShadow: '0 12px 32px rgba(0,0,0,0.1)'

// 弹窗
boxShadow: '0 24px 80px rgba(0,0,0,0.16)'

// 导航栏（毛玻璃下）
boxShadow: '0 1px 0 rgba(0,0,0,0.06)'
```

---

## 毛玻璃效果

```css
/* 导航栏 */
.navbar {
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(20px) saturate(180%);
  -webkit-backdrop-filter: blur(20px) saturate(180%);
}

/* 弹窗遮罩 */
.overlay {
  background: rgba(0, 0, 0, 0.2);
  backdrop-filter: blur(4px);
  -webkit-backdrop-filter: blur(4px);
}
```

---

## 动效规范

### 动画参数表

| 场景 | 类型 | 时长 | 缓动 |
|------|------|------|------|
| 弹窗出现 | spring | — | `{ stiffness: 300, damping: 24 }` |
| 弹窗退出 | tween | 150ms | `easeIn` |
| 卡片入场 | spring | — | `{ stiffness: 200, damping: 20, staggerChildren: 0.05 }` |
| 卡片 hover | tween | 200ms | `easeOut` |
| 卡片删除 | tween | 200ms | `easeIn` |
| 指示器滑动 | spring | — | `{ stiffness: 400, damping: 30 }` |
| 评分环绘制 | tween | 800ms | `easeOut`（仅入场） |
| 数字递增 | tween | 600ms | `easeOut` |
| Toast 弹出 | spring | — | `{ stiffness: 500, damping: 25 }` |

### Framer Motion 预设

```ts
// 弹窗 Spring
export const modalSpring = {
  initial: { opacity: 0, scale: 0.92, y: 20 },
  animate: { opacity: 1, scale: 1, y: 0 },
  exit: { opacity: 0, scale: 0.95, y: 10 },
  transition: { type: 'spring', stiffness: 300, damping: 24 },
};

// 卡片入场 Stagger
export const cardContainer = {
  animate: { transition: { staggerChildren: 0.05, delayChildren: 0.1 } },
};
export const cardItem = {
  initial: { opacity: 0, y: 24 },
  animate: { opacity: 1, y: 0, transition: { type: 'spring', stiffness: 200, damping: 20 } },
};

// 遮罩渐现
export const overlayFade = {
  initial: { opacity: 0 },
  animate: { opacity: 1 },
  exit: { opacity: 0 },
  transition: { duration: 0.2 },
};
```

---

## 布局规范

### 首页布局（分类浏览）

首页顶部为分类标签栏（看过/在看/想看），下方为卡片网格：

- 分类标签：三等分宽度，当前选中标签底部有下划线指示器（主色）
- 卡片按 `position` 排序
- 每个分类的卡片网格独立，拖拽仅限同分类内

### 卡片网格

| 断点 | 列数 | 卡片最大宽度 |
|------|------|-------------|
| ≥1024px（桌面） | 4 | 280px |
| 640-1023px（平板） | 2 | 320px |
| <640px（手机） | 1 | 100% |

### 间距

| 元素 | 间距 |
|------|------|
| 卡片间 | `16px`（gap-4） |
| 内容区内边距 | `24px`（p-6） |
| 卡片内边距 | `0`（海报无边距，信息区 p-3） |
| 弹窗内边距 | `28px`（p-7） |

### 移动端特殊处理

- 弹窗 → 底部 Sheet：从屏幕底部滑入，顶部圆角 24px
- 导航栏分类标签 → 等宽分布，字号缩小
- 添加按钮 → 右下角固定 FAB（56px 圆形）
- 海报点击放大 → 全屏查看，支持捏合缩放

---

## 组件规范

### AnimeCard

```
┌─────────────────────┐
│                     │
│    [海报图片]        │  ← 宽高比 2:3，拉伸填充
│    (无海报显示      │
│     粉色占位图)     │
│                     │
├─────────────────────┤
│  片名（可点击编辑）  │  ← font-medium, 16px, max 2行
│  8分               │  ← 评分数字（整数 + 分）
│  💬 短评预览...     │  ← 14px, 灰色, max 2行
│  📅 2026-07        │  ← 11px, #C7C7CC, 仅设有日期时显示
└─────────────────────┘
```

### NavBar

```
┌──────────────────────────────────────┐
│  🌸 我的番剧收藏          🏆  ✏️     │  ← 毛玻璃
│                                      │
└──────────────────────────────────────┘
```

- 左侧显示应用标题「我的番剧收藏」
- 中间：分类标签（看过/在看/想看），当前标签有下划线指示器
- 右侧：排行榜入口按钮 + 编辑模式切换按钮
- 编辑模式下显示「✅ 完成」，点击退出排序模式
- 排行榜模式下显示返回按钮 +「🏆 评分排行榜」标题，隐藏分类标签

### AnimeModal

```
┌──────────────────────────────────────┐
│  添加番剧                     ✕      │
│                                      │
│  ┌────────────────────────────┐      │
│  │     + 点击上传海报         │      │  ← 虚线框，200x280
│  │     支持 jpg/png/webp     │      │
│  └────────────────────────────┘      │
│                                      │
│  片名  [____________________]        │
│                                      │
│  分类  [ 想看 | 在看 | 看过 ]        │  ← 分段选择器
│                                      │
│  观看年月  [________📅________]       │  ← type="month" 原生选择器
│                                      │
│  评分  [ 1 2 3 4 5 6 7 8 9 10 ]     │  ← 可点击数字
│                                      │
│  短评  [____________________]        │  ← textarea
│                                      │
│         [ 取消 ]  [ 保存 ]           │
└──────────────────────────────────────┘
```

### LeaderBoard

```
┌───────────────────────────────────────┐
│  ← 返回     🏆 评分排行榜    ↓从高到低 │
│                                       │
│  ┌──────┬────────────────────────────┐│
│  │ 海报  │  #1  进击的巨人             ││
│  │      │  📅 2026-07                ││
│  ├──────┼────────────────────────────┤│
│  │ 海报  │  #2  孤独摇滚               ││
│  │      │  📅 2025-03        9分     ││
│  └──────┴────────────────────────────┘│
│  ...                                  │
└───────────────────────────────────────┘
```

- 列表项：左侧海报缩略图（52×74, rounded-xl）+ 右侧信息区（排名、片名、日期）+ 评分数字
- 前三名排名标记：金🥇/银🥈/铜🥉色
- 排序切换按钮：圆角 pill，点击切换升降序
- 列表项 hover 微放大（scale:1.01），点击打开编辑弹窗
- 入场动画：staggerChildren: 0.04，从左侧滑入
- 页面过渡：水平滑动（spring stiffness:250, damping:24）
