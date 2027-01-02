# QuickDock 插件集合

> 我开发的所有 QuickDock **非内置插件**的集中仓库。QuickDock 是 Windows 桌面效率工具（[主仓库](https://github.com/parieses/quickdock)），插件提供「命令面板命令」与「独立前端页面」两种形态，安装即生效、无需重启。

[![插件数](https://img.shields.io/badge/插件-82-blue)](#插件分类总览)
[![分类](https://img.shields.io/badge/分类-11-9cf)](#插件分类总览)
[![平台](https://img.shields.io/badge/平台-Windows-0078D6)](#安装方法)
[![许可证](https://img.shields.io/badge/license-MIT-green)](#许可证)
[![在线市场](https://img.shields.io/badge/市场-QuickDock%20Online-ff69b4)](#在线市场)

---

## 项目简介

这个仓库收集了我为 QuickDock 编写的 **82 个插件**，覆盖开发调试、办公效率、网络/安全、系统工具、内容创作与休闲游戏等场景。所有插件：

- **本地优先**：数据处理默认在本机完成，需要联网的插件会在说明里标出（如 `breach-check` 查泄露库、`image-uploader` 传图床）。
- **权限透明**：每个插件在 `plugin.json` 静态声明所需权限（`network` / `filesystem` / `clipboard` / `shell` / `process` / `processKill`），安装时展示、fail-closed。
- **一键发布**：推送代码后 CI 自动打包 zip 并生成在线市场索引，应用内「在线市场」随即可见。
- **仅支持 Windows**（当前发布策略，见下方「发布流程」说明）。

---

## 最近更新

> 以下日期取自真实提交记录。更早的变更见 [Releases](https://github.com/parieses/quickdock-plugins/releases) 与各插件 `plugin.json` 的 `changelog`。

- **2027-01-02 · 全库主题继续对齐宿主 2027-01 版（82 个插件 patch +1）**：令牌层对齐宿主 slate 色板（深色面层 `#0f172a / #162033 / #27364c`、强调蓝 `#6fa6f2`、语义色 ink / solid / soft / border 分层、材质档四级面层）；组件层同步：输入框聚焦改为中性边框 `#4b5b73` 并去掉蓝色光环、卡片改 14px 圆角 + 1px 描边 + 两段式投影、按钮 30px 高并补 `active` 按压缩放、选中态（分段 / 列表 / 树 / 标签）统一中性高亮、新增遮罩 / 弹窗 / 浮层底色令牌与宿主同款的原生勾选框 / 单选框绘制。`photo-library` fork 主题手工合并新令牌。
- **2026-12-06 · `hosts-manager`「无法设置和编辑」修复（1.0.12）**：四个问题叠加。① 前端「添加」把没有 `line` 字段的新条目塞进 `hosts-save`，后端按 0 处理改写了文件头注释（`# Copyright` 被反注释），新条目反而没写入；现在添加直走 `hosts-add`，`hosts-save` 也会跳过无有效行号条目。② 此前根本没有编辑入口——新增行内编辑（改 IP / 主机名，Enter 保存 / Esc 取消）与删除，后端补 `hosts-update` / `hosts-delete`，校验规则与添加共用、编辑保留原启用状态。③ 权限声明是 `filesystem: true`，只代表能弹文件对话框，源码直接读写文件会被安装期权限审计拒绝；改为指向 hosts 目录的 `read` / `write` scope。④ 宿主清单是 `asInvoker`，普通权限下写系统 hosts 必然 `Access is denied`——新增 UAC 提权通道：内容落临时文件后 `ShellExecuteExW("runas")` 拉起自身 `--apply-hosts` 写入，点一次「是」即生效；提权子进程只接受系统临时目录下的 `qd-hosts-*.txt`、目标恒为系统 hosts。配套把 `backend.timeout` 提到 90s（默认 20s 会先于 UAC 操作超时），界面顶部在非提权状态给出提示条。
- **2026-12-06 · 移除 3 个已被主程序内置功能覆盖的插件（84 → 82）**：主程序（`E:\pp\quickdock`）这一轮把 OCR 识别做成了内置双引擎（系统原生 + PaddleOCR），`ocr-tool` 随之退场；`port-scanner` 的端口枚举 / PID / 进程名 / 结束进程在 `PortPage` 已是超集（且 `port_list` 已注册为只读 MCP 工具，AI 与命令面板都能用）；`vault` 的「主密码 + 可导出密码本」模式与内置凭据中心（DPAPI 免主密码、浏览器扩展自动填充）定位重叠。三个插件的目录、图标注册、README / 开发指南表格与存量豁免台账一并清理，插件总数 82、分类求和一致。`app-manager` 保留——内置应用扫描只服务启动器，注册表体积 / 发布者 / 卸载能力是插件独有的。
- **2026-11-16 · `control-receiver` 修掉「1 fps = 本机瓶颈」误报（1.3.3）**：手机端 `STATS.fps` 报的是编码器帧率配置（恒定 46），不是实际出帧数——画面静止时编码器几乎不产帧、码率跌到几十 kb/s，本机自然只解出 1~2 fps，旧逻辑拿两者相比必然得出「本机解码/渲染跟不上」的错误结论。现在只有码率 ≥0.5 Mbps（画面确实在动）时才做该提示。配套手机端 v0.21 同时把编码长边 1280 提到 1920（1440×3200 竖屏从 576×1280 提到 864×1920），并去掉「`decodedFps` 偏低即判拥塞」的自适应判据（否则静止画面会被一路压到码率地板，越看越糊）。
- **2026-11-16 · `control-receiver` 适配新版 QPM 手机端协议（1.3.2）**：手机端 2026-11-13 的性能优化提交把视频帧改成**明文且不占 AES-GCM 计数**，接收端仍逐帧解密，首个视频帧校验失败后 `readLoop` 主动断开并反复重连（表现为「连上即断」）；同时帧头在 `flags` 后新增 `sentAtMs:u32`，H.264 载荷起点从 9 字节变 13 字节，旧代码把时间戳当 NAL 数据，Annex-B/AVCC 识别失败会黑屏。现在 `secure.go` 对 `0x01` 视频帧原样透传且不推进方向计数（控制 / 文件 / 配对帧仍加密），并按首个 NAL 的封装特征自动嗅探新旧帧头，两种格式都能正确出画。顺带补齐新协议能力：每秒发 `PING`(0x24)、用 `PONG`(0x25) 回带算 RTT，并发 `FEEDBACK`(0x26) 上报帧率 / 链路积压 / RTT 驱动手机端自适应码率，积压由 `sentAtMs` 的到达与发送间隔差推算；`SCREEN_INFO` 追加的编码尺寸前 12 字节不变、无需处理，连续手势 `0x27`–`0x29` 未接入（旧 TAP/SWIPE 仍可用）。**需配套 2026-11-13 之后的手机端**，与更早版本混连不兼容。
- **2026-11-05 · `net-traffic` estats 1784 与 `hosts-manager` 写入权限修复（1.2.2 / 1.0.10）**：两处报错都跟「没提权」无关。`net-traffic` 的 1784 是 `ERROR_INVALID_USER_BUFFER`（提供给请求操作的用户缓冲区无效）——`SetPerTcpConnectionEStats` 的 Rw 缓冲区写死 4 字节，而部分 Windows 版本要 1 字节 `BOOLEAN`；本机探针证实未提权时任意尺寸都返回 5、提权后才可能碰到 1784，所以旧提示「需以管理员身份运行宿主」纯属误导。现按 1 → 4 字节自适应并缓存成功尺寸，错误码分流给出可照做的说明。`hosts-manager` 则是把 hosts 写成「临时文件 + `os.Rename` 原子替换」：替换 `system32\drivers\etc\hosts` 需要目标 DELETE 权限且常被安全软件句柄拦住，管理员身份下照样 `Access is denied`；改为原地截断写入（与 port-scanner / wifi-manager 一致），保留备份、落盘与只读属性兜底。顺带修掉 `hosts-manager` 里一个更致命的协议 bug：前端发字符串 id、后端按 `int64` 接收，整条请求被静默丢弃，UI 里所有 hosts 操作都会 20 秒超时；现改 `json.RawMessage` 原样回显，字符串与数字 id 都兼容。
- **2026-11-05 · `color-converter` 移除重复取色（1.1.3）**：宿主截图覆盖层已自带跟随光标的放大镜取色卡（可复制 HEX / RGB），插件里的 F8 热键取色就成了重复实现，还会在命令面板与宿主取色入口撞名。本版删掉取色按钮、隐藏窗口 / 通知提示、轮询回填，以及后端 `GetPixel` 采样与热键状态机（`picker_windows.go` / `picker_unix.go` 一并移除）；命令入口由 `screen-pick` 改名为 `color-panel` 并去掉取色搜索词。HEX / RGB / HSL 三栏互转、原生拾色器、英文色名识别与三个复制按钮全部保留，转换仍在前端完成。
- **2026-11-05 · `net-traffic` 按程序流量与协议修复（1.2.0）**：修掉一个致命协议 bug——前端发 `nt_N` 字符串 id、后端却按 int64 接收，请求被静默丢弃，真实 UI 里所有快照都拿不到回包，这才是「每个程序的上传/下载没显示」的根因，与管理员权限无关。现新增默认「按程序」视图：按 PID 聚合每条 TCP 连接的 `DataBytesIn/Out` 差分，给出每个程序的实时速率与会话累计；estats 改为每轮先启用再读取、单条失败不再全局熔断；状态栏直接显示插件进程是否已提升到管理员令牌，未提升时给出明确原因。能力边界也标清楚了：仅 IPv4 TCP 可精确计量，Windows 没有按连接的 UDP 字节统计接口。
- **2026-11-05 · 新增 `activity-timeline`（电脑活动痕迹）**：电脑被别人借走之后，选一段日期就能把 Windows 自留的痕迹拼成时间轴——登录/解锁（`4624 LogonType=7`）、密码输错（`4625`）、开关机唤醒、跑过的程序（Prefetch / UserAssist / BAM / Sysmon）、插过的 U 盘（USBSTOR 序列号 + SetupAPI）、打开过的文件（Recent LNK / Jump Lists）、删过的文件（回收站 `$I`）、装过的软件与服务。并发聚合 16 类只读取证源，每条都标「确证 / 交叉印证 / 推断」与来源，另附「证据完整度体检」说明哪些源因权限或未开审核读不到、日志最早能追溯到哪天，可导出 CSV / HTML。全程只读，不开启审计、不改系统设置。
- **2026-11-04 · database 筛选条件可临时停用（1.9.6）**：想「临时看一版不带筛选的结果」以前只能把筛选值删掉，查完再一个字一个字敲回去。现在每列筛选框左侧多了一个勾选框：取消勾选，该列条件就不参与本次查询，值仍留在框里（查全量）；勾回去立刻恢复。筛选条还加了「⏸ 停用全部（N）」一键挂起所有条件、「▶ 恢复停用（N）」一键原样恢复，值全程保留；「全部清除」仍是连值一起删。停用中的条件一眼可辨——筛选框变虚线灰框、列头角标从「筛」变「停」、条件 chip 灰显并把条件值划掉（点 chip 仍能定位到那一列）。在被停用的列里重新输入并回车会自动恢复该列，Esc 清空 / ✕ 移除则连停用标记一并清掉，不会留下看不见的残留状态。
- **2026-11-04 · database 修复高亮光标错位并新增 Ctrl+R 刷新（1.9.5）**：上一版加的 SQL 语法高亮让「鼠标点哪光标都偏」——高亮层是 `<pre><code>`，浏览器默认给 `code` 指定 `font-family: monospace`（落到 Courier New），与 textarea 实际用的 `--font-mono`（Cascadia/Consolas）字宽不一致，看到的字和不可见的真光标完全错位；现让 `code` 强制继承字体，并给 textarea 补齐与高亮层相同的 `pre-wrap + break-all` 换行策略、隐藏编辑器滚动条（出现滚动条会让内容区窄约 17px 再次错位，滚轮仍可滚动）。另新增 Ctrl/⌘+R 刷新数据，与 F5 完全等效（只在表的「数据」页按当前筛选 / 排序 / 页码重查并还原滚动位置），已阻止浏览器默认刷新行为。
- **2026-11-03 · database 支持 F5 刷新数据与 Ctrl+S 保存（1.9.4）**：此前按 F5 会把插件 iframe 刷回初始页，开着的标签、筛选、查询全丢；现在 F5 只在表的「数据」页生效——按当前筛选 / 排序 / 页码重查一次并还原滚动位置，典型场景就是筛选条件不动、库里数据被别人改了，按一下看最新值；其他页面按 F5 不接管刷新，只给一句提示（正在编辑单元格时提示先回车或 Esc）。Ctrl+S 按上下文保存：设置 / 连接 / 新建 Key / 新增行 / 批量修改弹窗优先，其次是表格里还没回车提交的单元格；数据库没有「整表暂存」，所以没有可保存对象时明确提示，不做假动作。两者都阻止浏览器默认行为（F5 整页刷新、Ctrl+S 弹「保存网页」）。
- **2026-11-03 · database 时间字段回写报错与 SQL 编辑体验（1.9.2 / 1.9.3）**：日期时间列显示成 `2026-01-29T13:22:16Z`，照着改回去就报 `Error 1292`——MySQL DSN 开着 `ParseTime=true`，驱动把 DATETIME 转成 `time.Time`，`database/sql` 往 `RawBytes` 回填时按 RFC3339Nano 格式化，于是「看到的值」和「数据库认的值」是两种写法；关掉后取回原始文本 `2026-01-29 13:22:16`，显示与回写完全一致。SQL 美化重写成括号深度感知的排版，`IN (子查询)`、`COUNT(*)`、`VALUES(...)` 里的内容不再被当顶层子句拆乱；编辑器补上离线语法高亮（关键字 / 字符串 / 数字 / 注释，透明 textarea 叠加高亮层，零外部依赖）。对象列表交互改为「两段式单击」：第一次点只选中不跳转，对已选中的行再点才看「结构」，双击直接看「数据」——既不再一点就误跳，也没丢掉单击入口（结构页延迟 220ms 打开，给双击让路，避免双击多开一个标签页）。
- **2026-11-03 · 修复 Ctrl+K 内容匹配失效并补 5 处 `matchPattern`（7 个插件）**：宿主把 `matchPattern` 统一包成 `^(?:…)$` 按**整串**校验，于是「前缀语义」写法全部静默失效——`login-tester` 的 `^https?://` 只有输入恰好是 `http://` 这 7 个字符才命中，粘贴任何真实 URL 都不匹配；`formatter` 的 `code-minify` / `format-sql` 同病（敲 `function` 才命中，粘整段代码不命中）。三条改为 `[\s\S]*$` 收尾，`format-sql` 顺带支持行首 `--` 注释与小写关键字。`unit-converter` 补上收尾，粘贴「5 km to mile」这类带目标单位的文本才命中。另给 `geoip`（IPv4/IPv6 与 `ip:port`）、`qrcode`（URL / `WIFI:` / vCard / `mailto:`，本次一并开 `acceptsInput`，其前端 `plugin:init` 早已支持自动填参并渲染）、`regex-extractor`（`/pattern/flags` 字面量）、`text-encoder`（base64 / data-URI）补上内容正则。`tools/check_plugins.py` 新增三条门禁：正则不可编译、既无 `[\s\S]*` 也不以 `$` 收尾（锚定后必然失效）、声明了 `params.text` 却没开 `acceptsInput`；`tools/scaffold/engine.py` 支持 `match_pattern`，脚手架新建的插件不再天生缺这项能力。
- **2026-11-03 · database 结果区横向滚动条被窗口缩放手柄吃掉（1.9.1）**：查询出宽表后想左右拖动数据，鼠标一移到底部就变成「调整窗口大小」的箭头，滚动条根本点不动。原因是宿主给无边框窗口在最外圈盖了一层 5px 透明的缩放手柄（`.pw-rs`，z-index 高于 iframe），而查询结果区正好是整窗最后一个元素，6px 的横向滚动条整条落在手柄底下。现在把结果区往上收 8px，滚动条整体落在手柄内侧，可以正常拖拽；背景同色，视觉上无变化。同一原因也会让贴右边缘的竖向滚动条被吃掉大半，竖向滚轮可用但拖滑块不行，需要时同样内缩 8px 即可。
- **2026-11-03 · 按钮解锁时序与 URL/JSON 视图修复（disk-shredder 1.0.4 / http-client 1.1.4）**：数据粉碎的「开始粉碎 / 覆写」此前要求「`DELETE` 已输入且预览已返回」，但解锁判断只挂在输入框的 input 事件上，于是必须「点预览 → 再改一次输入框」才亮，表现为按钮要等一会才能点；现收敛为 `syncShredGate` / `syncWipeGate` 统一重算，输入后自动跑预览、返回即解锁，目标或档位变化按签名让旧预览失效。HTTP 客户端此前只在打开已保存请求/历史时解析一次 query，粘贴新 URL 后 Params 不重建、甚至被拼成 `https://a.com/xhttps://b.com/y`；现在地址栏是唯一入口，粘贴完整 URL 整条替换并重建参数，手动输入出 `?a=1` 当场拆行，Ctrl+A 整段替换或清空则清参。结果 JSON 树也重做了缩进栅格（叶子行比同级容器左移 16px、容器间缺逗号、空容器画两行、长字符串把布局撑坏），并补上展开/收起、原始视图语法高亮、Body 面板格式化/压缩。
- **2026-10-29 · 按 MCP 适用性裁剪命令声明（6 个插件 / 31 条命令）**：`plugin_list` 会把 `commands[]` 原样交给模型，于是「模型根本做不到的事」也成了噪音与误调来源。本轮按三条判据收口：① 需要手机/外部设备实时在线或人肉操作（qpm 接收端的配对码、屏幕坐标点击、推文件）；② 模型自己就能算完（Base64 / URL / HTML 编解码、文本哈希、JSON → TS/Go、颜色互转、UUID 与假数据、随机密码）；③ 结果只能渲染在界面上给人看。这些命令不再声明，但**后端实现一行未删**，插件界面里的功能完全照旧。每个插件保留一条面板入口并补齐搜索词（`control-receiver` 收口到只读的 `status`，搜 qpm / 投屏 / 屏幕镜像都可打开；`color-converter` 收口到 `screen-pick`；`text-encoder` / `json-toolbox` 新增同名的面板入口命令），Ctrl+K 仍能搜到。命令总数 196 → 165，`plugin_list` 命令段体积 40.5K → 34.1K 字符。
- **2026-10-29 · 打通「面板入口」与「可执行命令」（13 个插件）**：上一轮盘点发现 13 组命令的 `id` 与后端 `switch` 对不上——`api-bench`、`mock`、`junk-clean`、`browse`、`shred`、`lan-scan`、`net-traffic`、`netdiag` 的 `ping`/`trace`/`lan`/`geo`/`fp`、`pdf-open`、`whois-lookup`、`enum`、`file.browse`、`app-manager`，人点了是开界面，AI 经 `plugin_execute` 调却只会收到 `unknown command`；其中 `app-manager` 与 `net-traffic` 更糟，后端回 `{"ok":true}` 假成功。本轮把这些入口命令显式拦下并返回**能照做的指路**（`命令 shred 只打开粉碎面板；列出磁盘卷请用 volumes，开始粉碎请用 task-start（需传 confirm）`），同时把真正干活的命令登记进 `commands[]`（共 60 条，含异步任务的 `poll`/`stop`），带 `description` 与 `params`。列表参数（`files`/`paths`/`categories`/`routes`）因宿主不支持 `array`，统一声明为 `string`，并在插件侧补了「数组 / 逗号分隔 / JSON 数组文本」三种形式的宽容解析。
- **2026-10-29 · 全仓命令补齐参数声明（80 个插件 / 137 条命令）**：`commands[]` 新增 `description` 与 `params`，让命令面板之外的应用内 AI 客户端知道每条命令认哪些参数——此前 `ExecuteCommand` 收的是任意 JSON，模型只能靠猜键名，猜错就是一次沉默的行为偏差。逐条对着后端/前端代码核过：36 条命令声明了结构化参数（如 `ocr-image` 的 `path`/`data`、`secrets-scanner scan` 的 `path`/`gitHistory`、`control-receiver control.swipe` 的四个坐标与时长），32 条只要一段文本因此只声明 `text`，其余 69 条（打开界面类、以及后端分发根本接不到该 command id 的）如实不声明。顺手清掉 3 条「虚假 `acceptsInput`」（`calcsheet open-calc`、`login-tester test.start`、`git-workbench repo.open`：前端从未接收命令面板文本）。`tools/check_plugins.py` 与 `build.py` 双入口新增 params 子集校验，写歪的声明挡在打包前而不是被宿主静默丢弃。
- **2026-10-23 · 修复删除与筛选的两处静默失败（calcsheet 1.0.9 / database 1.7.6）**：calcsheet「删除稿纸没反应」——确认框裸调宿主注入的 `window.qdConfirm`，未注入时在 async 点击处理器里抛 `ReferenceError` 被吞掉，确认框不弹、稿纸也不删；`delete-sheet` 失败同样被 `.catch(()=>{})` 吞掉，重开后稿纸「又回来了」。现统一兜底到原生 confirm、失败给出可见提示，并在加载时归一夜数据（脏数据缺 `updatedAt`/`dependencies` 会让 `renderAll` 抛 `TypeError` 整块中断，界面停在旧画面），删光稿纸后也不再出现「点哪都没反应」。database 则修复「删掉筛选条件后旧值自己回来」：筛选框此前只在回车时写模型，手动删空文字不会清除条件，去别的列回车时受控 `:value` 会把旧值重新画回输入框——补 `@change` 失焦提交，离开输入框即同步并重查。
- **2026-10-23 · 新增 `plugin-scaffold`（插件脚手架）**：可视化填表生成插件骨架——插件信息、runtime（native / goja / none）、分类、权限、命令一次填完，即产出合规的 `plugin.json` + 前端页面 + 后端样板（native 还会带上 `qdlog.go` 日志脚手架），并可选自动接入图标与索引流水线（`glyphs.py` / `gen_icons.py` / `gen_tables.py` / `gen_site.py`）。CLI（`tools/newplugin.py`）与插件 UI 共用同一份生成引擎 `tools/scaffold/engine.py`，两边产出 100% 一致。
- **2026-10-23 · database 列筛选改为回车提交（1.7.5）**：不再监听输入事件、去掉 450ms 防抖自动过滤——输入过程中不改模型、不触发重渲染，中文输入法（拼音 / 候选词）不会再被打断或丢字；按 Enter 以输入框当前值为准应用筛选，Esc 清空本列。顺带修复上一版筛选「输入 / 回车都没反应」：筛选逻辑调用了 Vue 2 的 `$set`（宿主已是 Vue 3，该方法已移除），三个处理函数都在这行抛 `TypeError`，现改为直接赋值。
- **2026-10-23 · 设计系统对齐（65 个插件批量）**：UI 图标迁移到共享 SVG 图标层（Lucide 描边图标，替代彩色 emoji，opaque origin 下用 mask-image + data URI 内联）；配色/字号收敛到设计令牌；顶栏统一 44px；文档标签栏改下划线式；emoji 图标门禁接入 check_plugins。
- **2026-10-23 · 修复图标渲染为实心方块（24 个插件）**：图标层 `icons.css` 头部注释漏写闭合 `*/`，导致 `/*` 一路吞到下一处 `*/`，`:root` 与全部 `--qi-*` 变量被当作注释丢弃，所有图标（文件夹 / 数据库 / 表 / 按钮图标等）退化为实心方块；已补齐注释闭合，并在 `tools/check_icons.mjs` 增加「注释闭合平衡 + 去注释后 `:root` 仍可见」校验，杜绝同类回归。
- **2026-10-21 · database 标签页右键菜单（参考 VS Code）**：顶部标签栏任意标签上右键即可「关闭 / 关闭其他 / 关闭左侧 / 关闭右侧 / 全部关闭」，一次开很多表和查询标签时不用再挨个点 ×；无可关闭的标签时对应项置灰，菜单靠近窗口边缘自动翻转，Esc 或点击空白处关闭。
- **2026-10-21 · 修复 http-client 打开即报错白屏（`self.boot is not a function`）**：首屏加载入口 `boot` 误写在 `createApp` 顶层 option 上，不会挂到组件实例，`mounted` 的 1.5s 兜底计时器和宿主 `plugin:init` 回调都取不到它；已将 `boot` 挪入 `methods` 并给 `plugin:init` 回调补 `typeof` 防御。
- **2026-10-21 · Ctrl+K 命令直达与死命令清理（database / git-workbench / http-client 等 12 个插件）**：命令面板选中的插件命令此前只会打开插件首页、跳不到对应页面。现在多标签插件的前端接管 `plugin:init` 下发的 `command` 做页面直达（database 连接列表/库表树/执行查询/保存连接、git-workbench 六个标签页、http-client 发送/历史/项目、cron 解释页、密码生成页等）；同时全仓核对 137 条命令声明，移除 10 条前后端均无监听、从面板点了没反应的真死命令（如「测试连接」「解析变量」「查看 WiFi 密码」），其余按「开门命令 / 首页即目标页」分类保留。
- **2026-10-21 · 新增 `net-traffic`（实时流量监控）与 `app-manager`（应用管理）**：流量监控走 `iphlpapi` 每秒采样、自动合并同一网卡的多个 NDIS 绑定行避免重复计数，连接表按进程归集；应用管理枚举三处注册表卸载项（中文名经 Base64 回传避免代码页乱码），MSI 程序白名单内直接唤起、其余给复制命令/打开目录/跳转系统设置。
- **2026-10-20 · 数据回显与持久化修复（http-client / calcsheet / database / control-receiver）**：修复 http-client「数据已在 plugin-data 里却不显示」（首屏目录列表传空项目 ID 只返回空集；以及库文件名字认错导致静默新建空库）、calcsheet「稿纸保存后重新打开是空白」（后端数据返回前就渲染、返回后又不再重渲染）；并为 database、control-receiver 补上「同目录异名库复用」与「配置损坏时回退历史有效配置」，四处均新增启动诊断日志便于定位。
- **2026-10-20 · 统一前端桥接注入（全仓库 77 个插件）**：移除各插件内联桥接脚本副本（共 126 份），改由宿主统一注入（`qdHostCall` / 主题 / 异常上报 / `qdCrypto`）；插件体积减小、消除多份实现漂移，并即时获得主题跟随与 `host.crypto.*` 能力。
- **2026-10-20 · 共享代码单一来源治理**：`qd-theme.css` / `components.css` 收敛为 `templates/` 单一来源，由 `tools/sync_shared.py` 同步、`tools/check_shared.py` 做 CI 漂移门禁。
- **2026-10-19 · 全仓库统一运行期日志**；插件数据统一迁到 `plugin-data`，`database` / `http-client` 连接与超时优化。
- **2026-10-15 · 全仓库主题跟随修复**，并修复启动项管理致命 bug。
- **2026-10-13 · 新增 `control-receiver`**（手机屏幕镜像接收控制端，配套发送端见 [QuestPhoneMirror](https://github.com/parieses/QuestPhoneMirror)）。

---

## 插件分类总览

本仓库共 **82** 个插件，分为 **11** 类。点击分类跳转：

- [开发者日常](#开发者日常)（25）— 数据库 / HTTP / JSON / JWT / Git / 正则 / 插件脚手架 ……
- [开发工具](#开发工具)（2）— 接口压测 / cURL 转代码
- [办公效率](#办公效率)（6）— PDF / 思维导图 / 表格转换 / 单位换算 / 字数 / 人民币大写
- [内容创作](#内容创作)（3）— ASCII 艺术 / 图文卡片 / 视频转 GIF
- [文件工具](#文件工具)（5）— 批量重命名 / EXIF / 图片工坊 / 图床 / 照片库
- [网络工具](#网络工具)（10）— IP 归属地 / 站点审计 / 网络诊断 / 实时流量 / WebSocket / 子域名枚举 ……
- [安全工具](#安全工具)（9）— 泄露查询 / 加密工具箱 / 登录爆破自检 / OTP / 密码库 / 活动痕迹取证
- [系统工具](#系统工具)（6）— 磁盘分析 / 应用管理 / 垃圾清理 / 服务 / 启动项 / 系统信息
- [效率工具](#效率工具)（4）— Hosts / OCR / 端口 / WiFi
- [教育学习](#教育学习)（2）— 背单词卡 / 字帖打印
- [游戏娱乐](#游戏娱乐)（13）— 2048 / 扫雷 / 数独 / 俄罗斯方块 / 五子棋 / 中国象棋 ……

<!--PLUGINS_TABLE_START-->

## 开发者日常（25）

| 插件 | 版本 | 说明 |
|------|------|------|
| [API Mock 服务](./api-mock/) | 1.0.13 | 本地 HTTP 接口 Mock 服务：可视化配置路由规则（方法/路径/状态码/响应体/延迟），一键启动本地服务，实时查看请求日志，联调前端与第三方对接无需真实后端 |
| [Crontab 解释器](./cron-explainer/) | 1.0.12 | 解析 cron 表达式（含义/下次执行/小时分布），并可可视化生成表达式、实时预览下次执行时间 |
| [Emoji 搜索](./emoji-search/) | 1.0.10 | 搜索 Emoji 并一键复制到剪贴板 |
| [Git 工作台](./git-workbench/) | 1.0.12 | Git 仓库一体化工作台：仓库浏览、二分定位 bug 引入提交、三方合并冲突可视化解决、代码演化时间轴、历史改写（改作者/删敏感文件）、仓库体检与知识孤岛识别。 |
| [HTTP 客户端](./http-client/) | 1.1.8 | 轻量 HTTP 请求调试客户端：项目管理请求、目录与文档树、环境变量与 {{var}} 替换、请求历史重放、Postman 集合导入。数据独立存储。 |
| [JSON 工具箱](./json-toolbox/) | 1.2.6 | JSON 编辑器（格式化/折叠/编辑）、JSON → TypeScript / Go、JSON ↔ YAML / TOML / XML 互转 |
| [JWT 解码器](./jwt-decoder/) | 1.0.9 | 解码 JWT Token，查看 Header/Payload，验证过期时间 |
| [Markdown 渲染](./markdown-preview/) | 1.0.9 | 实时渲染 Markdown（GFM：标题/列表/表格/任务列表/引用）+ 代码高亮，一键复制为 HTML |
| [UUID & 假数据生成器](./data-generator/) | 1.1.4 | UUID v4 / v7 生成（批量、可大写）＋ 随机字符串 / 整数 / 字节 ＋ 测试假数据（姓名 / 手机 / 邮箱 / 公司 / 地址 / 身份证(测试) / 日期 / 网址 / 用户名 / 人员），全部在本机生成，不联网、不上传 |
| [二维码工具](./qrcode/) | 1.0.10 | 文本/URL 生成二维码，支持保存 PNG；从图片识别二维码内容 |
| [代码卡片](./code-card/) | 1.0.8 | 把代码渲染成高颜值分享卡片：语法高亮、主题背景、窗口装饰，一键导出 PNG |
| [代码格式化](./formatter/) | 1.0.12 | 通用代码压缩/美化（JS / CSS / HTML 自动检测）与 SQL 格式化合二为一 |
| [代码运行沙箱](./code-runner/) | 1.0.10 | 在浏览器内运行 JS / HTML 片段并实时预览，可选加载 Pyodide 运行 Python。无需安装任何环境。 |
| [包版本速查](./package-check/) | 1.1.10 | 输入包名，并发查询 npm / PyPI / Composer / Go 四个仓库的版本信息；并基于 OSV.dev 查询包版本的已知漏洞（CVE / 安全公告） |
| [对比工具](./compare/) | 1.0.10 | 文件/图片对比（元数据 + 图片预览 + 文本内容差异）与文本块逐行 Diff 合二为一 |
| [打字练习](./type-trainer/) | 1.0.10 | 开发者向打字训练器：英文 / 中文 / 代码 / 导入四种模式，支持导入 TXT 字库，实时统计 WPM 与准确率，本地记录历史与最佳成绩 |
| [插件脚手架](./plugin-scaffold/) | 0.1.5 | 可视化生成 QuickDock 插件骨架：填表即产出 plugin.json / 前端 / 后端样板，并自动接入图标与索引流水线 |
| [数据库客户端](./database/) | 1.11.4 | 轻量数据库连接与查询工具：MySQL / SQLite / Redis 连接管理、SQL 与 Redis 命令执行、库表浏览器（库→表/视图→字段、Redis 键树）、Redis 键类型感知详情与增删改（string/hash/list/set/zset）、TTL 与 DB 管理、结果网格内联行编辑、智能列筛选（运算符/区间/多值/判空，回车或失焦即滤）、勾选批量修改字段（值 / NULL / 表达式）与勾选批量删除（均支持全选匹配筛选的行）；查询工作台（执行历史自动记录与搜索回填、SQL 片段收藏、关闭重开恢复标签页）；结果可导出或复制为 CSV / JSON / Markdown / INSERT / VALUES；EXPLAIN 执行计划（只解释不执行，附全表扫描、索引未命中、额外排序等中文诊断）；表结构可视化设计（字段/索引可编辑、实时生成 ALTER SQL、保存二次确认）；左侧连接列表显示真实连接状态（已连接/未连接），右键可刷新、测试连接、断开连接。数据独立存储。 |
| [文件哈希](./hash-calc/) | 1.0.13 | 计算文件的 MD5/SHA1/SHA256/SHA512 摘要，结果一键复制 |
| [文本工具箱](./text-encoder/) | 1.1.5 | Base64 / URL / HTML 编解码，MD5 / SHA1 / SHA256 / SHA512 哈希与 HMAC 签名，Base64 图片识别预览，2/8/10/16 进制互转与字节单位换算 |
| [时间转换](./time-converter/) | 1.0.9 | Unix 时间戳 / ISO 8601 / 中文日期 / 相对时间互转，支持任意时区偏移输出 |
| [正则提取工具](./regex-extractor/) | 1.0.13 | 正则提取与替换：匹配高亮、分组捕获、反向引用替换（$1/$2）、一键复制结果 |
| [计算稿纸](./calcsheet/) | 1.0.15 | 兼具草稿纸自由度与电子表格智能的多行计算工具，支持行号引用、变量定义、函数计算 |
| [邮箱足迹查询](./mail-check/) | 1.0.11 | 邮箱足迹与有效性检查：全量 123 站探测（参考 holehe 适配，Gravatar/GitHub/ProtonMail/Spotify 等已校准，其余逐步补），语法 / MX / SMTP 有效性验证 |
| [颜色工具](./color-converter/) | 1.1.6 | 颜色格式互转（HEX / RGB / HSL）+ 内置拾色器，支持常见英文色名识别 |

## 开发工具（2）

| 插件 | 版本 | 说明 |
|------|------|------|
| [cURL 转代码](./curl-converter/) | 1.0.8 | 把 curl 命令解析成 Python / Go / JavaScript / PHP 请求代码，也支持把 fetch、requests 代码反向转回 curl |
| [接口压测](./api-loadtest/) | 1.0.10 | 功能丰富的 HTTP 接口压测工具：支持并发/时长双模式、自定义 Header 与 Body、实时 QPS 与延迟分布(p50/p90/p95/p99)、状态码分布、错误率统计与结果一键导出 |

## 办公效率（6）

| 插件 | 版本 | 说明 |
|------|------|------|
| [MD 表格转换器](./md-table-converter/) | 1.0.9 | Markdown 表格与 CSV / JSON / HTML 四种格式互转，自动识别输入格式，写文档、导数据的顺手小工具 |
| [PDF 工具箱](./pdf-toolkit/) | 1.0.13 | PDF 处理工具箱：合并/拆分/压缩/加水印/提取图片，无需安装 Adobe Acrobat |
| [人民币大写](./rmb-upper/) | 1.0.8 | 数字金额转中文大写（壹贰叁…），财务报销、开票、合同的刚需小工具 |
| [单位换算器](./unit-converter/) | 1.0.9 | 长度 / 面积 / 体积 / 重量 / 温度 / 速度 / 数据存储 / 时间 / 压力 / 能量 / 功率 / 角度 共 12 类单位实时互转，输入一个值即列出该类别全部换算结果 |
| [字数统计](./word-count/) | 1.0.7 | 实时统计文本的字数、词数、行数、段落数、字节数与阅读时长，支持中英文混合。 |
| [思维导图](./mindmap/) | 1.0.8 | 把 Markdown 大纲 / 缩进列表实时渲染成思维导图，自动分层配色、可点击折叠分支、支持缩放与导出 PNG / SVG |

## 内容创作（3）

| 插件 | 版本 | 说明 |
|------|------|------|
| [ASCII 艺术](./ascii-art/) | 1.0.10 | 图片转字符画（亮度映射到字符集），或输入文字生成 ASCII 艺术字（figlet 风格）。 |
| [图文卡片](./md2card/) | 1.4.10 | Markdown 与纯文字一键变身高颜值图文卡片：双模式、9 种文字模板、28 套主题、自定义背景图、尺寸预设、字体/圆角/阴影/留白可调、水印、二维码、自定义主题，自动分页、实时预览，导出长图 / PNG / HTML，复制图片，支持宿主打印通道。 |
| [视频转 GIF](./video-to-gif/) | 1.0.9 | 浏览器内把视频片段转换为 GIF 动图，基于 ffmpeg.wasm，可调起止时间、尺寸与帧率，数据不出本机。 |

## 文件工具（5）

| 插件 | 版本 | 说明 |
|------|------|------|
| [EXIF 查看](./exif-viewer/) | 1.0.10 | 选择图片（JPEG/PNG）查看拍摄时间、相机/镜头、参数与 GPS 经纬度等 EXIF 信息 |
| [图床上传](./image-uploader/) | 1.0.8 | 选择本地图片，读取后通过宿主网络能力上传到图床（freeimage.host / imgbb），返回可访问的图片链接，链接可一键复制。不上传任何其它文件。 |
| [图片工坊](./image-studio/) | 1.0.9 | 仿 Squoosh 实时对比：左右预览对比，质量滑块、缩放(锁定比例/百分比/预设)、旋转/翻转、亮度/对比度/饱和度调整，实时预览文件大小与压缩率 |
| [批量重命名](./batch-rename/) | 1.0.7 | 选择一个文件夹，按前缀/后缀/查找替换/正则/序号/扩展名/大小写规则预览并重命名文件，全部通过宿主文件系统能力执行，不离开本机 |
| [照片库浏览](./photo-library/) | 1.4.11 | 选择本地文件夹，网格缩略图浏览照片，按日期/文件夹筛选，点击查看 EXIF 拍摄信息与参数 |

## 网络工具（10）

| 插件 | 版本 | 说明 |
|------|------|------|
| [IP 归属地](./geoip/) | 1.0.10 | 查询 IP 的地理位置、运营商、时区与坐标，支持指定 IP 或查询本机公网 IP。 |
| [WebSocket 测试](./ws-tester/) | 1.0.10 | 连接 ws/wss 服务，发送消息并实时查看返回的帧，支持多连接与历史 |
| [qpm接收端](./control-receiver/) | 1.4.3 | 手机屏幕镜像接收端 + 控制端：连 QuestPhoneMirror 发送端实时显示画面，鼠标点击/拖拽反向操控真机；新版手机端走 WebRTC 视频轨硬解，旧版 TCP 裸流通路同时保留；支持加密通道、剪贴板双向同步、文件上传手机与投屏统计（配套手机端见 https://github.com/parieses/QuestPhoneMirror） |
| [子域名枚举](./subdomain-enum/) | 1.0.10 | 被动收集域名子域名（证书透明日志 CertSpotter / crt.sh + HackerTarget + urlscan + rapiddns + AlienVault OTX），可选并发解析 A 记录筛选存活 |
| [实时流量监控](./net-traffic/) | 1.2.5 | 每秒采样的本机流量监控：实时上下行速率与 5 分钟曲线、按网卡拆分、会话累计与峰值，以及按程序聚合的上传/下载速率与累计（TCP 精确字节计量，需管理员权限）；可切换到逐条连接视图查看进程、地址、状态与每条 TCP 连接的速率。 |
| [局域网设备扫描](./lan-scanner/) | 1.0.6 | 扫描你所在局域网里的在线设备：自动识别网段，并发探测存活、主机名、MAC 与厂商、开放端口，用于查陌生设备和找 NAS / 打印机地址。只读，只扫你自己的网段 |
| [目录探测](./dir-buster/) | 1.0.8 | 对指定目标 URL 用内置常见路径字典进行轻量探测（自用）：并发受限、可配扩展名，采用异步会话模型实时返回命中的非 404 路径。仅探测你授权的目标，内置字典、不递归 |
| [站点审计箱](./site-audit/) | 1.0.13 | 将 WHOIS 查询、SSL 证书检查、DNS 查询、DNS 传播检查、HTTP 状态码速查、HTTP 安全头审计六个站点工具合并为单一插件，按需切换标签页，共享一个原生子进程 |
| [网络诊断箱](./netdiag/) | 1.0.10 | 将 Ping 监视、路由追踪、局域网扫描、IP 归属地、端口指纹五个网络工具合并为单一插件，按需切换标签页，共享一个原生子进程 |
| [网速测试](./speed-test/) | 1.0.8 | 测量网络下载速率与延迟：流式下载测速（支持自定义测速节点 URL），实时显示速率与进度，采用异步会话模型规避宿主执行超时 |

## 安全工具（8）

| 插件 | 版本 | 说明 |
|------|------|------|
| [OTP 验证器](./otp/) | 1.0.8 | 本地 TOTP 两步验证码生成器（兼容 Google Authenticator），密钥仅存本机，离线可用。 |
| [密码与加密工具箱](./crypto-toolbox/) | 1.1.4 | 随机密码 / 口令生成（字符集可配、熵值与强度评估）＋ AES-GCM / AES-CBC 加解密 ＋ RSA-OAEP 密钥对与加解密 ＋ PBKDF2 密钥派生，全部在本机完成，不联网、不上传 |
| [敏感信息扫描](./secrets-scanner/) | 0.1.5 | 扫描项目目录，找出意外硬编码的密钥、私钥、token、密码字段与身份证号等敏感信息，防止它们被提交进仓库或泄露 |
| [数据粉碎](./disk-shredder/) | 1.0.8 | 彻底删除敏感文件，让数据无法被恢复：多次覆写文件内容后重命名并删除；另可覆写磁盘空闲空间，清理此前已删除文件留下的数据残片 |
| [服务器自查](./server-audit/) | 1.1.3 | 对你自己的服务器做只读暴露面体检：常用端口表扫描（可扩到 65535）、服务指纹与 TLS 证书解析、敏感路径只读 GET/HEAD 探测、未授权访问与匿名口令单次校验；自动保存基线，修复后重跑给出「已拦截 / 仍暴露 / 新增」对比，也可对基线风险点单次只读复验。只做 connect 扫描与 GET/HEAD，不利用、不爆破、不下载数据。 |
| [泄露查询](./breach-check/) | 1.0.9 | 基于 Have I Been Pwned 检查密码是否出现在泄露库中（k-匿名，密码不出本机）；邮箱泄露需自备 API Key。 |
| [电脑活动痕迹](./activity-timeline/) | 1.1.4 | 按日期段还原电脑使用痕迹：登录解锁、软件启动、U 盘接入、文件打开、删除与系统变更 |
| [登录爆破测试器](./login-tester/) | 1.0.11 | 对自身网站登录接口进行密码库撞库/爆破安全自检，支持并发、限速与锁定检测。仅用于你拥有或已授权的站点。 |

## 系统工具（6）

| 插件 | 版本 | 说明 |
|------|------|------|
| [Windows 垃圾清理](./junk-cleaner/) | 1.0.11 | 扫描并清理系统垃圾文件：临时文件/更新缓存/缩略图缓存/预读取/崩溃转储等，安全只读扫描+确认后删除 |
| [启动项管理](./startup-manager/) | 1.0.8 | 查看并启停本机开机启动项，覆盖注册表 Run 键与「启动」文件夹中的快捷方式。 |
| [应用管理](./app-manager/) | 1.0.8 | 本机已安装应用一览：名称 / 版本 / 发布者 / 占用体积 / 安装日期 / 安装范围（所有用户 / 当前用户 / 32 位），支持搜索与按体积、安装日期排序。MSI 程序可直接唤起卸载，自带卸载器的程序提供命令复制、安装目录直达与系统卸载页入口。 |
| [服务管理](./service-manager/) | 1.0.8 | 查看本机 Windows 服务列表，按名称筛选，并启动 / 停止 / 重启服务。 |
| [磁盘分析器](./disk-analyzer/) | 1.0.12 | 可视化磁盘空间占用分析工具，类似 SpaceSniffer，支持树图展示目录结构 |
| [系统信息](./system-info/) | 1.0.8 | neofetch 式一键采集本机操作系统、CPU、内存、显卡、磁盘与运行时长等信息。 |

## 效率工具（2）

| 插件 | 版本 | 说明 |
|------|------|------|
| [Hosts 管理器](./hosts-manager/) | 1.0.14 | 管理系统 hosts 文件条目：一键启用/禁用、新增、行内编辑 IP 与主机名、删除 |
| [WiFi 管理器](./wifi-manager/) | 1.0.10 | 查看网络列表、WiFi 密码、连接状态 |

## 教育学习（2）

| 插件 | 版本 | 说明 |
|------|------|------|
| [字帖打印](./hanzi-copybook/) | 1.0.13 | 汉字描红字帖生成器：支持任意汉字定制、拼音与笔顺显示、田字格/米字格排版，面向小学生规范书写与笔顺习惯养成，一键导出/打印 |
| [背单词卡](./flashcards/) | 1.0.12 | 本地单词闪卡与间隔重复记忆（SM-2 算法），内置常用词库，支持自定义词单导入。 |

## 游戏娱乐（13）

| 插件 | 版本 | 说明 |
|------|------|------|
| [2048](./game-2048/) | 1.0.8 | 经典数字合并：方向键 / WASD 滑动，相同数字相撞合成翻倍，冲击 2048。本地记录最佳分数。 |
| [中国象棋](./xiangqi/) | 1.0.9 | 单机中国象棋，完整走子与吃子规则，含基于局面评估的简易 AI 对手。 |
| [五子棋](./game-gomoku/) | 1.0.7 | 经典五子棋（Gomoku）：15×15 棋盘，五子连珠即胜。内置模式评分人机（攻防合一 + 威胁优先），先手为先。 |
| [人生重开模拟器](./game-liferestart/) | 1.0.6 | 选定天赋、分配初始属性，重开一段随机人生，看遍悲欢离合。不满意就再来一次。 |
| [代码贪吃蛇](./game-code-snake/) | 1.1.8 | 代码主题贪吃蛇：在「编辑器」里操控蛇吞掉散落的代码片段，每吃一个解锁一条开发小贴士（JS / PHP / Go / SQL 等）。本地记录分数与收集数。 |
| [俄罗斯方块](./game-tetris/) | 1.0.8 | 经典俄罗斯方块：7 种方块、旋转、消行、等级加速。方向键 / X 旋转，空格硬降。本地记录最高分。 |
| [小黑屋](./game-adarkroom/) | 1.1.7 | 极简文字冒险：添柴升温、建造设施、外出探索，还会偶遇流浪商人做交易，在黑暗中一步步壮大村落。点击即可推进。 |
| [扫清黑洞](./game-proxx/) | 1.0.8 | 真·六边形扫雷：每格最多 6 个邻居，数字提示周围黑洞数量，别踩中。 |
| [扫雷](./minesweeper/) | 1.0.8 | 复刻 Windows 原生扫雷：经典灰色立体棋盘、笑脸重置、LED 雷数/计时器，支持初级/中级/高级与自定义 |
| [数独](./game-sudoku/) | 1.0.9 | 数独：随机生成题目 + 唯一解校验，简单/中等/困难/专家四档难度。笔记、提示、冲突高亮，计时与最佳成绩。 |
| [终端 Roguelike](./game-roguelike/) | 1.0.7 | 纯键盘 ASCII 地牢探险：撞向怪物即攻击，拾取药水武器护甲，逐层下探，斩杀第 6 层的巨龙。永久死亡，比拼最深层数。 |
| [贪吃蛇](./game-snake/) | 1.1.8 | 经典贪吃蛇：方向键 / WASD 控制，吃食物变长，撞墙或咬到自己即结束。本地记录最高分与最长长度。 |
| [黑白棋](./game-reversi/) | 1.0.7 | 经典黑白棋（Othello / Reversi）：8×8 棋盘，夹住对方棋子即翻转。内置 minimax + α-β 剪枝人机，难度可调。 |

<!--PLUGINS_TABLE_END-->

---

## 安装方法

QuickDock「插件管理」页：

1. **在线市场一键安装（推荐）**：切到「在线市场」标签，自动拉取本仓库发布的插件列表，点「安装」即可，无需手动下载；已装插件显示「升级」按钮（仅允许升级或同版本重装，拒绝降级）。
2. **从文件安装**：点「从文件安装」选择 **Windows 安装包 zip**（Release 资产）；
3. **拖拽安装**：直接把 zip 拖进插件管理页。

安装即生效、无需重启；升级覆盖安装自动备份旧版本，失败自动回滚。
在线市场的插件数据来自本仓库 GitHub Pages 的 [`index.json`](https://parieses.github.io/quickdock-plugins/index.json)；zip 下载见 [Releases](https://github.com/parieses/quickdock-plugins/releases) 或[插件中心主页](https://parieses.github.io/quickdock-plugins/)。

## 在线市场（应用内一键安装）

QuickDock 内置「在线市场」标签页，让用户免下载直接安装/升级本仓库的插件。工作原理：

1. 主程序访问 `https://parieses.github.io/quickdock-plugins/index.json`（本仓库 GitHub Pages 自动部署的机器可读索引）。
2. 索引由 `gen_site.py` 在每次 push 到 `main` 时自动生成，`pages.yml` 负责部署 `site/` 目录到 GitHub Pages。
3. 每个插件的 `downloads.windows` 指向 `https://github.com/parieses/quickdock-plugins/releases/latest/download/<id-小写横线>-windows.zip`，即 `build-plugins.yml` 自动打包并发布到 `latest` Release 的 zip 资产（如 `io-github-parieses-disk-analyzer-windows.zip`）。
4. **安装校验**：仅允许**新安装**与**升级**；**同版本重装**放行；**降级**拒绝（防止回退到更旧版本）。

> 因此发布一个新插件或新版本，只需推送代码：CI 会自动打包 zip 到 `latest` Release、并重新生成部署 `index.json`，应用内市场随即可见。

## 快速开始

```bash
# 打包（输出到根目录 dist/，按平台区分 zip）
python build.py disk-analyzer            # 默认按 plugin.json 的 platforms 字段逐一打包
python build.py disk-analyzer --platform windows   # 仅打指定平台（须在插件 platforms 内）
python build.py disk-analyzer --platform all       # 全平台（windows/darwin/linux，取与 platforms 交集）
python build.py disk-analyzer --skip-build         # 跳过编译仅打包

# 生成插件中心主页 + 市场索引（扫描各插件 plugin.json）
#   site/index.html -> GitHub Pages 主页
#   site/index.json -> 机器可读市场索引，QuickDock 应用内"在线市场"拉取
python gen_site.py

# 重新生成 README / 开发文档里的插件表格（扫描各插件 plugin.json）
python gen_tables.py

# 新建插件：脚手架生成 plugin.json / 前端 / 后端样板（与插件内「插件脚手架」共用同一引擎）
python tools/newplugin.py --interactive                  # 交互式逐项填写
python tools/newplugin.py --dir my-plugin --name-zh "我的插件" \
       --runtime none --category 效率工具 --integrate    # --integrate 自动接入图标与索引流水线
```

## 目录结构

```
quickdock-plugins/
├── build.py            # 插件打包工具（默认 Windows，支持交叉编译）
├── gen_site.py         # 插件中心主页生成器
├── gen_tables.py       # README / 开发文档插件表格生成器
├── glyphs.py           # 插件图标字形单一来源（改完跑 gen_icons.py --gen）
├── gen_icons.py        # 由 glyphs.py 生成各插件 icon.svg / icon.light.svg
├── dist/               # 打包产物（windows zip，gitignore 不入库）
├── site/index.html     # GitHub Pages 主页（自动生成）
├── site/index.json     # 机器可读市场索引（自动生成，应用内在线市场拉取）
├── disk-analyzer/      # 示例插件（native Go + 前端页面）
├── plugin-scaffold/    # 插件脚手架（runtime=none，可视化调用 tools/newplugin.py）
├── tools/              # 共享代码同步 / 检查 / 插件静态审计
│   ├── newplugin.py    #   新插件脚手架 CLI（与插件内「插件脚手架」共用同一引擎）
│   └── scaffold/       #   脚手架生成引擎（generate_plugin，单一逻辑来源）
├── templates/          # 共享前端样式单一来源（qd-theme.css / components.css）
└── .github/workflows/
    ├── build-plugins.yml   # push 自动打包（diff 变更插件 → windows）
    └── pages.yml           # push 自动部署插件主页
```

---

# 插件开发规范

> 插件开发的完整格式说明与开发文档（含 Host Methods、文件/目录选择、调试部署陷阱、桥接协议细节等）见 [plugin-dev-guide.md](./plugin-dev-guide.md)。

## 单个插件的目录结构

一个插件一个子目录，约定：

```
<插件目录>/
├── plugin.json          # 插件清单（必填，文件名固定）
├── frontend/            # 前端页面（frontend.enabled=true 时必填）
│   └── index.html       # 单页应用（entry 指定）
├── icon.svg             # 图标（manifest icon 字段引用，主页/插件管理用）
├── *.go + go.mod        # native 插件 Go 源码（runtime=native）
└── README.md            # 插件说明（可选）
```

## 三种 runtime

| runtime | 说明 | 适用 |
|---------|------|------|
| `native` | 独立子进程二进制（Go 等），经 **stdin/stdout JSON-RPC** 通信 | 需要系统能力/性能（文件系统、网络、进程） |
| `goja` | 内嵌 JS 沙箱执行 `entry` 指定的 js 文件 | 纯逻辑工具（格式化/转换/计算） |
| `none` | 无后端，仅前端页面 | 纯 UI 类插件 |

## 命令参数声明（params）

命令除了「叫什么」，还要说清「认哪些参数」。`commands[]` 上可选两个字段，供命令面板与应用内 AI 客户端把参数填对：

```json
{
  "id": "scan",
  "title": "端口扫描",
  "description": "扫描目标主机的端口开放情况，支持单 IP 与网段",
  "params": {
    "type": "object",
    "properties": {
      "target": { "type": "string", "description": "目标 IP 或网段，如 192.168.1.0/24" },
      "fast":   { "type": "boolean", "description": "只探活不识别服务，默认 false", "default": false }
    },
    "required": ["target"]
  }
}
```

- **`description`**：一句话说清这条命令做什么、什么时候该用（中文，60 字内）。宿主 `plugin_list` 会把它和 `params` 一起交给模型——写得含糊，模型就会选错命令。
- **`params`**：`input` 对象的形状（键名 + 类型 + 说明）。宿主不引 JSON Schema 库，只认下面这个子集，多写的关键字会被**静默忽略**（插件照样装得上，但模型看不到那部分）。

**允许的子集**（只有这些）：

| 位置 | 允许 |
|------|------|
| 顶层 | `{"type": "object", "properties": {...}}`，`properties` 不能为空；可选 `required`（字符串数组） |
| 每个属性 | `type`（`string` / `number` / `integer` / `boolean`）、`description`（**必填**）、`default`、`enum`（字符串数组） |
| 禁止 | 嵌套 `object` / `array` 属性，以及 `oneOf` / `anyOf` / `allOf` / `$ref` / `additionalProperties` |

真要列表参数就用 `string`（逗号分隔）或 `string`（JSON 文本），在 `description` 里写清格式。`required` 只放「不给就没法工作」的键，能给默认值的一律用 `default`。

**`acceptsInput` 与 `params` 的分工**：

- `acceptsInput` 只管一件事——命令面板是否把输入框里的文本作为 `text` 带进来。
- `params` 描述完整的 `input` 对象。命令支持 `text` 就要在 `properties` 里声明 `text`（`type: string`），不能只在 `acceptsInput` 里暗示。
- 两者并存不得矛盾：声明了 `params` 不代表自动开启 `acceptsInput`，反之亦然。
- `runtime: none` 的插件没有后端，宿主只能经 `plugin:init` 把纯文本交给前端（`plugin_open` 的注入通道就是 `{text, command}`），因此**只允许声明 `text`**。

**红线：声明了但代码不读 = 让 AI 调用必然失败。** `params` 里的每个键，后端或前端必须真的读取并使用；不传这些键时必须保持今天的行为（用 `default` 或沿用原有缺省路径），否则旧的调用方（命令面板、热键、只传文本的 MCP 调用）会被悄悄改掉行为。代码里不读的键宁可不声明，也不要写一份好看的假 schema。类型上要宽容——模型可能把 `port`（`integer`）写成 `"80"`，插件该转就转，别直接失败。

校验是双入口的：`tools/check_plugins.py` 逐条报 **error**（退出码 1），`build.py` 打包前做同样的最小校验——两处都不能少，只拦一处等于另一条路上裸奔。

### 面板入口命令 vs 可执行命令

`commands[]` 里的命令同时被两条**互不相通**的链路使用，写命令前必须先想清这条属于哪一类：

| 谁在用 | 走什么 | 是否经过后端分发 |
|---|---|---|
| 人点命令面板 | 宿主开窗 + `plugin:init{text, command}` | **不经过** |
| AI / MCP 调 `plugin_execute` | `ExecuteCommand` → `plugin.execute` → 后端 `switch cmd` | 经过 |

面板入口命令（`api-bench`、`mock`、`junk-clean`、`browse` 这类）在后端往往没有对应 `case`，AI 一调就落到 `default`，返回 `unknown command`——或更糟：后端写了个善意分支回 `{"ok":true}`，AI 把它当成功。

约定：

- **面板入口命令必须显式拦下**，返回一句能照做的指路，不要落到 `default`，更不要返回 `ok` 假成功：
  ```go
  case "shred":
      respondError(id, -32602,
          "命令 shred 只打开粉碎面板（不执行粉碎）；列出磁盘卷请用 volumes，开始粉碎请用 task-start（需传 confirm）")
  ```
- **真正干活的命令要单独登记进 `commands[]`**（带 `description` 与 `params`），并在 `description` 里写清它是动作而非入口。`plugin_execute` 的输入只有 `params` 一条说明渠道，AI 没有别的办法知道 `bench-start` 存在。
- **异步任务**（`start` 立即返回 + `poll` 轮询）要把 `poll` / `stop` 一并登记，否则调用方拿到 sessionId 也无从收尾。
- **列表参数只能是 `string`**（宿主 `params` 不支持 `array`）。对应处理函数要同时接受数组与逗号分隔/JSON 数组文本，别只在 schema 上写 `string` 而代码只认 `[]interface{}`：
  ```go
  paths := strList(input["files"])   // 数组、逗号分隔、JSON 数组文本都吃
  ```

## 前端桥接（要点）

页面运行在 sandbox iframe 中（无 `allow-same-origin`），与宿主全部通过 `postMessage`。宿主会**自动注入桥接脚本**，页面可直接调用全局 API：

- `window.qdHostCall(method, params?)` → 调用任意宿主 Host 方法（受 `permissions` 管控）
- `window.qdHttp(opts)` → HTTP 便捷封装，走宿主代发绕过 iframe CORS
- `window.qdPickFile / qdPickFolder / qdReadFile` → 原生文件选择/读取（**不要用 `<input type=file>`**）
- `window.qdPrint({html})` → 系统打印（**不要直接 `window.print()`**，沙箱里只会打印出整个应用外壳）

## 打包与校验规则

`build.py` 打出的 zip 必须满足安装器校验（`internal/plugin/installer.go`）：

- **`plugin.json` 必须位于 zip 根部**（build.py 强制写入根）
- 解压总大小 ≤ 100 MB、单文件 ≤ 50 MB
- 文件名不允许 `..` 路径穿越（自动防护）
- `id/name/version/backend.runtime` 为必填；native 必须给 `entry`；runtime 仅支持 `native/goja/none`
- `commands[].params` 必须是受限 JSON Schema 子集（见「命令参数声明（params）」），`build.py` 打包前拦截
- native 二进制按平台命名：Windows `<entry>.exe`，darwin/linux `<entry>`（宿主 CreateProcess 自动补 `.exe`，unix 直接执行）
- 打包自动排除：`.go`/`go.mod`/`go.sum`/`build.py`/`*.zip`（防自递归）/`git/`/`.build/`；只保留当前平台的入口二进制

## 发布流程

1. 改 `plugin.json` 的 `version`（并相应更新代码）。
2. `git add . && git commit && git push`
3. 推送后 **CI 自动完成发布**，无需手工操作：
   - `build-plugins.yml`：diff 出本次变更的插件目录 → `build.py` 按各插件 `plugin.json` 的 `platforms` 字段逐一打包 → 发布到名为 `latest` 的 GitHub Release。
   - `pages.yml`：运行 `gen_site.py` 重新生成 `site/index.html` + `site/index.json` → 部署到 GitHub Pages。
4. 应用内「在线市场」与插件中心主页会随之更新（GitHub Pages 有缓存，通常几十秒到几分钟内生效）。

> **当前发布策略（2026-09-23 起）：仅发布 Windows 安装包**。仓库内全部插件的 `platforms` 均已收敛为 `["windows"]`，CI 不再产出 darwin/linux 资产。`--platform darwin` 会被 `build.py` 拒绝（不在声明内）。恢复某插件多平台：把该插件 `platforms` 改回并推送即可。

## 开发约定

- 插件 ID 域名反写 `io.github.<账号>.<插件名>`，一个插件一个子目录
- 新插件一律用脚手架生成（`python tools/newplugin.py` 或应用内「插件脚手架」），不要手写样板：生成即带合规清单、日志脚手架与图标占位，`--integrate` 还会接好 `glyphs.py` / `gen_icons.py` / `gen_tables.py` / `gen_site.py`
- native 命令名用 **kebab-case**（manifest 声明与分发统一），兼容点号写法
- 长任务（>2s）务必后台执行 + 立即返回 + 轮询，避开宿主 30s RPC 超时
- 调试输出写 stderr，绝不污染 stdout 协议
- 新版插件包名保持 `<id转-小写>-<platform>.zip`，覆盖安装即升级

更多实现细节参考 [QuickDock 主仓库](https://github.com/parieses/quickdock)（`internal/plugin/` 目录为协议实现）。

---

## 许可证

本项目插件以 **MIT 许可证** 开源，详见 [LICENSE](./LICENSE)。
