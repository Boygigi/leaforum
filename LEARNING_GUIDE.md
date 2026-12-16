# Leaforum 详细学习指引

> 适用对象：会 Go 基础语法和 Gin 基本用法，对 Kafka、Elasticsearch、Wire 不熟悉，希望先理解项目分层，再重点理解 Feed“推拉结合”的读者。  
> 基线：本指引基于当前工作区 `D:\codeGo\leaforum` 的实际代码整理，包含已经完成的本地环境修复。  
> 学习原则：不逐行翻译代码；每次只围绕一个调用链、一个设计问题或一个数据流阅读，并用日志、数据库、Redis、Kafka、Elasticsearch 中的实际结果验证理解。

## 文档地图

- 第 0 章：目标、边界、本地环境基线
- 第 1 章：项目全景、目录职责、四种模型
- 第 2 章：启动流程与 Wire 依赖注入
- 第 3 章：Web / Service / Repository / DAO 与核心请求链路
- 第 4 章：MySQL、DAO、缓存策略
- 第 5 章：Kafka 与事件驱动
- 第 6 章：Feed 推拉结合（核心重点）
- 第 7 章：Elasticsearch 与搜索链路
- 第 8 章：评论、互动、排名等后续模块
- 第 9 章：仓库中值得讨论的实现差异
- 第 10 章：分阶段学习路线与验收标准
- 第 11 章：本地验证速查
- 第 12 章：后续带读方式与第一项作业
- 第 13 章：术语表
- 第 14 章：当前阶段结论

---

## 0. 先明确目标、边界和当前起点

### 0.1 最终要学会什么

学完这套指引后，应该能够不看代码或只查少量代码，回答下面这些问题：

1. 一个 HTTP 请求如何经过 Gin、Service、Repository、Cache、DAO，最后落到 MySQL？
2. 为什么项目同时存在 `domain`、Web 请求结构体、DAO 结构体和返回 VO，而不是一个结构体到处用？
3. Repository 和 DAO 的边界是什么？为什么 Repository 里还可以组合 Cache 和 DAO？
4. Wire 解决了什么问题？为什么运行项目不用先安装 Wire？
5. 文章发布为什么同时写 `articles` 和 `publish_articles` 两张表？
6. Kafka 在这个项目中承担什么职责？Topic、消息、生产者和消费者分别在哪里？
7. 点赞、评论、收藏、关注为什么会进入 Feed？每种事件的接收人是谁？
8. Feed 的 inbox、outbox、FeedEvent、UserFeedItem 分别是什么？
9. “推”发生在写路径还是读路径？“拉”发生在写路径还是读路径？为什么普通作者推送、大 V 拉取？
10. 当前 Feed 实现有哪些一致性、重复数据、阈值不一致的问题？如果让你改进，如何下手？

### 0.2 现阶段不重点投入的内容

下面这些功能已经能运行或已经知道如何跳过，但不应抢占当前学习主线：

- 阿里云 OSS SDK 的细节：知道它属于 Service 的外部适配即可。
- 微信 OAuth、微信支付、腾讯云短信：不是核心目标，支付代码在仓库中也未完整接入。
- Kubernetes、Docker 镜像制作、生产部署、Nginx、HTTPS。
- Kafka 集群运维、Elasticsearch 调优、分库分表等高级主题。

### 0.3 当前本地环境状态

四个基础服务通过 Docker Compose 运行：

| 服务 | 容器/镜像 | 宿主机端口 | 本项目中的职责 |
|---|---|---|---|
| MySQL | `mysql:8.0.29` | `3306` | 用户、文章、关注、互动、Feed 事件等持久化 |
| Redis | `redis:latest` | `6379` | 缓存、验证码、限流、Feed inbox/outbox、排名 |
| Kafka | `bitnamilegacy/kafka:3.6.0` | `9092`、`9094` | 异步事件总线；宿主机程序连接 `localhost:9094` |
| Elasticsearch | `elasticsearch:8.10.4` | `9200` | 用户和文章搜索索引 |

本地配置位于 `config/dev.yaml`，该文件已在 `.gitignore` 中，不会提交到 Git。不要把自己的 AccessKey Secret、数据库生产密码等写进文档或提交到仓库。

已经验证可用的核心链路：

```text
注册 → 登录 → JWT 受保护接口
关注 → 文章保存 → 文章发布 → Kafka 消费 → Redis inbox → GET /feeds
文章发布 → Elasticsearch articles 索引
图片上传 → 阿里云 OSS → 返回 URL → URL 可公开读取
```

### 0.4 当前工作区相对原仓库已经做过的本地修复

为了避免以后看到差异时困惑，先记住当前工作区并非完全等于 GitHub 原版：

1. `docker-compose.yml`
   - Kafka 镜像由已下架的 `bitnami/kafka:3.6.0` 改为 `bitnamilegacy/kafka:3.6.0`。
   - Elasticsearch 堆参数改为 `-Xms512m -Xmx512m`。
   - MySQL 初始化只挂载 `script/mysql/init.sql`，避免迁移脚本先执行导致初始化失败。
2. `internal/service/oss.go`
   - 新版 OSS Bucket 要求 V4 签名，已增加 `oss.AuthVersion(oss.AuthV4)` 和 Region 配置/推导逻辑。
3. `config/dev.yaml`
   - 配置了本地的 MySQL、Redis、Kafka、Elasticsearch 和真实 OSS 参数。
4. 本地 JWT 配置临时与 JWT 中间件硬编码的校验密钥保持一致，使受保护接口能正常运行。这是本地学习兼容方案，不是生产级安全设计。

### 0.5 本地启动与停止

在项目根目录执行：

```powershell
docker compose up -d
go run .
```

服务监听：`http://localhost:8080`。

停止 Go 服务：在运行 `go run .` 的终端按 `Ctrl+C`。停止容器：

```powershell
docker compose down
```

不要随意执行 `docker compose down -v`，它会删除数据卷，使本地 MySQL 数据和 Kafka 数据丢失。

---

## 1. 项目全景：先建立一张地图

### 1.1 最高层架构图

