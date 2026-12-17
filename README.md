# Endfield Gacha App // 终末地寻访记录终端

[![Go Version](https://img.shields.io/badge/Go-%3E%3D1.27-00ADD8.svg)](https://go.dev) ![Wails](https://img.shields.io/badge/Wails-%3E%3D2.16-C70039.svg) [![Frontend](https://img.shields.io/badge/Frontend-Vue%203%20%2B%20TypeScript-42B883.svg)](https://vuejs.org/) [![Node](https://img.shields.io/badge/Node-%3E%3D24-green.svg)](LICENSE) [![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE) ![Release](https://img.shields.io/github/v/release/RoLingG/endfield-gacha-app?style=flat&color=orange) ![Last Commit](https://img.shields.io/github/last-commit/RoLingG/endfield-gacha-app?style=flat&color=purple)

一个极简、安全且具有沉浸式**终末地 (Endfield) 工业风格**的官服/B服抽卡记录分析工具。
基于 Wails v2 + Vue 3 构建，无需上传数据，完全本地处理数据，提供良好的数据可视化与素材展示体验。

![启动主页 - 双栏终端控制台](assets/preview_01_home.png)

![Web Token 凭证接入](assets/preview_02_token.png)

![数据同步与素材加载](assets/preview_03_loading.png)

![单池概览与卡池 Banner 卡片](assets/preview_04_pool_overview.png)

![全部寻访汇总与记录明细](assets/preview_05_all_summary.png)

![单池统计分析与池子剖面](assets/preview_06_pool_stats.png)

![全局抽数分布与月度趋势](assets/preview_07_global_stats.png)

## ✨ 特性 (Features)

### 📡 多维终端支持 (Multi-Server Support)

- **双服兼容**: 完美支持 **官服** 与 **B服** 账号。
- **数据隔离**: 不同服务器的数据独立存储（如 `official_char...` / `bilibili_char...`），互不干扰，支持同一客户端管理多个账号记录。
- **复刻池适配**: 支持官方「重构寻访 / 重构申领」复刻卡池，同名多期自动按 `poolVersion` 独立分组统计，水位互不干扰。

### 📊 核心数据分析 (Core Analytics)

- **多模式启动**:
  - **[ MODE A ] Web Token 同步**:
    - **支持内置登录窗口**: 直接在软件内唤起官方登录页，安全快捷获取 Token。
    - **支持手动短 Token**: 兼容从浏览器开发者工具手动获取的 Token。
    - *注意：**[ MODE A ]** 支持通过 UID 区分同设备内的多个账号。*
  - **[ MODE B ] 离线回溯 / 继续上次存档**: 无需启动游戏，直接读取本地历史存档 (`userdata`)；自动记忆上次查看的存档（仅记录 UID 与区服，不落盘任何凭据），多账号时以弹性分舱卡片一键直达上次存档或展开切换全部本地存档。
  - **[ MODE C ] 临时导入 Json 文件**: 导入 Json 文件读取数据。
    - *注意：**[ MODE C ]** 仅支持本软件同步下来的 Json 文件，导入其他软件的 Json 文件可能会出错。*
- **可视化仪表盘**:
  - 内环 HUD 风格动态环形图展示 4/5/6 星稀有度分布，配套官方货币图标统计（**嵌晶玉 / 衍质原石 / 武库配额**）。
  - 卡池专属 Banner 头图卡片，展示高清横幅、UP 6★ 头像/武器图标及卡池类型标签；基础寻访与启程寻访内置共享 Banner 与寻访凭证图标。
  - 现代化 5 列寻访记录明细列表，支持星级快捷分段胶囊（全部 / 6★ / 5★ / 4★）、搜索、命中计数与一键重置、点击仪表盘 6★ 头像标签联动筛选及纯 CSS 无抖动翻页，完整识别 4 类卡池特殊赠礼记录（**寻访情报书 / 概率提升干员信物 / 补充武库箱 / 赠送武器**）并匹配专属图标。
  - 支持终末地特殊的保底机制（80 抽保底 / 120、240 井 / 60 抽情报书 / 重构寻访加急招募）进度追踪。

> [!NOTE]
>
> ⚠️ 原先通过解析 **HGWebview.log** 获取 Token 的在线同步方式，因官方调整日志显示规范已永久移除，请使用上述 **[ MODE A ]** 方式。

### 📈 统计分析 (Statistics)

- **多维度统计**: 抽数分布、月度趋势、累计出货曲线（角色池区分限定/复刻双链，武器池按申领次数统计，支持节点磁吸交互）、池子剖面、稀有度成分五张图表，角色池与武器池分别统计。
- **欧非评定**: 按出货速度与 UP 命中率双维度评定欧非等级，并与理论期望对比。
- **UP 命中记录表**: 汇总各 UP 池的抽数 / 6★ / 出货率 / 均水位 / 歪率 / 最深记录，支持表头排序与极值着色。
- **口径透明**: 所有统计均排除免费抽与不参与继承的池（基础寻访 / 启程寻访），图表附规则说明。

### 🖼️ 自动化素材与轻量缓存 (Automated Metadata System)

- **轻量化安装包**: 可执行文件仅内嵌轻量化 JSON 索引、通用赠礼官图及基础/启程寻访共享素材，不塞入海量图片，体积可控且核心图标 100% 离线可用。
- **Loading 自动增量同步**: 首次载入存档时在 Loading 阶段自动并发拉取缺失的高清干员头像、武器图标与卡池 Banner 至本地 `userdata/metadata/` 持久缓存；后续启动无更新时毫秒级跳过。
- **多源高可用容灾**: 运行时按 `ArkMetaData (Gitee)` → `ArkMetaData (GitHub)` → `EndField App 自建镜像 (jsDelivr / GitHub Raw)` 顺序自动回退；新池首日（Day-0）自动使用鹰角官方接口 Banner 兜底；离线时不阻塞进入主界面，联网后可随时点击顶栏 **`[ SYNC_META ]`** 手动补全。

### 💾 本地化与隐私 (Local & Privacy)

- **数据落盘**: 所有抽卡记录自动保存为本地 JSON 文件，不经过任何第三方服务器；登录凭证仅驻留内存，绝不写入磁盘。
- **原子备份**: 数据会先写入临时文件，意外出错能够保留 `.bak` 备份文件，随时回退到旧版有效记录。
- **原地切换与 `.zip` 一键备份/恢复 (`[ ARCHIVES ]`)**: 顶栏 **`[ ARCHIVES ]`** 全局常驻（仅同步抓取中隐藏），可原地切换本地不同 UID / 区服存档，也支持在弹窗内一键将全部有效账号记录与 `poolConfig` 打包为 `.zip`（自动排除 `metadata` 图片缓存与 `logs`）；换机或重装时可在启动页直接恢复 `.zip`，内置路径穿越、体积与 JSON 安全预检，对本地已存在的 UID 提供「仅补全缺失 / 覆盖已有并恢复」选择。
- **一键管理**: 内置 **`[ DATA_FOLDER ]`** 指令，快速打开数据存储目录进行备份或管理。
- **智能归档**:
  - 自动识别并复用已存在的 UID 目录，避免数据碎片化。
  - 新账号首次同步时，自动创建带 **高可读性时间戳** 的专属目录（如 `uid_2023-10-27_14-30`）。

### 📥 数据导出与分享 (Export & Share)

- **高清 PNG 分享图 (`[ SHARE_PNG ]`)**: 本地 Canvas 渲染高清寻访战绩长图，支持**单池 / 全部汇总**范围切换、**UID 脱敏 / 完整 / 隐藏**及**日 / 夜双主题**预览，支持一键复制到剪贴板（`Ctrl+C`）或保存本地 PNG（`Ctrl+S`）。
- **多格式报表导出 (`[ EXPORT_DATA ]`)**: 支持导出 `.xlsx`（Excel）和 `.csv`（CSV）两种格式，导出文件名自动包含 UID（如 `endfield_data_011xxx408_official.xlsx`）。
- **多表分页**: Excel 格式自动将“角色寻访”与“武器寻访”拆分为独立工作表；CSV 格式采用分层 block 结构，方便整理与存档。

### 🖥️ 桌面集成与视觉体验 (Desktop & Aesthetics)

- **沉浸式终端主页与 UI**: 双栏工业风启动控制台（蓝图网格底纹、左侧品牌与使用简报、右侧战术入口卡片与原地平滑步骤切换），深度复刻终末地游戏内终端界面，内嵌子集化 **Sarasa Gothic（更纱黑体）** 统一主界面、统计图表与 PNG 分享图字体排版；支持日/夜双主题 View Transition 丝滑切换、纯 CSS 卡池容器收放与自适应页签切换动效。
- **动态状态栏与窄窗适配**: 顶栏 **`[ ARCHIVES ]`** 非抓取态全局常驻（便于空白新机首启恢复备份），`[ EXPORT_DATA ]` / `[ SHARE_PNG ]` 随数据载入状态智能显隐，针对 1024×768 窄桌面窗口做响应式排布；底栏实时展示当前终端状态（`STANDBY` / `SYNCING` / `ONLINE`）、区服、脱敏 UID 与元数据版本。
- **完整键盘操作**: 支持 `Tab` 切页、`← / →` 翻页（弹窗打开时自动屏蔽背景穿透）、`Esc` 关闭弹窗/菜单或认证页子步骤返回、`Ctrl+R` 重载，以及分享图弹窗 `Ctrl+C` / `Ctrl+S` 快捷操作。
- **内置更新检测**: 启动后自动检测 GitHub Releases 新版本，顶栏支持随时点击 **`[ CHECK_UPDATE ]`** 手动检查。
- **系统托盘**: 支持最小化到系统托盘，右键菜单提供便捷控制。

### ⚠️ 注意事项 (Operation Notes)

- **网络环境**: 线上模式依赖终末地官方 API 接口，首次同步图片素材需访问上游或镜像 CDN；完全离线状态下仍可正常查看本地存档。
- **可执行文件生成**: 使用**内置登录窗口方式**登录会自动获取短 Token，但使用这个方式会在软件同目录下生成一个 `login_helper.exe` 的可执行文件。该文件可能会触发杀毒软件拦截，本项目承诺该可执行文件完全无毒、无任何涉及用户隐私的违规操作。

### 🛑 严重安全警告 (CRITICAL WARNING)

- **💸 本软件完全免费**：这是一个开源项目，**禁止任何形式的倒卖**。如果您付费获取本软件，说明您遭遇了诈骗，请自觉鉴别下载来源，避免上当受骗。

## 🛠️ 技术栈 (Tech Stack)

- **Core Framework**: [Wails v2](https://wails.io/) (`v2.16+`)
- **Backend**:
  - **Go 1.27+**
  - 分层 Metadata 资产存储与本地 `/metadata/*` HTTP 静态资源服务（ETag 缓存 + 并发 SHA-256 增量同步）
  - `encoding/json` / `excelize` 处理本地存档与报表导出
  - `webview` 处理内置官方登录窗口
- **Frontend**:
  - **Vitest**: 核心统计逻辑单元测试
  - **Vue 3 (`<script setup>`) + TypeScript + Pinia + Vite 6**
  - **CSS3 / CSS Variables**: 模块化工业风样式、日夜主题与纯 CSS 容器/页签过渡动效
  - **Typography**: 内嵌子集化 [Sarasa Gothic（更纱黑体）](https://github.com/be5invis/Sarasa-Gothic) WOFF2（`Sarasa UI SC` + `Sarasa Mono SC` 拉丁/数字子集）
  - **Chart.js / HTML5 Canvas**: 数据可视化图表与高清 PNG 分享图本地渲染，随构建本地打包，无外部 CDN 依赖

## 🚀 使用指南 (Usage)

### 使用前须知

软件内置基础 JSON 元数据并在首次启动时自动同步最新卡池与图片素材，通常**开箱即用，无需手动复制配置文件**。如需离线补充历史卡池配置，可将仓库里 `config` 目录下的 `poolConfig` 目录复制到软件同目录的 `userdata` 目录下。

软件在同步时也会自动检测并更新当前版本抽取过的卡池信息，生成的文件位于软件同级 `userdata` 目录下。

> 注：如果新卡池元数据更新有延迟，可以点击顶栏 `[ SYNC_META ]` 手动同步，或提出 Issue / PR 反馈。

### 方式一：Web Token 同步 (推荐 / 支持多号)

1. 打开本工具，点击 **[ WEB TOKEN SYNC ]**。
2. 您有两种选择：
   - **推荐**: 点击 **[ CONNECT (OFFICIAL) ]**，在弹出的官方窗口中登录，软件将自动捕获凭证。
   - **手动**: 点击下方输入框，粘贴您手动获取的 Token，然后点击 **[ CONNECT ]**。
3. 如果该账号下有多个角色（如官服/B服），界面会提示您选择目标角色。

### 方式二：查看本地历史 (Local Mode)

1. 直接打开本工具。
2. 点击 **[ LOCAL INITIALIZE ]**。
3. 如果本地同时存有双服存档，工具会提示您选择要加载的服务器档案。

### 方式三：导入临时 Json 文件

1. 直接打开本工具。
2. 点击 **[ IMPORT JSON ]**。
3. 选择需要导入的 Json 文件。

### 本地存档切换与压缩备份 / 恢复 (Archives & Backup)

1. 点击顶部导航栏的 **`[ ARCHIVES ]`** 按钮打开存档管理弹窗（启动页与主界面均可打开）。
2. **原地切换**：点击列表中任意其他 UID / 区服存档，即可原地切换视图数据，无需重新加载整页。
3. **打包备份 / 换机恢复**：
   - 点击底栏 **`[ 备份 .ZIP ]`**，将本地所有有效账号历史记录与 `poolConfig` 一键打包为 `.zip` 备份文件（默认文件名自动带入当前选中 UID 与日期）。
   - 点击底栏 **`[ 恢复 .ZIP ]`** 选择备份包；系统完成安全校验后，若无本地已有 UID 则直接恢复，若存在同 UID 存档则可自由选择「仅补全缺失」或「覆盖已有并恢复」。

### 导出寻访报表与分享图 (Export & Share)

- **导出表格 (`[ EXPORT_DATA ]`)**: 在载入任意数据源后点击顶栏 **`[ EXPORT_DATA ]`**，选择保存路径与格式（`.xlsx` 或 `.csv`）即可自动按 UID 命名导出。
- **生成分享图 (`[ SHARE_PNG ]`)**: 点击顶栏 **`[ SHARE_PNG ]`** 打开预览弹窗，自由选择**单池 / 全部汇总**、**UID 显示模式**与**昼夜主题**，点击底部按钮或直接使用 `Ctrl+C` 复制、`Ctrl+S` 保存。

### 快捷键一览 (Keyboard Shortcuts)

| 快捷键 | 作用域 | 说明 |
| :--- | :--- | :--- |
| `Tab` | 主界面（无弹窗） | 切换角色 / 武器 / 全部 / 统计页签 |
| `←` / `→` | 主界面（无弹窗） | 历史记录明细上一页 / 下一页 |
| `Esc` | 全局 | 关闭当前弹窗或下拉菜单；认证页子步骤返回上一级 |
| `Ctrl + C` / `Ctrl + S` | 分享图弹窗 | 复制高清 PNG 到剪贴板 / 保存 PNG 到本地 |
| `Ctrl + R` | 全局 | 重载前端界面 |

## 📂 目录结构 (Directory)

数据默认存储在软件同目录的 `userdata` 下，可通过界面顶部的 `[ DATA_FOLDER ]` 按钮直接访问。文件名支持多服隔离：

```
userdata/
├── uid_timeStamp/                    // [精准模式] 特定UID存档
│   ├── official_char_history.json    // 角色池记录
│   └── official_weapon_history.json  // 武器池记录
│   or
│   ├── bilibili_char_history.json    // 角色池记录
│   └── bilibili_weapon_history.json  // 武器池记录
│
├── metadata/                         // 自动增量同步的本地元数据与图片缓存
├── poolConfig/                       // 官方接口探测并缓存的卡池配置
└── logs/                             // 软件运行日志
```

## ⚙️ 开发环境 (Development)

### 前置要求

- Go ≥ 1.27
- Node.js ≥ 24
- Wails CLI (`v2.16+`)

```cmd
# 安装 Wails
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 克隆项目
git clone https://github.com/RoLingG/endfield-gacha-app.git

# 进入目录
cd endfield-gacha-app

# 启动开发模式
wails dev

# 编译构建
wails build

# 手动同步仓库 metadata 快照（可选）
go run ./cmd/sync-metadata
```

## 🙏 致谢与数据来源 (Acknowledgements & Data Sources)

本项目在开发与自动化素材维护过程中借鉴或使用了以下开源项目与社区数据渠道，在此表示诚挚感谢：

| 来源项目 / 站点 | 用途说明 | 协议 / 版权说明 |
| --- | --- | --- |
| [鹰角网络 (Hypergryph)](https://www.hypergryph.com) | 官方寻访记录接口、卡池介绍页（Day-0 Banner 兜底）及全部游戏内名称与图像素材 | 原始版权归鹰角网络所有（All Rights Reserved） |
| [bhaoo/ArkMetaData](https://github.com/bhaoo/ArkMetaData)（[Gitee 镜像](https://gitee.com/Bhao/ArkMetaData)） | 终末地核心元数据主源：干员、武器、卡池 JSON 索引及角色头像、武器图标、卡池 Banner | 仓库未声明开源协议（No License）；游戏原始素材版权归鹰角网络所有 |
| [DuskXi/ArkRecord-Web](https://github.com/DuskXi/ArkRecord-Web) | 终末地自动化数据渠道与特殊赠礼记录解析方案参考 | [MIT License](https://github.com/DuskXi/ArkRecord-Web/blob/master/LICENSE) |
| [be5invis/Sarasa-Gothic](https://github.com/be5invis/Sarasa-Gothic) | 内嵌开源界面与等宽字体（更纱黑体 `v1.0.44`：`Sarasa UI SC` / `Sarasa Mono SC` 精简子集化 WOFF2） | [SIL OFL 1.1](frontend/src/assets/fonts/OFL.txt) |

> 若上述任意项目或站点维护者对数据引用方式有任何意见或希望调整/移除，请通过 GitHub Issue 联系，我将第一时间处理。

## ⚖️ 免责声明 (Disclaimer)

> **本项目为非官方工具，与 [鹰角网络 (Hypergryph)](https://www.hypergryph.com) 及其旗下组织团体、工作室没有任何关联。所有游戏图片与数据版权归各自所有者所有。**

- 本软件按 **“现状”** 提供，不保证可用性、稳定性或数据准确性，使用过程中造成的任何数据损失、账号封禁、功能异常或经济损失，均由用户自行承担。
- 本软件仅供 **个人学习与研究** 使用，不承担因商业化使用或再分发产生的任何责任。
- 使用本软件须遵守所在国家/地区的法律法规、游戏/平台服务条款及知识产权要求；如有合规/安全疑虑，请 **立即停止使用并卸载**。
- 本项目 **不采集、存储或上传** 用户的个人隐私数据，涉及的游戏数据均由用户自行选择导入/导出。

## 📄 License

- 本仓库的**源代码**基于 [MIT License](LICENSE) 开源发布。
- 内嵌字体 **Sarasa Gothic（更纱黑体 `v1.0.44`，经精简子集化打包）** 基于 [SIL Open Font License 1.1](frontend/src/assets/fonts/OFL.txt) 开源发布。
- 仓库 `metadata/` 目录及软件运行时拉取缓存的游戏内名称、配置表、图标与立绘等素材，其版权均归 **鹰角网络 (Hypergryph)** 及对应权利方所有，**不包含在 MIT 开源许可范围内**，仅供个人非商业学习与研究使用。
- 第三方开源依赖库（Wails、Vue、Pinia、Chart.js、Zap、Excelize 等）分别遵循其各自的开源协议。
