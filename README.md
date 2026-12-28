# DLSiteFilter

## 使用展示数据库

1. 在一份全新的项目目录中，将 [展示数据库（截至 2026-12-27，452,871 部作品）](demo/database-2026-12-27.zip) 解压到项目根目录，确认存在 `database/works.sqlite`。
2. 运行 `docker compose up -d --build server`，打开 [作品列表](http://127.0.0.1:8080/)。
3. 运行 `docker compose down` 停止展示。只启动 `server` 不会自动采集或修改数据库。

## 如何启动应用服务器？

| 运行方式 | 启动 | 停止 |
| --- | --- | --- |
| Local PC | `.\start.ps1` | `.\stop.ps1` |
| Docker Compose | `.\start.ps1 -Docker` | `.\stop.ps1 -Docker` |

## 每日同步和网站发布

首次部署需要一套完整的初始数据。把 `works.sqlite`、`genre_table.json`、`genre_vec.json` 和 `workformat.json` 放进 `database/`。如果本地已采集到较新日期，同时迁移 `.local/sync/` 里的这四个文件。复制前先结束写入，保留数据库中的成功日期和失败记录，避免重新采集。也可以先在本机执行 `-publish`，然后完整迁移 `database/`，包括版本目录和标记文件。

```powershell
docker compose up -d --build
docker compose run --rm sync -show
docker compose run --rm sync -daily
```

第一条启动网站及常驻的 Go 定时程序。后两条分别查看进度和立即运行一轮，按需使用。定时程序启动时等待下个执行时刻。默认每天日本时间 02:00（北京时间 01:00）开始，两次任务不会重叠。可设置 `sync.time` 或环境变量 `DLSITE_SYNC_TIME`，使用日本时间的 24 小时制 `HH:MM`。重启服务使新配置生效。需要代理时，仅为同步容器配置 `DLSITE_SYNC_PROXY`，示例见 `.env.example`。宿主机代理须允许从容器访问。

| 操作 | Docker | 本机 |
| --- | --- | --- |
| 采集到昨天、补标签和向量并发布 | `docker compose run --rm sync -daily` | `go run ./cmd/sync -daily` |
| 只补采，不发布 | `docker compose run --rm sync -update` | `go run ./cmd/sync -update` |
| 发布已有副本，不重新采集作品 | `docker compose run --rm sync -publish` | `go run ./cmd/sync -publish` |
| 回退网站数据，保留采集副本 | `docker compose run --rm sync -rollback` | `go run ./cmd/sync -rollback` |
| 查看进度和失败原因 | `docker compose run --rm sync -show` | `go run ./cmd/sync -show` |

1. `-daily` 按 `-update` 规则补失败日期和新增日期，只读到日本时间昨天。失败日期之外的任务继续执行，每日独立提交。强制重采早期日期若失败，也会在增量模式中重试。统计刷新失败单独处理。
2. 每部作品只保存标签编号。作品接口给出的新编号和日文名称与作品在同一事务内写入副本，保存在 `sync_tags`。发现新编号时，自动任务尝试采集五语目录。目录未收录或临时不可用时，保留日文原名，网页缺少译名时也会用这个名称。每周日如仍缺译名会再次尝试。需要提前刷新可运行 `-genres`。
3. Go 复用日文名称未变的有效向量。需要新向量时才启动容器中的 Python CPU 模型，推理完成即退出。模型缓存在 `.local/embedding-model/`，首次下载需要联网。可预先迁移整个缓存以节省部署时间。
4. 采集出错或模型失败时，自动任务保留网站现有版本，已成功写入的日期不会丢失。下一次 `-daily` 即使没有新日期也会继续补标签和发布。手动 `-publish` 可在有失败日期时发布现有数据，会显示缺口警告，并照常校验数据完整性。
5. 发布前检查 SQLite、作品编号、标签引用及向量。网站只读挂载 `database/`，同步容器写入 `database/releases/`，通过 `CURRENT` 一次切换四个文件。网站约每 2 秒检查版本，加载成功后新请求使用新版，旧请求继续完成。首次升级需重新构建并启动网站。`PREVIOUS` 用于回退，初始数据留在根目录。保留最新三版和正在使用或可回退的版本。为采集副本、备份和发布版本预留磁盘空间。重复发布相同版本不会覆盖回退点。

同步期间请勿手动移动数据库文件。容器异常退出后，Linux 会尝试接管已释放且能识别的本项目文件锁。若仍提示锁冲突，先核对是否存在同步进程。遇到 SQLite 日志文件时停止发布，先完成数据库恢复或检查点，避免直接删除日志。

`logs/sync.log` 按行记录 JSON，和网站请求日志分开，沿用 `log` 的轮转配置。可按 `run` 找一次任务，按 `day` 查某天的重试、错误及新增、更新、跳过数量。`-show` 也会列出最近一次失败原因，补采成功后从待重试列表移除。旧版本只保存了失败日期，无法追溯当时的错误。

```powershell
Get-Content .\logs\sync.log -Tail 20 -Wait -Encoding utf8
docker compose logs -f sync
```

## 标签、翻译与向量同步

在项目根目录执行命令。标签和作品共用同一份副本及目录锁，默认目录为 `.local/sync/`。日常维护直接运行 `-daily` 即可。单独的标签命令只更新副本，需要 `-publish` 才会在网站生效。

| 用途 | 命令 |
| --- | --- |
| 采集标签、官方译名及作品数量，自动补齐向量 | `go run ./cmd/sync -genres` |
| 从保存的原始目录响应中导入 | `go run ./cmd/sync -genres -genre-input .local/genre-input` |
| 合并作品提供的标签并修复缺失、维度错误或全零的向量 | `go run ./cmd/sync -vectors` |
| 按副本的日文名重新计算所有向量 | `go run ./cmd/sync -vectors -force` |

各命令可用 `-out` 指定副本目录。`-genres` 会读取 `maniax`、`home` 和 `girls-pro` 三个分区的日语、英语、简体中文、繁体中文和韩语目录，按标签编号合并，重新汇总三个分区的作品数。作品类型以 `maniax` 为准。保留旧作品引用的历史标签。日文名不变且此次缺少某个语种时沿用已有译名，其余缺失译名保持为空。

在线目录遇到地区限制、语言响应异常或统计页面解析失败时会停止更新。若有已保存的目录响应，在 `-genre-input` 指定目录下建立同名的三个分区子目录。每个子目录包含 `ja_JP.json`、`en_US.json`、`zh_CN.json`、`zh_TW.json`、`ko_KR.json` 和 `counts.html`。JSON 为对应语言的 `/{分区}/fs/=/api_access/1` 原始响应，HTML 为 `/{分区}/genre/list` 的统计页。导入时使用与在线采集相同的解析和校验流程。

### 本地向量计算

首次准备向量计算环境时使用 64 位 Python 3.11，在项目根目录运行以下命令。

```powershell
python -m venv .local/embedding-env
.\.local\embedding-env\Scripts\python.exe -m pip install -r tools/embedding/requirements.txt
```

Go 负责采集、合并、增量判断和写入。仅需计算时才启动本地 CPU 推理进程，完成后退出。Web 服务和单独的作品采集不需要 Python。首次计算会把固定版本的 [Sentence-LUKE 日语模型](https://huggingface.co/sonoisa/sentence-luke-japanese-base-lite) 缓存到 `.local/embedding-model/`，权重约 532 MB。模型缓存齐全后，离线导入及向量修复均可在本机完成。

日文标签按 `/` 拆分，各词分别编码后逐维取平均。只改翻译或计数时复用已有的 768 维向量。新增标签、日文改名或向量无效时才重算。手动修改本地日文名后可用 `-vectors -force` 刷新全部向量。

三份文件 `genre_table.json`、`workformat.json` 和 `genre_vec.json` 先在临时目录中通过查询服务使用的翻译与向量校验，再一起更新。内容无变化时不写文件。替换失败会尝试回滚，上一版保留在同目录的三个 `.bak` 文件中。需要手动恢复时请一并恢复三份文件。

## 作品数据同步

在项目根目录运行 `go run ./cmd/sync`。命令按日本上架日期读取公开目录，首次写入时将配置的数据文件复制到 `.local/sync/`。网站继续只读使用当前发布版本。通过 `-out` 可指定其他副本目录，后续操作需使用同一个目录。

| 用途 | 命令 |
| --- | --- |
| 查看作品总数、连续同步进度及失败日期，尚无副本时查看源库 | `go run ./cmd/sync -show` |
| 限量试跑 3 条 | `go run ./cmd/sync -date 2023-07-11 -limit 3` |
| 同步一天或指定起止日，包含首尾两天 | `go run ./cmd/sync -date 2023-07-11 -to 2023-07-12` |
| 重新采集已经完成的指定日期 | `go run ./cmd/sync -date 2023-07-11 -force` |
| 从连续完成的次日补到日本时间昨天 | `go run ./cmd/sync -update` |
| 只刷新已有作品的价格、在售状态、下载量、评分、评分人数和评论数 | `go run ./cmd/sync -date 2023-07-10 -refresh` |

在 `config.yaml` 的 `sync` 下设置 `workers`。默认同时处理最多 3 个日期，可填 1 至 32，设为 1 时按日期顺序采集。进程环境变量 `DLSITE_SYNC_WORKERS` 优先于 `.env` 中的同名设置，两者均可覆盖 YAML。

```yaml
sync:
  workers: 3
  time: "02:00"
```

所有采集协程共享请求间隔，默认每 2 秒最多发起一次请求，可用 `-interval 5s` 调整。网络请求可以重叠，数据库始终由一个协程按结果返回的顺序逐日写入。单日临时网络错误最多尝试 3 次。遇到 HTTP 429 时所有协程共同等待服务端指定的冷却时间。

上游一次返回一天的目录。`-limit` 限制整个任务处理的源记录数，重复或跳过的作品也计入限额。限量试跑使用单个协程，避免提前请求下一天。试跑会写入副本，试跑、刷新统计和采集当天均不推进进度。旧库首次按最晚上架时间推算起点。空库以指定开始日期的前一天为初始基准，须先用 `-date` 指定开始日期，并准备好标签和向量文件。

完整同步逐日提交作品与进度。同一作品编号只保留一条记录，内容不变时跳过。新编号随作品暂存，已有但缺少向量的标签也会保留。没有标签的作品仍会跳过。

例如 `-genres` 显示 405 个标签，只代表这次合并后的目录大小。2023-07-22 的作品 `RJ01076333` 还带有目录里没有的 `588`「素材集」。采集时保留作品和编号的关联，发布前按日文名为它计算一个 768 维向量，其他带有该标签的作品共用这份向量。旧版本已过滤的编号无法仅靠更新标签表恢复。需要时先执行 `go run ./cmd/sync -date 2023-07-22 -force`，再执行 `go run ./cmd/sync -daily`。

普通采集按日期记录成功或失败。即使某一天重试后仍失败，其余日期也会继续，结束时汇总并返回非零退出码。用 `-show` 查看待补采、待刷新日期。`-update` 和普通 `-date` 都会跳过范围内已完成的日期。例如 7 月 14 日失败、15 日和 16 日成功后，再跑同一范围只会请求 14 日，补齐后进度自动接续到 16 日。使用 `-refresh` 时始终重新获取指定日期的统计，失败后按对应日期加 `-refresh` 重试。

已有副本每次写入前备份到同目录的 `works.sqlite.bak`。回退时先关闭访问该副本的进程，保留当前文件，再用备份替换副本中的 `works.sqlite`。首次运行可从原数据目录重新复制。网站数据目录与采集目录必须分开。通过 `-publish` 发布，避免修改正在使用的文件。

## 网页开发与部署

前端使用 React、TypeScript 和 Vite。在 `web` 目录执行 `npm ci` 后，`npm run dev` 启动开发预览，将 `/api` 请求转发到本机 8080 端口。自定义后端端口时需同步调整 `web/vite.config.ts` 的代理地址。

`npm run build` 生成 `web/dist`，由 Go 服务同时提供页面、静态资源和接口。Docker 在独立构建阶段安装前端依赖，运行镜像无需 Node.js。部署时将数据目录挂载为只读。

## 作品发现

- 打开网站直接显示作品列表，默认筛选「全年龄」和「音声 · ASMR」，展开并选中全部排除选项，按最新发售排序。筛选条件变更后自动回到第一页。「重置」恢复默认筛选，「清空条件」移除筛选。顶部支持输入作品名或社团名。普通搜索调用 `POST /api/search`，按条件过滤后分页，每页默认 24 部，最多 48 部。支持按下载量、发售时间、评分或价格排序。
- 搜索 6 位或 8 位编号（可带 RJ 前缀）时，列表上方会单独显示该作品。点击「查找相似作品」才会使用它的标签进行推荐，列表始终按侧栏条件筛选。相似结果的排序与翻页在推荐的最多 240 部作品中进行。
- 收藏、筛选预设、最近使用的条件、屏蔽规则和偏好保存在当前浏览器。屏蔽规则随检索请求提交，在普通分页和相似排名之前生效。收藏夹仍可查看已屏蔽的收藏作品。
- 浏览器按需从图片站点加载封面。加载失败或启用隐藏选项时显示占位图。

## 相似作品查询

启动前确认数据目录包含 `works.sqlite`、`genre_table.json`、`workformat.json` 和 `genre_vec.json`。向量文件以三位标签编号为键，每个值是 768 个数字组成的数组。展示压缩包包含这四个文件。

按编号查相似时仅提取作品标签，作品类型、年龄、日期、评分和其他限制沿用侧栏选择。`POST /api/similarity` 用 `genres` 计算排名，`rj_id` 用于排除参考作品。以下为请求示例。

```json
{
  "genres": "078+004+032+125+128",
  "rj_id": "RJ285861",
  "categories": "SOU",
  "ages": "001",
  "weight_func": 4,
  "dlcount": 50
}
```

搜索标签最多 10 个。可用 `included_genres`、`excluded_genres` 分别指定最多 5 个必须包含或排除的标签。多项以 `+` 分隔。成功响应中 `info.length` 为候选总数，`result` 最多包含 240 组作品编号与分数，按分数降序、同分按编号升序排列。