```text
                       HTTP 请求
                           │
                           ▼
                 ┌──────────────────┐
                 │   Gin Web 层     │  路由、参数绑定、校验、DTO/VO、JWT Context
                 └────────┬─────────┘
                          │ 调用接口
                          ▼
                 ┌──────────────────┐
                 │   Service 层     │  业务流程、权限/状态判断、编排多个依赖
                 └───┬───────┬──────┘
                     │       │
          ┌──────────┘       └───────────────┐
          ▼                                  ▼
┌────────────────────┐              ┌──────────────────┐
│   Repository 层    │              │ 外部适配/事件生产 │
│ 业务数据访问抽象   │              │ ES / Kafka / OSS │
└───┬────────────┬───┘              └────────┬─────────┘
    │            │                           │
    ▼            ▼                           ▼
┌────────┐   ┌─────────┐              ┌──────────────┐
│ Redis  │   │ DAO 层  │              │    Kafka     │
│ Cache  │   │ GORM    │              └──────┬───────┘
└────────┘   └────┬────┘                     │ 异步消息
                  ▼                          ▼
               MySQL                  Consumer 后台任务
                                           │
                                           └──写回 Redis / MySQL
```

一句话概括：

> Web 层负责“接请求和返回响应”，Service 层负责“业务规则和流程编排”，Repository 层负责“按领域语义提供数据访问”，DAO 层负责“和数据库打交道”，Cache 层负责“高性能读写”，Kafka 负责“把当前请求不关心的后续处理异步化”。

### 1.2 目录与职责

| 路径 | 角色 | 现阶段要关注什么 |
|---|---|---|
| `main.go` | 程序入口 | 读取配置、构造 App、初始化索引、启动消费者和定时任务、启动 Gin |
| `viper.go` | 配置加载 | 默认读取 `config/dev.yaml`，可用 `LEA_ENV` 切换环境名 |
| `wire.go` | Wire 注入配方 | 哪些构造函数参与依赖装配，如何按业务模块分组 |
| `wire_gen.go` | Wire 生成结果 | `InitApp()` 的实际创建顺序；首选阅读入口 |
| `ioc/` | 基础设施工厂 | DB、Redis、Kafka、ES、Gin、中间件、SMS、微信等如何初始化 |
| `internal/domain/` | 领域模型 | `User`、`Article`、`Comment`、`FeedEvent`、`UserFeedItem` 等业务概念 |
| `internal/web/` | HTTP 层 | 路由注册、参数绑定、校验、调用 Service、组装响应 |
| `internal/web/middleware/` | HTTP 中间件 | JWT 认证、限流、旧版会话中间件 |
| `internal/service/` | 业务层 | 核心用例；通常依赖 Repository 接口、事件 Producer、Search 等抽象 |
| `internal/repository/` | 仓储层 | 定义数据访问接口，编排 Cache 与 DAO，完成 domain 与持久化模型转换 |
| `internal/repository/cache/` | Redis 缓存实现 | 文章缓存、Feed ZSet、关注缓存、验证码、互动计数等 |
| `internal/repository/dao/` | 数据访问对象 | GORM 模型和 SQL/CURD，不承载 HTTP 或一般业务流程 |
| `internal/events/` | 事件适配层 | Kafka Producer/Consumer，以及消费后写回 Repository |
| `internal/job/` | 定时任务 | 排行榜任务等 |
| `pkg/` | 可复用基础包 | Elasticsearch 客户端/索引封装、Redis 滑动窗口限流 |
| `script/` | 脚本 | MySQL 初始化、压测脚本等 |
| `config/` | 配置 | `dev.yaml` 为本地真实配置；示例配置只作模板 |

### 1.3 四种模型要分清

这是读懂项目分层的关键：

1. **Domain Model（领域模型）**
   - 位置：`internal/domain/`
   - 例子：`domain.User`、`domain.Article`、`domain.FeedEvent`
   - 表达业务概念；理想状态下不关心 HTTP JSON 和数据库表结构。

2. **Web DTO / VO（请求对象和响应对象）**
   - 位置：`internal/web/` 内定义的局部结构体或 VO
   - 例子：`RegisterRequest`、`ArticleRequest`、`RenderedFeedItem`
   - 负责接收前端参数、隐藏敏感字段、组织响应格式。

3. **DAO / PO（持久化模型）**
   - 位置：`internal/repository/dao/`、`internal/repository/dao/article/`
   - 例子：`dao.User`、`article.Article`、`article.PublishArticle`
   - 直接对应数据库表，带 GORM tag。它不应直接暴露给 Web。

4. **Cache 序列化对象**
   - 项目中通常直接用 `domain` 结构体做 JSON 序列化后存 Redis
   - 好处：Repository 对上层仍返回 domain；代价：缓存内容与 domain 字段耦合，字段变化要留意兼容。

### 1.4 先把调用方向记住

普通同步请求：

```text
Handler → Service → Repository → Cache / DAO → MySQL / Redis
```

事件驱动请求：

```text
Service → Event Producer → Kafka → Event Consumer → Repository → Redis / MySQL
```

外部依赖：

```text
Service → SearchService → Elasticsearch
Service → OSSService → 阿里云 OSS
```

注意：Service 不直接写 SQL，也不直接操作 Redis；Handler 不直接调用 DAO。理解“谁可以依赖谁”，比记住每个函数名重要。

---

## 2. 启动流程与 Wire 依赖注入

### 2.1 程序启动时序

从 `main.go` 往下看，启动顺序可以抽象为：

1. `InitViper()` 读取 `config/dev.yaml`。
2. `InitApp()` 构造整个应用对象。
3. 在 `InitApp()` 中依次构造：
   - Redis 客户端与 Gin 中间件；
   - MySQL/GORM；
   - UserDAO/UserCache/UserRepository/UserService；
   - Elasticsearch 客户端和搜索服务；
   - ArticleDAO/ArticleCache/ArticleRepository/ArticleService；
   - Kafka Client、SyncProducer、各类 Producer；
   - Follow、Interaction、Comment、Feed、OSS 等服务；
   - `gin.Engine`；
   - Kafka 消费者、排名任务、Cron。
4. `ioc.InitializeElasticsearchIndices(app.Search)` 确保 ES 索引存在。
5. 每个 `app.Consumers` 在 goroutine 中启动。
6. `app.Cron.Start()` 启动定时任务。
7. `app.Server.Run(":8080")` 开始接收 HTTP 请求。

### 2.2 Wire 是什么

不用先学 Wire 的反射或代码生成原理，先建立这个认识：

