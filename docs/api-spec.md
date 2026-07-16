# API 接口文档

## 基础信息

| 项目 | 值 |
|------|-----|
| 协议 | HTTP/1.1 |
| 端口 | `2233` |
| 基础路径 | `/api` |
| 数据格式 | JSON（请求/响应），multipart/form-data（上传） |
| 字符编码 | UTF-8 |

---

## 通用约定

### 响应格式

```json
// 成功
{
  "ok": true,
  "data": { ... }
}

// 列表
{
  "ok": true,
  "data": [ ... ]
}

// 错误
{
  "ok": false,
  "error": "错误描述信息"
}
```

### HTTP 状态码

| 状态码 | 含义 |
|--------|------|
| 200 | 成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |
| 413 | 上传文件过大 |

---

## API 列表

### 0. 获取服务版本

```
GET /api/version
```

**响应示例**
```json
{
  "ok": true,
  "data": { "version": "1.0.1" }
}
```

---

### 1. 获取番剧列表

```
GET /api/anime?category={category}
```

**查询参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| category | string | 否 | `watched` / `watching` / `wantwatch`。不传返回全部，按 `position ASC, watch_date DESC` 排序 |

> 列表默认按 `position ASC, watch_date DESC` 排序（用于主页分类浏览）。传 category 时仅返回该分类的番剧。

**响应示例**
```json
{
  "ok": true,
  "data": [
    {
      "id": 1,
      "title": "进击的巨人",
      "category": "watched",
      "rating": 9,
      "note": "神作不解释",
      "play_link": "",
      "poster": "abc123.jpg",
      "watch_date": "2026-07",
      "position": 0,
      "created_at": "2026-07-13 20:30:00"
    }
  ]
}
```

---

### 2. 获取单个番剧

```
GET /api/anime/{id}
```

**路径参数**

| 参数 | 类型 | 说明 |
|------|------|------|
| id | int | 番剧 ID |

**响应示例**
```json
{
  "ok": true,
  "data": {
    "id": 1,
    "title": "进击的巨人",
    "category": "watched",
    "rating": 9,
    "note": "神作不解释",
    "play_link": "",
    "poster": "abc123.jpg",
    "watch_date": "2026-07",
    "position": 0,
    "created_at": "2026-07-13 20:30:00"
  }
}
```

---

### 3. 添加番剧

```
POST /api/anime
Content-Type: application/json
```

**请求体**
```json
{
  "title": "进击的巨人",
  "category": "watching",
  "rating": 8,
  "note": "第一季看完，继续追",
  "play_link": "",
  "watch_date": "2026-07"
}
```

**字段说明**

| 字段 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| title | string | 是 | — | 片名，1-200 字符 |
| category | string | 是 | — | `watched` / `watching` / `wantwatch` |
| rating | int | 否 | 0 | 1-10，0 表示未评分 |
| note | string | 否 | "" | 短评，最长 500 字符 |
| play_link | string | 否 | "" | 播放链接，须以 http:// 或 https:// 开头，最长 2000 字符 |
| poster | string | 否 | "" | 海报文件名（由上传接口返回） |
| watch_date | string | 否 | "" | 观看年月，格式 YYYY-MM（如 2026-07） |

**响应** (201 Created)
```json
{
  "ok": true,
  "data": {
    "id": 1,
    "title": "进击的巨人",
    "category": "watching",
    "rating": 8,
    "note": "第一季看完，继续追",
    "play_link": "",
    "poster": "",
    "watch_date": "2026-07",
    "position": 0,
    "created_at": "2026-07-13 20:30:00"
  }
}
```

---

### 4. 更新番剧

```
PUT /api/anime/{id}
Content-Type: application/json
```

**请求体**（所有字段可选，只传需更新的）

```json
{
  "title": "进击的巨人 最终季",
  "category": "watched",
  "rating": 10,
  "note": "完结撒花 🎉",
  "play_link": ""
}
```

**响应示例**
```json
{
  "ok": true,
  "data": { ... }
}
```

---

### 5. 删除番剧

```
DELETE /api/anime/{id}
```

**响应示例**
```json
{
  "ok": true,
  "data": null
}
```

> 删除番剧时会同时删除关联的海报文件。

---

### 5.1 批量更新排序

```
PUT /api/anime/reorder
Content-Type: application/json
```

**请求体**

```json
{
  "items": [
    { "id": 1, "position": 0 },
    { "id": 3, "position": 1 },
    { "id": 2, "position": 2 }
  ]
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| items | array | 排序后的 ID 和位置列表，position 越小越靠前 |

**响应示例**
```json
{
  "ok": true,
  "data": null
}
```

> 拖动卡片排序后调用此接口批量持久化位置。

---

### 6. 上传海报

```
POST /api/upload
Content-Type: multipart/form-data
```

**表单字段**

| 字段 | 类型 | 说明 |
|------|------|------|
| poster | file | 图片文件 |

**限制**
- 允许格式：jpg, jpeg, png, webp, gif
- 最大大小：10MB
- 上传后自动重命名为 `{uuid}.{ext}` 防止冲突
- 图片宽度 >600px 时自动缩放至 600px

**响应示例** (201 Created)
```json
{
  "ok": true,
  "data": {
    "filename": "a1b2c3d4.jpg"
  }
}
```

> 上传后，将返回的 `filename` 传入添加/更新接口的 `poster` 字段。

---

### 7. 获取海报图片

```
GET /api/posters/{filename}
```

返回图片文件（Content-Type 根据格式自动判断）。

---

### 8. 前端 SPA 入口

```
GET /              → index.html
GET /assets/*      → 静态资源（JS/CSS）
GET /{any}         → index.html（SPA fallback）
```

所有非 `/api` 路径返回前端 SPA 页面。

---

## 错误示例

```json
// 400 - 参数校验失败
{
  "ok": false,
  "error": "片名不能为空"
}

// 404 - 资源不存在
{
  "ok": false,
  "error": "番剧不存在"
}

// 413 - 文件过大
{
  "ok": false,
  "error": "文件大小不能超过 10MB"
}

// 500 - 服务器错误
{
  "ok": false,
  "error": "数据库操作失败"
}
```
