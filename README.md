# DLSiteFilter

按作品名、社团或 RJ 编号查找 DLsite 作品，按标签、年龄、价格和评分筛选，也可以从一部作品出发查找相似作品，支持自动数据同步。

![作品发现与筛选界面](assets/image-20261229102021133.png)

## 快速启动

所有命令均在项目根目录执行。已有数据库可跳过前两步。

1. 将 [展示库的三个分卷](demo/)（`.z01`、`.z02`、`.zip`）放在同一目录，用支持分卷 ZIP 的工具打开 `database-2026-12-27.zip` 并解压。展示库收录了截至 2026-12-27 的 452,871 部作品。
2. 将解压出的 `database-2026-12-27/database/` 复制到项目根目录，确认 `database/` 下有 `works.sqlite`、`genre_table.json`、`genre_vec.json` 和 `workformat.json`。
3. 安装 Docker Compose 后运行 `docker compose up -d --build server`，打开 [作品列表](http://127.0.0.1:8080/)。此模式只读展示库，不启动采集。

| 运行方式 | 启动 | 停止 |
| --- | --- | --- |
| Docker，仅网站 | `docker compose up -d --build server` | `docker compose stop server` |
| Docker，网站与每日同步 | `docker compose up -d --build` | `docker compose down` |
| Windows 本机，仅网站 | `.\start.ps1` | `.\stop.ps1` |
| Windows 通过 Docker 启停两个服务 | `.\start.ps1 -Docker` | `.\stop.ps1 -Docker` |

本机启动需要 Go 1.23.9 和 Node.js 22.19+。启动脚本会安装前端依赖并构建应用。启动后可通过 [`/api/info`](http://127.0.0.1:8080/api/info) 查看作品总数和数据库修改时间。

## 技术栈

| 模块 | 实现 |
| --- | --- |
| 网页 | React、TypeScript、Vite 构建静态资源，由 Gin 提供页面和 API |
| 数据存储 | Go、GORM、SQLite 存储作品和同步进度，JSON 保存标签、分类及向量 |
| 采集与推荐 | Go 标准库负责 HTTP 请求、并发调度和定时任务。Python 3.11、PyTorch 和 Sentence Transformers 生成日文标签向量，Go 计算相似度 |
| 部署与日志 | Docker Compose 分开运行 `server` 和 `sync`，支持 Linux AMD64 / ARM64。Zap 记录日志，Lumberjack 负责轮转 |

## 数据同步原理

`sync` 在 `.local/sync/` 中更新采集副本。`server` 只读 `database/` 中已发布的数据。一次 `-daily` 分四步完成。

1. **按日期补采。** [同步计划](internal/usecase/syncer/plan.go) 根据 `sync_days` 和 `sync_failures` 计算截至日本时间昨天的缺口。假如 14 日失败、15 日成功，下次只补 14 日。
2. **并发读取，串行写入。** [工作协程](internal/usecase/syncer/worker.go) 通过 Channel 领取日期并返回结果，共享请求限速器。[写入端](internal/repository/sqlite/sync.go) 按天提交事务，作品、新标签和进度一起保存。单日失败会回滚并记录原因，其他日期继续。
3. **按标签复用向量。** 作品通过编号引用标签。发现新编号时尝试补齐五语译名，缺译名时显示日文原名。[向量更新](internal/usecase/genres/vectors.go) 只为新增、日文改名或向量无效的标签调用 Python。所有引用同一标签的作品共用一个 768 维向量。
4. **校验后发布。** [发布程序](internal/repository/snapshot/publish.go) 校验 SQLite、已有作品编号和标签向量，通过后切换 `database/CURRENT`。[网站](internal/core/snapshots.go) 每 2 秒检查版本，加载成功后切换新请求，旧请求继续完成。补采或向量生成失败时保留线上版本。

## 同步命令

日常运行只需启动两个服务。`sync` 默认在每天日本时间 02:00（北京时间 01:00）执行，启动后等待下一次计划时间。需要立即更新时运行 `-daily`。

```sh
docker compose run --rm sync -show
docker compose run --rm sync -daily
docker compose logs -f sync
```

下表使用本机命令。Docker 下将 `go run ./cmd/sync` 换成 `docker compose run --rm sync` 即可。若只构建过网站，先运行 `docker compose build sync`。

| 用途 | 命令 |
| --- | --- |
| 查看进度和失败原因 | `go run ./cmd/sync -show` |
| 补采、补标签、更新向量并发布 | `go run ./cmd/sync -daily` |
| 常驻执行每日任务 | `go run ./cmd/sync -schedule` |
| 仅补采到昨天 | `go run ./cmd/sync -update` |
| 指定日期范围，含首尾两天 | `go run ./cmd/sync -date 2026-12-25 -to 2026-12-27` |
| 强制重采已完成的日期 | `go run ./cmd/sync -date 2026-12-27 -force` |
| 仅刷新已有作品的价格、在售状态和统计数据 | `go run ./cmd/sync -date 2026-12-27 -refresh` |
| 更新标签、五语译名、作品类型及向量 | `go run ./cmd/sync -genres` |
| 修复缺失或无效的向量 | `go run ./cmd/sync -vectors` |
| 校验并发布已有副本 | `go run ./cmd/sync -publish` |
| 回退网站版本，保留采集副本 | `go run ./cmd/sync -rollback` |
| 查看全部参数 | `go run ./cmd/sync -h` |

**手动维护时**，`-update`、`-date`、`-genres` 和 `-vectors` 只更新副本。确认结果后用 `-publish` 发布。手动发布允许存在失败日期，建议先用 `-show` 检查缺口。

### 配置与日志

- 在 [config.yaml](config.yaml) 中设置 `sync.time` 和 `sync.workers`。默认最多并发采集 3 个日期，所有协程共享 2 秒的请求间隔。临时网络错误最多尝试 3 次。
- 端口、数据目录、同步时间、并发数和容器代理可参考 [.env.example](.env.example)。修改 Compose 环境变量后重新运行 `docker compose up -d`。
- `logs/sync.log` 记录每次同步的日期、重试、错误及新增、更新和跳过的作品数量。`logs/server.log` 记录网站请求和版本切换。

### 本机向量环境

Docker 同步镜像已包含 Python 依赖。本机需要生成向量时，先用 64 位 Python 3.11 执行以下命令。首次推理会下载模型，缓存位于 `.local/embedding-model/`。

```powershell
py -3.11 -m venv .local/embedding-env
.\.local\embedding-env\Scripts\python.exe -m pip install -r tools/embedding/requirements.txt
```