- 这个项目有大量构造函数，例如：
  - `NewUserDAO(db)`
  - `NewUserRepository(dao, cache)`
  - `NewUserService(repo, search)`
  - `NewUserHandler(service, codeService)`
- 手工把这些依赖一层层写出来很啰嗦，也容易漏掉或顺序混乱。
- Wire 是一个**编译期依赖注入代码生成器**：
  - 你在 `wire.go` 写“有哪些构造函数可用、目标对象是什么”；
  - Wire 生成 `wire_gen.go`，其中 `InitApp()` 把依赖真正创建出来；
  - Go 编译时用的是生成后的 `wire_gen.go`，所以正常 `go run .` 不需要安装 Wire CLI。

### 2.3 如何阅读 `wire_gen.go`

不要从第一行背到末尾。先看 `InitApp()`，按“输入参数来自哪里”向前追踪。

例如文章链路：

```text
InitRedis → InitMiddlewares
InitDB → NewUserDAO → NewUserCache → NewUserRepository
NewArticleDAO → NewRedisArticleCache → NewCachedArticleRepository
InitKafka → NewSyncProducer
  ├─ article.NewKafkaProducer（浏览事件）
  └─ feed.NewKafkaProducer（Feed 事件）
NewArticleService(articleRepo, articleProducer, feedProducer, searchService)
NewArticleHandler(articleService, interactionService)
ioc.InitGin(..., articleHandler, ...)
```

Feed 链路：

```text
InitDB
  ├─ NewGORMFeedDAO
  └─ NewFollowRelationDAO
NewRedisFeedCache / NewRedisFollowCache
NewFeedRepository / NewFollowRepository
feed.NewKafkaProducer(syncProducer, feedRepository)
NewFeedService(feedRepository, followRepository, articleService, userRepository, feedProducer)
NewFeedHandler(feedService)
```

同时还要看到后台消费者：

```text
NewKafkaInteractionBatchConsumer(...)
NewKafkaFeedConsumer(...)
ioc.NewConsumers(...)
main.go 中逐个 goroutine 启动
```

### 2.4 Wire 阅读检查点

读完这一阶段，应能回答：

1. 为什么 `NewArticleService` 需要 `ArticleRepository`、文章事件 Producer、Feed Producer、SearchService 四个依赖？
2. `FeedHandler` 直接依赖的是哪个接口？为什么不是 `FeedRepository`？
3. `NewKafkaFeedConsumer` 为什么既需要 `FeedRepository`，又需要 `FollowRepository`？
4. 如果要在启动时增加一个每周统计任务，应该改哪里？为什么不是只在 `main.go` 里直接 new？

---

## 3. 分层架构与核心请求链路

### 3.1 Web 层到底做什么

看 `internal/web/` 时，重点识别四类工作：

1. **路由注册**：`RegisterRoutes` / `RegisterUserRoutes`
2. **输入绑定与校验**：`ShouldBindJSON`、`Bind`、字段非空检查、密码规则
3. **身份获取**：从 Gin Context 取 `userID`
4. **DTO ↔ Domain ↔ VO 转换**：不要直接把 DAO 或含密码的 domain 原样返回

例如文章发布：

```text
HTTP JSON → ArticleRequest → toDomain(userID) → 调用 ArticleService
ArticleService 返回 ID → Handler 组装 JSON 响应
```

Web 层不应承担“文章发布后要发 Feed 事件”这类业务编排，那是 Service 的职责。

### 3.2 Service 层到底做什么

Service 是一个用例的编排者。以文章发布为例：

```text
ArticleService.Publish(ctx, article)
  1. 设置 article.Status = Published
  2. 调用 ArticleRepository.Sync 持久化
  3. 调用 SearchService 更新 ES 索引（失败通常只记录/忽略）
  4. 启动 goroutine 调用 FeedProducer 产生 article_published 事件
  5. 返回文章 ID
```

Service 适合放：

- 业务状态流转：草稿、发布、下架；
- 密码加密与校验；
- 多个 Repository 的组合；
- 产生领域事件；
- 缓存与数据库的取舍、幂等判断。

### 3.3 Repository 层与 DAO 层的边界

以文章为例：

```text
Handler
  → ArticleService（接口调用）
    → ArticleRepository（业务数据访问接口）
      ├─ Redis ArticleCache（缓存）
      └─ ArticleDAO（GORM/MySQL）
```

Repository 的关键词是“领域语义”：

- `Create`: 保存一篇草稿
- `Sync`: 发布文章，并保证两张表一致
- `FindById`: 作者查看自己的文章
- `FindPublicArticleById`: 读取公开文章

DAO 的关键词是“表操作”：

- `Insert`、`UpdateByID`、`Upsert`、`FindById`、`ListPublic`
- DAO 不会发 Kafka 事件，也不负责 Feed 扇出。

### 3.4 链路一：注册与登录

#### 注册

```text
POST /users/register
→ UserHandler.RegisterUser
   ├─ 校验 email 格式
   ├─ 校验密码：至少 8 位，含大写、小写、数字
   └─ 构造 domain.User，调用 UserService.RegisterUser
→ UserService
   ├─ bcrypt 加密密码
   ├─ 调用 UserRepository.Create
   └─ 成功后调用 SearchService.IndexUser 写 ES
→ UserRepository
   ├─ DAO.Insert 写 MySQL
   └─ Cache 层维护用户缓存
→ 返回 200
```

#### 登录

```text
POST /users/login
→ UserHandler.LoginUserJWT
→ UserService.LoginUser
   └─ UserRepository.GetByEmail → Cache/DAO
   └─ bcrypt 比较密码
→ Handler 调用 jwtHandler.setJWTToken
   ├─ Claims 包含 UserID、UserAgent、过期时间
   └─ 签名后写响应头 x-jwt-token
```

后续接口从请求头读取：

```text
Authorization: Bearer <token>
```

JWT 中间件校验后把 `userID` 放入 Gin Context，Handler 才能拿到当前用户。

### 3.5 链路二：文章保存、发布、下架

文章功能的核心是**两张表**：

| 表 | 用途 | 谁主要读取 |
|---|---|---|
| `articles` | 作者工作区/草稿箱/编辑管理 | 作者本人 |
| `publish_articles` | 对外公开的文章数据 | 读者、Feed、搜索 |

#### 保存草稿 `POST /article/edit`

