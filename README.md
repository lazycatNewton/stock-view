# stock-view

## 技术架构

1. 前端语言：JavaScript/TypeScript，前端框架：React；
2. 后端语言：Golang，后端框架：Gin；
3. 数据库：PostgreSQL；
4. UI框架：Mantine；
5. ORM框架：Ent；

## 需求

stock-view是一个A股股票-板块关系管理后台。

系统通过维护股票、板块以及股票所属板块关系，帮助用户清晰管理A股股票的板块归属，并在Web端完成维护与展示。

第一版偏向管理后台，暂时不需要用户、权限、操作记录等能力。

## 核心规则

1. 股票范围只支持A股；
2. 股票数据来源第一版以手动录入为主，CSV导入保留为后续能力；
3. 后续可能增加定时任务，从指定数据源定时拉取并导入股票基础数据；
4. 系统只使用“板块”概念，不提供通用自定义标签；
5. 一只股票可以属于多个板块；
6. 板块最多支持2层层级；
7. 板块名称全局唯一，不允许同名板块出现在不同父级下；
8. 删除板块时，需要同步删除该板块的子板块，并移除所有股票与这些板块的关联；
9. 股票允许停用和隐藏，不进行物理删除；
10. 第一版不记录股票-板块关系的标注来源。

## 第一版范围

第一版只追求数据结构清晰、管理流程顺手、基础关系可靠。优先支持：

1. 股票基础信息维护；
2. 板块树维护；
3. 股票与多个板块的关系维护；
4. 按股票查看所属板块；
5. 按板块查看关联股票。

行情、定时同步、分析能力、用户权限、操作记录等能力作为后续阶段考虑。

## 数据模型方向

核心模型围绕三类数据展开：

1. `stocks`：保存股票代码、名称、市场、状态、隐藏标记等基础信息；
2. `sectors`：保存板块名称、父级板块、层级、排序等信息；
3. `stock_sectors`：保存股票与板块的多对多关系。

约束上建议保持：

1. 股票代码在市场内唯一；
2. 板块名称全局唯一；
3. 股票与板块关系不重复；
4. 板块层级限制在1到2层。

## 目录结构

项目明确区分前端与后端：

```text
backend/   # Go + Gin + Ent 后端服务
frontend/  # React + Mantine 前端管理后台
```

后端主要目录：

```text
backend/cmd/api/          # API 服务入口
backend/internal/config/  # 环境配置读取
backend/internal/server/  # Gin 路由与中间件
backend/internal/httpapi/ # HTTP handler
backend/ent/schema/       # Ent 数据结构定义
```

前端主要目录：

```text
frontend/src/App.tsx       # 管理后台首屏
frontend/src/api/          # 前端 API 调用
frontend/src/types/        # 前端领域类型
frontend/src/components/   # 可复用组件
```

## 本地开发

后端：

```bash
cd backend
docker compose up -d
go mod tidy
go generate ./ent
go run ./cmd/api
```

前端：

```bash
cd frontend
npm install
npm run dev
```

默认端口：

1. 后端 API：`http://localhost:8080`
2. 前端页面：`http://localhost:5173`

数据库连接参数在后端配置代码中定义，默认匹配 `backend/docker-compose.yml` 中的 PostgreSQL 服务。后端已提供 `/healthz`、`/api/v1/healthz` 健康检查接口，以及股票、板块的CRUD接口。股票-板块关系通过股票接口中的 `sector_ids` 维护。

## 已实现接口

股票接口：

1. `GET /api/v1/stocks`：分页查询股票列表，按 `id ASC` 排序，可按 `q`、`market`、`status`、`hidden`、`sector_id` 过滤；`q` 对股票代码和名称做前缀匹配，一级 `sector_id` 会包含其子板块；分页参数为 `page` 和 `page_size`，其中 `page_size` 只允许 `20`、`50`、`100`；
2. `POST /api/v1/stocks`：创建股票，可同时传入 `sector_ids` 建立板块关系；
3. `GET /api/v1/stocks/:id`：查询单只股票；
4. `PATCH /api/v1/stocks/:id`：更新股票基础信息或替换所属板块；
5. `DELETE /api/v1/stocks/:id`：软删除，实际会将股票设置为停用并隐藏。

板块接口：

1. `GET /api/v1/sectors`：查询板块树；
2. `GET /api/v1/sectors?flat=true`：查询扁平板块列表；
3. `POST /api/v1/sectors`：创建板块；
4. `GET /api/v1/sectors/:id`：查询单个板块；
5. `PATCH /api/v1/sectors/:id`：更新板块名称、父级或排序；
6. `DELETE /api/v1/sectors/:id`：删除该板块及子板块，并移除相关股票-板块关系。

股票-板块关系不作为独立资源暴露。创建或更新股票时传入 `sector_ids`，即可维护股票所属板块。