```text
ArticleHandler.Edit
→ ArticleService.Save
   ├─ 强制 Status = Draft
   ├─ 新文章调用 ArticleRepository.Create
   │    └─ Cache.DelFirstPage + DAO.Insert
   └─ 旧文章调用 ArticleRepository.Update
→ 成功后可尝试更新 ES 索引
```

#### 发布文章 `POST /article/publish`

```text
ArticleHandler.Publish
→ ArticleService.Publish
   ├─ Status = Published
   ├─ ArticleRepository.Sync
   │    ├─ DAO.Sync：一个 GORM 事务
   │    │    ├─ articles：Insert / Update
   │    │    └─ publish_articles：Upsert
   │    ├─ Cache.DelFirstPage
   │    └─ Cache.SetPub（公开文章缓存 10 分钟）
   ├─ SearchService.IndexArticle
   └─ goroutine → FeedProducer.ProduceArticlePublishedEvent
→ 返回文章 ID
```

注意：HTTP 返回 200 时，通常只说明文章主流程完成；Feed 扇出是异步的，不要立即假设所有粉丝都已看到，需要等 Kafka 消费完成。

#### 下架文章 `POST /article/withdraw`

```text
ArticleService.Withdraw
→ ArticleRepository.SyncStatus
→ DAO.SyncStatus 事务：同时更新 articles 与 publish_articles 的状态
→ 更新 ES 文档
```

### 3.6 链路三：关注、点赞、评论、收藏

这些动作有共同模式：

```text
Handler 解析动作
→ Service 完成核心动作（MySQL/Redis）
→ 成功后异步调用 FeedProducer 产生事件
→ Kafka Consumer 消费事件，写入相关用户的 inbox/outbox
```

| 动作 | 主要业务处理 | 产生的 Feed 事件 | 最终接收者 |
|---|---|---|---|
| 关注 `POST /follow` | FollowRepository 写关注关系和统计 | `user_followed` | 被关注者的 inbox |
| 点赞 `POST /article/pub/like` | InteractionRepository 记录点赞并计数 | `article_liked` | 文章作者 inbox |
| 收藏 `POST /article/pub/collect` | InteractionRepository 记录收藏并计数 | `article_collected` | 文章作者 inbox（自己收藏自己不重复通知） |
| 评论 `POST /comments` | CommentRepository 保存评论及缓存 | `article_commented` | 文章作者 inbox（自己评论自己不重复通知） |
| 发布文章 | ArticleRepository 双表同步 | `article_published` | 作者 outbox；普通作者再推送到粉丝 inbox |

### 3.7 链路四：读取 Feed

```text
GET /feeds?offset=0&limit=20
→ JWT 中间件解析 userID
→ FeedHandler.GetFeed
→ FeedService.GetUserFeed
   ├─ FeedRepository.GetInboxForUser（读自己的 inbox）
   ├─ FollowRepository.GetFolloweeList（取关注列表）
   ├─ 对每个关注对象取关注统计，判断是否大 V
   ├─ 大 V → FeedRepository.GetOutboxForUser 拉取最新内容
   ├─ 合并 inbox 项与拉取项
   ├─ renderFeedItem：补作者、文章标题、摘要、链接等
   └─ 异步 TrimInbox
→ 返回 RenderedFeedItem 列表
```

---

## 4. MySQL、DAO 与缓存

### 4.1 表结构分组

`internal/repository/dao/init.go` 在应用启动时统一执行 `AutoMigrate`，当前共有这些业务表：

- 用户：`users`
- 文章：`articles`、`publish_articles`
- 评论：`comments`
- 关注：`follow_relations`、`follow_statistics`
- 互动：`interactions`、`user_like_bizs`、`user_collection_bizs`、`collections`
- Feed 事件：`feed_events`
- 支付/打赏：`payments`、`rewards`

对应关系不需要一开始背，先掌握两个核心：

1. 同一业务可能有多张表，比如文章的双表设计。
2. DAO 模型负责映射表；Repository 负责把 DAO 模型转换为 domain 模型。

### 4.2 文章的 transaction 设计

`ArticleGORMDAO.Sync` 使用 GORM 的 `Transaction`：

```text
事务开始
  ├─ 如果 article.ID > 0：更新 articles
  ├─ 否则：向 articles 插入
  └─ 对 publish_articles 执行 ON CONFLICT Upsert
事务结束
```

这样保证对外公开的文章不会出现“只写了一张表”的半成品。

### 4.3 当前项目里常见的缓存 Key

| 业务 | Redis Key 示例 | 数据结构/作用 |
|---|---|---|
| 文章公开详情 | `article:pub:{articleID}` | 字符串/JSON，TTL 约 10 分钟 |
| 作者文章第一页 | `article:first_page:{uid}` | 字符串/JSON，TTL 约 10 分钟 |
| 作者首篇预取 | `article:first_article:{uid}` | 短 TTL 缓存 |
| Feed inbox | `feed:inbox:{userID}` | ZSet，按时间戳排序 |
| Feed outbox | `feed:outbox:{userID}` | ZSet，保存用户自己产生的事件项 |
| Feed 事件详情 | `feed:event:{eventID}` | 字符串/JSON |
| Feed 事件时间线 | `feed:events` | ZSet，存放事件 ID 与时间分数 |
| 关注关系 | `follow:relation:{followerID}` 等 | 缓存关注列表/关系 |
| 验证码 | `code:{biz}:{phone}` | 字符串，Lua 脚本原子操作 |
| 互动计数 | 由 InteractionCache 组合生成 | Hash/Redis 计数器，Lua 保证原子增减 |

### 4.4 缓存读写模式

项目中常见的是：

```text
读：先查缓存 → 未命中查 DAO → 必要时回填缓存
写：先写 DAO → 再删除/更新缓存（不同业务策略不同）
```

需要留意：

- 很多缓存更新失败只 `fmt.Println` 或忽略，不会回滚数据库。
- 缓存与数据库不是同一个事务，要容忍短暂不一致。
- 文章发布时 `SetPub` 是写缓存；创建/更新草稿时是删第一页缓存，属于不同失效策略。
- Feed 的 inbox/outbox 主要存在 Redis，Redis 数据丢失会直接影响 Feed。

---

## 5. Kafka 与事件驱动

### 5.1 先只掌握本项目用到的 Kafka 概念

- **Broker**：Kafka 服务端，本地就是 `kafka` 容器。
- **Topic**：消息分类。例如 `feed_events`、`article_view`。
- **Producer**：发消息，项目中使用 Sarama `SyncProducer`。
- **Consumer / Consumer Group**：消费消息的进程组，项目里是后台 goroutine。
- **Key / Partition / Offset**：消息路由、分区和消费位置；本项目重点是知道消息会持久化并可重复消费，不必先深入调优。

### 5.2 项目中的 Kafka Topic

| Topic | 生产者 | 消费者/Consumer Group | 作用 |
|---|---|---|---|
| `feed_events` | `internal/events/feed/producer.go` | `KafkaFeedConsumer`，组名 `feed_consumer_group` | 文章发布、关注、点赞、评论、收藏事件 |
| `article_view` | `internal/events/article/producer.go` | `KafkaInteractionBatchConsumer`，组名 `interactions` | 浏览事件，批量增加浏览计数 |
| `payment_events` / `payment_event` | 支付相关代码 | 支付消费者 | 目前未接入启动链路，且 Topic 名称存在不一致，先不深究 |

### 5.3 Feed 事件生产链路

以文章发布为例：

```text
ArticleService.Publish
  └─ goroutine
      └─ feed.KafkaProducer.ProduceArticlePublishedEvent
          └─ ProduceFeedEvent
              ├─ FeedRepository.AddFeedEvent
              │    ├─ DAO 保存 feed_events 表
              │    └─ RedisCache 保存 feed:event:{id} 和 feed:events ZSet
              └─ SyncProducer.SendMessage(Topic: feed_events, Key: event.EventType)
```

消息内容是 `domain.FeedEvent` 的 JSON，例如：

```json
{
  "id": 2,
  "user_id": 2,
  "event_type": "article_published",
  "content": {
    "article_id": 1,
    "title": "Feed smoke test",
    "author_id": 2
  },
  "created_at": "2026-12-16T20:16:51+08:00"
}
```

### 5.4 Feed Consumer 如何处理事件

`internal/events/feed/consumer.go` 订阅 `feed_events`，按 `EventType` 分派：

| EventType | 处理逻辑 |
|---|---|
| `article_published` | 给作者写 outbox；读取作者粉丝数；不超过 `MaxFollowerForPush` 时，分批推送 `UserFeedItem` 到所有粉丝的 inbox |
| `article_liked` | 给文章作者 inbox 写一条点赞项 |
| `article_commented` | 给文章作者 inbox 写一条评论项；评论者就是作者时跳过 |
| `article_collected` | 给文章作者 inbox 写一条收藏项；收藏者就是作者时跳过 |
| `user_followed` | 给被关注者 inbox 写一条关注项 |

### 5.5 为什么这里用 Kafka，而不是在请求里直接 fanout

如果文章作者有 1 万个粉丝，发布接口若同步给每个粉丝写 inbox：

```text
发布 HTTP 请求耗时 = 写文章 + 写 ES + 1 万次 Redis 写
```

用 Kafka 后：

```text
发布 HTTP 请求 = 写文章 + 写 ES + 发一条 Kafka 消息
粉丝分发 = 后台 Consumer 慢慢完成
```

这带来三个学习点：

1. **解耦**：发布文章不关心 Feed 分发细节。
2. **削峰**：突发发布不会把粉丝 fanout 压在用户请求上。
3. **最终一致性**：发布接口成功了，Feed 可能稍后才出现；消费失败、重复消费需要额外处理。

### 5.6 消息可靠性提醒

当前实现里有这些简化：

- Producer 先保存 `FeedEvent` 到数据库/缓存，再发送 Kafka；发送失败只返回错误并由调用方打印。
- 服务中大量事件是在 goroutine 里发送，HTTP 不会等事件成功。
- Consumer 消费后 `MarkMessage`，但当前业务幂等主要依赖 Redis ZSet 相同 member 可能去重；没有完整的事件 ID 幂等表。
- 学习时要区分“代码现在能跑”和“生产级可靠消息系统”：后者还需要 Outbox Pattern、重试、死信、幂等键、消费位点提交时机等。

---

## 6. 重点：Feed 流“推拉结合”

这是整个项目最值得研究的模块。建议单独安排一次或两次学习。

### 6.1 问题背景：为什么不能只用一种模型

假设用户 A 发了一篇文章，要出现在关注 A 的人的时间线里。

#### 纯推（Push / Fanout on Write）

文章发布时，就把这条内容写进每个粉丝的 inbox。

- 优点：粉丝读取 Feed 很快，只读自己的 inbox。
- 缺点：如果一个作者有 100 万粉丝，一次发布要写 100 万次，写放大严重。

#### 纯拉（Pull / Fanout on Read）

文章发布时只写作者自己的 outbox；用户打开 Feed 时，再遍历自己关注的作者，拉取他们的新内容。

- 优点：发布很轻，只写一份。
- 缺点：读取时可能要查很多作者，合并排序成本高。

#### 本项目：推拉结合

- 普通作者：发布时把内容**推**到粉丝 inbox，读时直接读 inbox。
- 大 V / 高粉丝作者：不向所有粉丝推，只写自己的 outbox；粉丝读取时再从大 V outbox **拉**最新内容。

### 6.2 四个领域对象

#### FeedEvent：原始事件

```text
谁（UserID）在什么时间做了什么（EventType + Content）
```

例子：用户 2 发布文章 1。

#### UserFeedItem：写入 inbox/outbox 的项

```text
ItemID    = "article:1"
ItemType  = "article" / "like" / "comment" / "collect" / "follow"
ActorID   = 触发者 ID
Timestamp = 排序时间戳
Content   = 序列化后的附加信息 JSON
```

#### RenderedFeedItem：返回给前端的展示对象

Service 把 UserFeedItem 渲染成：

```text
actor_name, verb, object, object_id, title, summary, link, timestamp
```

#### Inbox / Outbox

- **Inbox**：某个用户“要看到的内容集合”，Redis ZSet，Key 为 `feed:inbox:{userID}`。
- **Outbox**：某个用户“产生的内容集合”，Key 为 `feed:outbox:{userID}`。

用邮箱比喻：

```text
outbox = 作者寄出的信件
inbox  = 收件人收到的信件
```

### 6.3 写入路径：Push 是怎么发生的

文章发布事件到达 `KafkaFeedConsumer.handleArticlePublished`：

```text
1. 创建 item = NewUserFeedItem("article", articleID, authorID, createdAt, content)
2. AddToOutbox(authorID, item)
3. 读取作者 FollowStatistics.Followers
4. 如果 Followers > MaxFollowerForPush（当前 100000）
     停止全量推送，只留 outbox，等待粉丝读取时拉取
5. 否则分页取粉丝（每批 MaxFanoutBatchSize = 1000）
6. 对每个粉丝执行 AddToInbox(followerID, item)
```

这一步是“写时扇出”（Fanout on Write）。

### 6.4 读取路径：Pull 和合并是怎么发生的

`FeedHandler.GetFeed` 调用 `FeedService.GetUserFeed`：

```text
1. 从自己的 inbox 取分页项（offset, limit）
2. 取自己关注的 followee 列表（当前最多取前 100 个）
3. 遍历 followee，读每个作者的关注统计
4. 如果 Followers > bigVThreshold（当前 10000），加入 bigVIDs
5. 对每个大 V，从其 outbox 取最新 10 条
6. allItems = inboxItems + bigVItems
7. 逐条 renderFeedItem，补作者名、文章内容摘要、链接
8. 异步 TrimInbox，保留最新 1000 条
9. 返回 RenderedFeedItem
```

这一步是“读时补拉”（Pull on Read）。

### 6.5 完整推拉图

```text
                          ┌──────────────── 读路径 ────────────────┐
                          │                                          │
GET /feeds ──→ FeedHandler ──→ FeedService ──→ FeedRepository       │
                                 │                 ├─ Redis inbox(自己)
                                 │                 └─ Redis outbox(关注的大 V)
                                 │
                                 └─ 关注关系/统计（判断是否大 V）

写路径：

文章发布/点赞/评论/收藏/关注
   → FeedProducer → Kafka feed_events → KafkaFeedConsumer
                                             ├─ 普通作者文章：写粉丝 inbox（Push）
                                             └─ 写作者 outbox（给 Pull 用）
```

### 6.6 当前实现的阈值与风险点

这些是学习讨论的重点，不是让你一开始就背结论：

1. **写入端和读取端的大 V 阈值不一致**
   - 消费端：`MaxFollowerForPush = 100000`
   - 读取端：`bigVThreshold = 10000`
   - 结果：粉丝数在 1 万到 10 万之间的作者，文章既会被推送到 inbox，又会被读取端从 outbox 拉出来，可能重复。

2. **合并时没有去重，也没有重新按时间排序**

   `allItems := append(inboxItems, bigVItems...)` 只是拼接，再按顺序渲染。可能出现：
   - 大 V 内容重复；
   - 大 V 内容和 inbox 内容顺序交错不正确。

3. **读取时只取前 100 个关注对象**

   如果用户关注超过 100 人，后面的作者不会参与大 V 判断/拉取。

4. **outbox/inbox 主要依赖 Redis**

   Redis 持久化策略、重启、清理会直接影响 Feed 数据；`feed_events` 在 MySQL，可用于重建，但当前重建实现也有扫描和合并上的简化。

5. **事件生产是异步的、可能重复**

   请求成功时事件可能还在发送；Kafka 默认消费语义和重试需要考虑幂等。当前代码没有完整的去重表或 Outbox Pattern。

6. **rebuild 的实现**

   `RebuildUserFeed` 会清空当前用户的 inbox/outbox，然后从 `feed_events` 按时间重放，再按关注关系重建。阅读时重点看：
   - 为什么清空两个 key；
   - 如何排除自己产生的事件；
   - 为什么大 V 只拉最新 10 条；
   - 重放与正常读取之间的重复风险。

### 6.7 Feed 阶段检查点

学完后应能用自己的话回答：

1. 如果一个作者有 200 万粉丝，发布会发生什么？为什么不会同步写 200 万个 inbox？
2. 普通作者的文章从发布到出现在粉丝 `/feeds`，经过哪些组件？
3. 为什么 `UserFeedItem` 要同时放在 inbox 和 outbox？谁是写入方，谁是读取方？
4. 找出一个会产生重复 Feed 的具体场景，并说明修复思路（先不写代码）。
5. 如果把 `bigVThreshold` 改成 0，系统行为会怎样？如果改成 200000 呢？
6. 如果要支持按时间全局排序，合并逻辑应该怎么改？

---

## 7. Elasticsearch 与搜索链路

### 7.1 启动初始化

`main.go` 在启动 HTTP 服务前调用：

```go
ioc.InitializeElasticsearchIndices(app.Search)
```

`UserSearchService.EnsureIndex` 和 `ArticleSearchService.EnsureIndex` 会检查并创建索引：

- 用户索引：`users`
- 文章索引：`articles`

如果启动时 ES 不可用，会记录错误并导致程序退出。

### 7.2 写入链

- 用户注册/修改/删除：`UserService` 尝试同步 ES 文档。
- 文章保存/发布/下架：`ArticleService` 尝试同步 ES 文档。

特点：

- 数据库是主数据源，ES 是搜索投影。
- 当前写入 ES 的错误大多被忽略（`_ = svc.searchSvc.IndexArticle(...)`），所以可能存在 MySQL 成功但 ES 暂时没更新。
- 这是一种最终一致性设计，学习时要思考：要不要重试？要不要异步重建索引？

### 7.3 查询链

```text
GET /search/articles?query=xxx
→ SearchHandler
→ service.SearchService
→ pkg/elasticsearch.ArticleSearchService
→ Elasticsearch articles 索引
→ 处理结果并转为 VO
```

### 7.4 可直接验证的命令

```powershell
# 查看索引
curl.exe -s "http://localhost:9200/_cat/indices?v"

# 查询文章索引
curl.exe -s "http://localhost:9200/articles/_search?pretty"
```

不要直接修改 ES 作为主数据源；先把“MySQL 主存储 + ES 搜索副本”的关系想清楚。

---

## 8. 其他模块：第二阶段再看

### 8.1 评论模块

- `domain.Comment` 使用 `ParentID`、`RootID` 表达邻接表树结构。
- Web 路由：
  - `POST /comments`
  - `DELETE /comments/:id`
  - `GET /comments/articles/:articleId`
  - `GET /comments/:id/children`
  - `GET /comments/hot/articles/:articleId`
- Repository 组合 DAO 与 Redis 评论缓存，包含列表缓存、热评缓存、预加载文章前三条评论等。

### 8.2 互动计数模块

- 点赞、收藏、浏览计数分散在 `interactions` 相关表与 Redis。
- `internal/repository/cache/lua/interaction_incr.lua` 用 Lua 脚本保证 Redis 计数原子性。
- 浏览事件通过 Kafka `article_view` 异步累积，Consumer 批量增加浏览数。

### 8.3 排名任务

- `ioc.InitRankingJob` 每 3 分钟执行一次排名任务。
- `BatchRankingService` 读取文章和互动信息，计算排行。
- `CachedRankingRepository` 组合 Redis 排名缓存与本地缓存。

这些模块适合在掌握主链路后再挑一个专题阅读，不要一开始并行看所有 200 行以上的文件。

---

## 9. 仓库中值得专门讨论的实现差异

以下问题适合作为“代码审计/改进练习”，不要误以为必须马上全部修复：

| 位置 | 现状 | 学习价值 |
|---|---|---|
| `internal/repository/dao/article/article.go` | 发布文章同时写 `articles` 与 `publish_articles` | 同库双表、事务、读写模型分离 |
| `internal/events/feed/consumer.go` | `MaxFollowerForPush = 100000` | 与读取端阈值不一致，适合讨论重复数据 |
| `internal/service/feed.go` | `bigVThreshold = 10000`；合并直接 append | 适合讨论排序、去重、分页一致性 |
| `internal/web/middleware/jwt.go` / `internal/web/jwt.go` | 校验与签发密钥来源不一致，当前靠本地配置绕过 | 学习配置一致性和安全问题 |
| `ioc/db.go` | 本地 `Config.dsn` 未导出，Viper 实际采用默认 DSN | 学习配置绑定、字段导出与 mapstructure tag |
| `internal/service/code.go` | `Config.codeTplId` 未导出，配置模板 ID 可能不生效 | 同上；也涉及 SMS 适配 |
| `internal/service/article.go` 等 | goroutine 复用请求 ctx 或使用后台 ctx 不统一 | 学习 context 生命周期与异步任务 |
| `internal/events/payment/*` | payment producer/consumer topic 名称不一致且未接入 Wire | 说明支付模块尚未完成，不要把它当稳定参考实现 |
| 全仓库 | 基本没有单元测试 | 后续练习可以补 Repository/Service 的接口 mock 测试 |

---

## 10. 推荐学习路线：每一阶段怎么学、怎么验收

不要按文件名字母顺序读。按调用链读，每阶段都有明确产出。

### 阶段 0：整体地图与依赖注入（约 1 次）

**目标**：知道程序如何启动，谁来创建谁。

**阅读**：

1. `main.go`
2. `wire_gen.go` 的 `InitApp()`（只看这一个函数）
3. `wire.go`（对照 Provider Set，不背语法）
4. `internal/domain/user.go`、`internal/domain/article.go`、`internal/domain/feed.go`

**必须回答**：

- MySQL/Redis/Kafka/ES 分别在哪个环节初始化？
- 文章服务和 Feed 服务各自依赖哪些组件？
- Wire 生成的 `InitApp()` 和 `wire.go` 是什么关系？

**验收标准**：能画出 10 行以内的启动依赖图，知道运行项目不需要安装 Wire。

### 阶段 1：一条最简单的用户请求链路（约 1 次）

**目标**：彻底走通 Handler → Service → Repository → DAO/Cache。

**阅读**：

1. `internal/web/user.go`
2. `internal/service/user.go`
3. `internal/repository/user.go`
4. `internal/repository/cache/user.go`
5. `internal/repository/dao/user.go`

**验证**：

- 注册一个新用户；
- 在 MySQL `users` 表看到记录；
- 在 Redis 看到用户缓存（如果已触发缓存）；
- 在 ES `users` 索引看到文档。

**验收标准**：能解释密码在哪里加密、JWT 在哪里生成、JWT 中间件在哪里解析、Repository 和 DAO 如何协作。

### 阶段 2：文章双表与写请求链路（约 1-2 次）

**目标**：理解项目最有代表性的“写链路 + 事务 + 缓存 + 搜索 + 事件”。

**阅读**：

1. `internal/web/article.go`
2. `internal/service/article.go`
3. `internal/repository/article.go`
4. `internal/repository/cache/article.go`
5. `internal/repository/dao/article/article.go`

**验证**：

- 先调用 `/article/edit`，确认 `articles` 表出现草稿；
- 再调用 `/article/publish`，确认 `articles`、`publish_articles` 同时出现记录；
- 检查 Redis `article:pub:{id}` 和 ES `articles`；
- 观察 `go run .` 日志中 Feed 事件是否发送到 Kafka。

**验收标准**：能解释两张表为什么都要写、为什么 Repository 是 `CachedArticleRepository`、缓存失效与事件发送分别发生什么。

### 阶段 3：关注、互动与 Kafka 事件（约 1-2 次）

**目标**：理解“核心业务先写，再通过 Kafka 做后续处理”。

**阅读**：

1. `internal/service/follow.go`
2. `internal/repository/follow.go`
3. `internal/service/interaction.go`
4. `internal/events/feed/producer.go`
5. `internal/events/article/producer.go` 和 `internal/events/article/batch_consumer.go`

**验证**：

- 关注一个用户；
- 点赞/评论/收藏一篇文章；
- 看服务端日志是否出现 `Starting to produce Feed event`、`Successfully sent to Kafka`；
- 查看 Kafka Topic 和 Consumer 日志。

**验收标准**：能列出 5 种 Feed 事件，分别由哪个业务动作触发、写进哪个 Topic、由谁消费。

### 阶段 4：Feed 推拉结合（约 2 次，核心）

**目标**：不仅知道“有 inbox/outbox”，还能推导读写成本、阈值和一致性问题。

**阅读顺序**：

1. `internal/domain/feed.go`
2. `internal/events/feed/consumer.go`
3. `internal/service/feed.go`（先看 `GetUserFeed`，再看 `handle` 对应逻辑和 `RebuildUserFeed`）
4. `internal/repository/feed.go`
5. `internal/repository/cache/feed.go`
6. `internal/events/feed/producer.go`

**验证**：

- 用两个用户 A/B：B 关注 A，A 发布文章，B 调 `/feeds`；
- 用 `docker compose exec redis redis-cli` 查看 `feed:inbox:*`、`feed:outbox:*`、`feed:event:*`；
- 在日志中观察 `Added to author's outbox`、`Successfully pushed to ... followers`。

**验收标准**：

- 画出“发布文章 → Kafka → 粉丝 inbox”的推送图；
- 画出“打开 Feed → inbox + 大 V outbox → 合并渲染”的拉取图；
- 解释为什么阈值不一致会导致重复；
- 能提出至少 2 条改进方案。

### 阶段 5：搜索、评论、互动计数与排名（按兴趣选学）

每个模块都按同一模板：

```text
路由 → Handler → Service → Repository → Cache/DAO/External → 验证
```

不要同时铺开；每次只选一个模块，画出它的接口边界和外部依赖即可。

### 阶段 6：练习与改进

可选练习（从易到难）：

1. 给 `ArticleService.Publish` 和 Feed Producer 增加结构化日志，串起同一个文章 ID。
2. 用 Redis 命令手动观察某个 Feed item 的排序分数。
3. 为 `FeedService.GetUserFeed` 写一个不依赖真实 Redis 的单元测试（先抽象接口或建 mock）。
4. 修复 Feed 两端阈值不一致，并写出重复场景测试。
5. 给 `GetUserFeed` 增加去重和全局排序。
6. 把文章发布事件改成可靠的 Outbox Pattern。
7. 修复 JWT 密钥配置一致性问题，并用测试验证。
8. 为 Repository/DAO 写一两个集成测试，明确哪些需要真实 MySQL/Redis。

---

## 11. 本地验证速查

### 11.1 启动与状态

```powershell
docker compose ps
go run .
```

三个关键中间件检查：

```powershell
# Elasticsearch
curl.exe -s http://localhost:9200

# Redis
docker compose exec redis redis-cli ping

# MySQL 表
docker compose exec mysql8 mysql -uroot -proot -e "USE leaforum; SHOW TABLES;"
```

### 11.2 API 调用注意点

- 注册密码至少 8 位，且包含大写字母、小写字母和数字，例如 `Password123`。
- 登录后 token 在响应头 `x-jwt-token`，访问受保护接口时放：

```text
Authorization: Bearer <token>
```

- 当前 JWT 实现还会校验 `UserAgent`，登录和后续请求最好使用相同 User-Agent。
- `/feeds`、`/article/*`、`/follow/*`、`/upload/*` 等都需要登录，除非在 JWT 忽略路径里明确配置。

### 11.3 Redis 观察 Feed

```powershell
docker compose exec redis redis-cli KEYS "feed:*"
docker compose exec redis redis-cli ZREVRANGE "feed:inbox:3" 0 -1 WITHSCORES
docker compose exec redis redis-cli ZREVRANGE "feed:outbox:2" 0 -1 WITHSCORES
```

（用户 ID 根据你数据库里的实际 ID 替换。）

### 11.4 Elasticsearch 观察

```powershell
curl.exe -s "http://localhost:9200/_cat/indices?v"
curl.exe -s "http://localhost:9200/articles/_search?pretty"
curl.exe -s "http://localhost:9200/users/_search?pretty"
```

### 11.5 日志中值得关注的词

```text
Producing article published event
Feed event saved to database
Feed event successfully sent to Kafka
Received new Feed event message
Added to author's outbox
Successfully pushed to ... followers
Cache hit for public article
```

这些日志是把代码链路和真实运行结果对应起来的最好线索。

---

## 12. 后续带读方式

接下来每次学习按下面的节奏进行：

1. 我给出本次要回答的一个主问题和阅读范围（只读 1-2 个关键函数）。
2. 你用自己的话描述调用链，不需要逐行翻译代码。
3. 我们一起画图并用日志/数据库/Redis 数据验证。
4. 做一个小练习或回答检查问题，确认不是“看懂字面”，而是能推导行为。
5. 通过后再进入下一阶段，必要时更新本指引。

### 第一项作业（现在就可以做）

先打开 `wire_gen.go` 的 `InitApp()`，只读构造部分，回答三个问题：

1. 从 `InitApp()` 看，哪些基础设施最先被创建？文章服务和 Feed 服务分别依赖哪些对象？
2. 为什么 `InitApp()` 最后要把 `engine`、`Consumers`、`Cron`、`Search` 放进 `App`？
3. 如果让你新增一个“文章被收藏后写消息到 Kafka”的功能，你会优先改 Service、Repository、Web 还是事件模块？为什么？

---

## 13. 术语表

| 术语 | 在 Leaforum 中的含义 |
|---|---|
| Handler | Gin 路由处理函数，负责 HTTP 输入输出 |
| Service | 用例和业务流程编排 |
| Repository | 面向领域的数据访问接口/组合层 |
| DAO | 直接操作 MySQL 的 GORM 对象 |
| Cache | Redis 缓存实现，通常被 Repository 组合 |
| Domain | 业务实体与值对象，不依赖 Gin/GORM |
| DTO / VO | HTTP 输入结构体和响应结构体 |
| DI / Wire | 依赖注入与编译期生成装配代码 |
| Producer | 向 Kafka 发消息的组件 |
| Consumer / Consumer Group | 从 Kafka 订阅并处理消息的组件 |
| Topic | Kafka 消息类别，例如 `feed_events` |
| inbox | 用户接收到的 Feed 项集合（Redis ZSet） |
| outbox | 用户自己产生的 Feed 项集合（Redis ZSet） |
| Push / Fanout on Write | 发布时写入所有粉丝 inbox |
| Pull / Fanout on Read | 读取时从作者 outbox 拉取 |
| Big V | 粉丝数超过阈值、需要特殊分发策略的作者 |
| Cache-aside | 先读缓存、未命中查库并回填的常见模式 |

---

## 14. 当前阶段结论

现在不需要再纠结环境。你已经有：

- 可启动、可扩展的本地核心环境；
- 可以观测的 MySQL/Redis/Kafka/Elasticsearch；
- 可以实际验证的注册、登录、文章、关注、Feed、搜索、OSS；
- 一条足够清晰的主线：**Web → Service → Repository → Cache/DAO** 以及 **Service → Kafka → Consumer → Feed**。

接下来的目标不是“把每行代码看懂”，而是能够：

> 看到一个接口，能说出它经过哪些层；看到一个事件，能说出它被谁生产、发给谁、写到哪里；看到 Feed，能解释为什么某些内容被推送、某些内容被拉取，以及当前实现有什么取舍和问题。