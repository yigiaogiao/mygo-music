# 上架懒猫商店：一步一步

从 0.1.36 开始，MyGo 音乐以包 ID `cloud.lazycat.app.mygomusic` 提交商店。
自用侧载和商店安装用的是同一个包 ID，所以**不要把同一台微服上的侧载版和商店版
当成两个应用**：从商店安装会直接覆盖/升级侧载版，数据在 `/lzcapp/var/mygomusic`，
不受影响。

需要的材料都在这个目录：

| 材料 | 文件 |
| --- | --- |
| 安装包 | `lazycat/dist/cloud.lazycat.app.mygomusic-v<版本号>.lpk`（构建后生成，当前 0.1.50） |
| 图标 | `lazycat/icon.png`（512×512 PNG，约 190 KB） |
| 桌面截图 | `lazycat/store/screenshots/pc/01-home.png` … `04-settings.png`（1920×1080，16:9） |
| 手机截图 | `lazycat/store/screenshots/mobile/01-home.png` … `04-now-playing.png`（720×405，16:9） |
| 更新日志 | `lazycat/store/changelog.zh-CN.txt`、`changelog.en-US.txt` |

---

## 第 0 步：确认安装包

```bash
cd ~/orca/projects/mygo-music
./scripts/build-lpk.sh
~/.local/share/lzctools/node_modules/.bin/lzc-cli project lint lazycat -f lazycat/lzc-build.yml
```

`project lint` 应该没有 error。再看一眼包信息：

```bash
~/.local/share/lzctools/node_modules/.bin/lzc-cli lpk info \
  lazycat/dist/cloud.lazycat.app.mygomusic-v0.1.44.lpk
```

重点确认：`package`、`version`、`icon` 都在，镜像只有官方运行时
`registry.lazycat.cloud/lzc/lzcapp:3.20.3`（在 `registry.lazycat.cloud` 上，
所以**不需要** `lzc-cli appstore copy-image`）。

## 第 1 步：登录开发者账号

这一步是交互式的，需要你自己在终端里执行（在 Claude Code 里用 `!` 前缀）：

```bash
! ~/.local/share/lzctools/node_modules/.bin/lzc-cli appstore login
```

按提示输入开发者账号和密码。也可以用 `-u <用户名> -p <密码>` 一次给全，但密码会
留在 shell 历史里，不推荐。登录成功后 token 存在 lzc-cli 的配置里，后续
`publish` 会自动复用。

## 第 2 步：在开发者中心创建应用

打开 <https://developer.lazycat.cloud/manage>，用同一个开发者账号登录，点「新增」。

按下面填写（名称/简介等以 LPK 为准，网页上锁定的字段不用改）：

| 字段 | 填什么 |
| --- | --- |
| 应用名称 | `MyGo 音乐`（中文）/ `MyGo Music`（英文） |
| 包标识符 / package | `cloud.lazycat.app.mygomusic` |
| 简介（brief） | 由 LPK 带出，网页上不可编辑 |
| 描述（description） | 见下方「描述文案」 |
| 关键词 | `音乐,播放器,网盘,本地音乐,歌词,无损,music,player,lyrics` |
| 原创开发 / 本人是源作者 | **不要勾**：MyGo 的原作者是 egoist，这是适配懒猫的修改版 |
| 源作者或组织 | `egoist` |
| 来源（source） | `https://github.com/egoist/mygo-music`（原项目仓库） |
| 支持平台 | 桌面端 ✓、移动端 ✓（两个都勾） |
| 图标 | 上传 `lazycat/icon.png` |
| 桌面截图 | 上传 `lazycat/store/screenshots/pc/` 里的 4 张 |
| 手机截图 | 上传 `lazycat/store/screenshots/mobile/` 里的 4 张 |

截图规格（平台会校验）：

- 桌面：至少 2 张、最多 8 张，PNG/JPEG，单张 ≤15 MB，16:9，每边 1080–7680 px。
- 手机：勾了「支持移动端」就至少 3 张、最多 8 张，PNG/JPEG，单张 ≤15 MB，
  16:9，每边 320–3840 px。
- 图标：只收 PNG，≤200 KB，1:1。

分类由平台/审核设置，开发者目前不能自己选，不用管。

### 描述文案

中文：

```text
MyGo 音乐播放懒猫网盘里的音乐，不会复制或改动你的文件。

- 支持 MP3、FLAC、AAC、M4A、OGG、WAV
- 优先读取歌曲旁边的同名 .lrc；没有歌词的歌自动到 LRCLib 在线寻找
- 按歌曲、专辑、艺人浏览，支持歌单、喜欢的歌和搜索
- 桌面端和手机端都能用，手机端为窄屏重新排布
- 歌单、喜欢和扫描缓存保存在微服本地，重启和升级不丢失

第一次打开时点「设置 → 音乐来源 → 选择文件夹」，在网盘里选中放音乐的目录即可。

本应用基于 egoist 的 MyGo Music（AGPL-3.0）修改并适配懒猫微服，修改版源码：
https://github.com/yigiaogiao/mygo-music
```

English：

```text
MyGo Music plays the music in your LazyCat netdisk without copying or changing your files.

- MP3, FLAC, AAC, M4A, OGG and WAV
- Reads a song's .lrc file when there is one; songs without lyrics find them at LRCLib
- Browse by song, album and artist, with playlists, favorites and search
- Works on desktop and mobile, with a layout made for narrow screens
- Playlists, favorites and the scan cache stay on your microserver across restarts and upgrades

On first launch, open Settings → Music Sources → Choose Folders and pick the folder that holds your music.

This app is based on MyGo Music by egoist (AGPL-3.0), modified for LazyCat. Modified source:
https://github.com/yigiaogiao/mygo-music
```

### 关于「原创开发」勾选框

勾上表示「原创开发或本人是源作者」，同时会清空来源和源作者两个字段。MyGo 的
原作者是 egoist，这个包是在其 AGPL-3.0 代码上做的懒猫适配，**不能勾**。不勾时
网页会要求填写「源作者或组织名称」和「移植项目主页或代码仓库地址」，按上表填
`egoist` 和原仓库地址即可；修改版源码放在描述里，满足 AGPL 的源码可得要求。

## 第 3 步：在开发者中心上传版本并提交审核（推荐，0.1.36 实际走的路径）

网页流程比 CLI 直观，0.1.36 就是这么提交的：

1. 应用管理 → **编辑更新应用** → 右上角 **上传新版本**，选 `.lpk`。传完后
   包标识符、应用版本、最小系统版本、SHA256 会自动带出。
2. **版本更新说明**：右上角语言下拉分别填 `简体中文` 和 `English`。
   - **只写本版本的改动**，一行一条，直接说修了什么、加了什么，别写成宣传腔。
   - **不要附「包含 0.1.xx」的历史条目**：商店按版本各自展示，以前的版本已有
     自己的记录，重复列出来是浪费，也没有意义。
3. **应用信息**：按语言分别填。
   - **应用名称、应用简介由 LPK 带出并锁定**，改不了，也不用改。
   - 关键词、应用描述、来源 URL、来源作者可以填。
   - 点语言下拉里的 **添加语言** 加 `English`；**每个语言是独立条目**，
     中文填过的不会自动带到英文。
4. **应用截图：每个语言都要单独勾选「适用于桌面端/移动端」并单独上传**。
   截图和平台声明不是全应用共享的，英文条目默认是空的（这一步最容易漏）。
   - 桌面端至少 2 张，移动端至少 3 张；本项目 4+4 张都够。
5. 滚到页面底部点 **提交审核**。它会按语言逐条校验：名称、简介、平台声明、
   截图数量；缺哪个语言会直接提示。

提交成功后「审核列表」里会出现一条「等待审核」记录；被拒时「原因」列会写
原因，改完重新提交即可。

### 为什么没有手机安装包

LPK 是唯一的交付物，装在微服上；手机端是「懒猫微服」客户端用 WebView 打开
微服上的这个应用。商店里的「支持移动端」只是声明界面适配，决定商店展示和
手机截图要求，不参与打包。审核列表里的「下载APK / 手动生成APK」是平台按版本
自动生成的审核测试壳，不是开发者要上传的东西。

## 第 4 步（可选）：先走内测

想先让自己或几个测试账号装一遍，用内测通道，不经过公开审核：

```bash
~/.local/share/lzctools/node_modules/.bin/lzc-cli appstore pre-publish \
  lazycat/dist/cloud.lazycat.app.mygomusic-v0.1.44.lpk \
  -c "首个版本，验证安装、播放和歌词"
```

没有 `-G` 时会让你选内测组；内测组在开发者中心/内测工具里创建。内测通过后，
再走第 5 步提交公开审核。

## 第 5 步：用 CLI 提交商店审核（可选）

网页流程（第 3 步）和 CLI 二选一即可；已经用网页提交过就不用再跑。

```bash
~/.local/share/lzctools/node_modules/.bin/lzc-cli appstore publish \
  lazycat/dist/cloud.lazycat.app.mygomusic-v0.1.44.lpk \
  --clangs=zh:lazycat/store/changelog.zh-CN.txt \
  --clangs=en:lazycat/store/changelog.en-US.txt
```

- `--clangs` 的语言键是 `zh`、`en`（CLI 会把 locale 归一成语言），不是 `zh-CN`。
- 如果第 2 步还没在网页创建应用，CLI 会检测到并提示你用安装包信息创建；
  但它只会问名称/包名/来源/作者，**截图和图标还是要去网页补**，所以建议先做第 2 步。
- 命令成功后会显示「正在提交审核」/「应用提交成功」。之后在开发者中心能看到
  审核状态；审核通过后商店里就能搜到。
- 更新已有应用时 CLI 只要 LPK + 更新说明，**不用重传截图和资料**；输出里的
  `node-fetch` `DeprecationWarning` 可忽略，末尾出现
  `The application was submitted successfully` 就是成功（2026-11-11 用
  0.1.37 实测）。

## 多用户隔离（2026-11-12，0.1.37 被拒后）

- **拒因**：添加音乐文件夹时能看到微服不同账号之间的数据——选择文件夹页面在
  `home` 下同时列出了 `admin`、`test`；平台要求改为多实例，并暂时下架了应用。
- **根因**：`lzc-manifest.yml` 里 `multi_instance: false`。单实例下
  `/lzcapp/run/mnt/home` 是**全局用户文稿根**，直接拿它当音乐根目录浏览就会
  暴露所有人的目录。
- **修法**（0.1.39）：`multi_instance: true`——每个用户独立容器，
  `/lzcapp/run/mnt/home` 只映射本人文稿，`/lzcapp/var` 也各自独立。服务端在
  `LAZYCAT_APP_DEPLOY_UID` 非空时只认 `/lzcapp/run/mnt/home`，并修掉「目录为空
  就换下一个挂载点」的探测逻辑，避免退回箱子级路径。
- **注意**：单实例 ↔ 多实例切换会改变 `/lzcapp/var` 的存储路径，旧数据不会自动
  迁移；官方审核指南要求变更实例时自己做好迁移/恢复。0.1.37 刚上架即下架，
  用户数据影响很小，但升级前要跟用户说明。
- **提交记录**：0.1.39（多实例隔离 + 移除文件夹后列表立即更新）于 2026-11-12
  用 CLI 提交审核，输出 `The application was submitted successfully`；2026-11-13
  审核通过（审核单 22995）。但应用 `status` 仍是 `0`（已下架）——审核通过不会自动
  恢复上架，需要联系审核/运营把应用重新上架（审核原话"后续修复了bug再给您上架"）。

## 跨设备接力（2026-11-20，0.1.40）

- **场景**：电脑上正在放歌，拿起手机打开 MyGo 音乐，点一下就能接着放；电脑在
  约 1 秒内自动暂停，手机上从同一秒继续，队列、随机和循环都带过去。
- **身份**：懒猫网关给每个客户端注入 `X-HC-Device-ID`（**同一账号的每台设备
  不同**），服务端拿它区分设备，不需要登录或配对。网关没有注入时依次退回
  `X-MyGo-Device`、`?device=`、cookie `mygo_music_device`，所以本机开发、
  浏览器直连和旧客户端也能用。API Auth Token 模式下网关不注入这些头。
- **会话**：多实例让每个用户有独立容器，服务端因此可以在本容器里保存「谁在放、
  放哪首、到第几秒、队列」。设备列表单独存 `DataDir/playback.json`，手机没开
  应用时也会出现在列表里；会话本身只在内存里，容器重启就丢。
- **流程**：
  1. 播放中的设备每秒上报位置（暂停时每 2 秒），换歌或开始播放时用 `claim`
     取得会话。
  2. A 点设备列表里的手机 → 服务端记下「等手机接力」，A 继续放，不中断。
  3. 手机下次轮询看到等待 → 弹「在此设备上继续播放」→ 点「在此播放」→ 恢复
     队列并从当前秒数开始 `claim`；A 下一次轮询发现会话已换人，自动暂停。
  4. 手机也可以不等 A 发起，直接点设备列表里的「在此设备继续播放」把会话拉过来。
- **限制**：手机必须已经打开应用（或 10 分钟内打开过，等待不会自动推送/唤醒），
  且接力按钮需要用户点一下，浏览器不允许后台自动出声。两端会有约 0.5–2 秒重叠。
- **测试**：本机起服务，用两个独立的浏览器上下文（桌面 1180×780、手机 390×844
  且 UA 带 iPhone）验证：A 播放 → B 出现 → B 接力 → A 暂停；A 再拉回 → A 发起
  → B 弹窗点「在此播放」→ A 暂停。`/api/playback` 返回的 `owner` 用来确认状态。
  该流程在 0.1.40 构建上实测通过；用户也在真机（电脑客户端 + 手机）和手机
  浏览器上实测通过。浏览器端身份走 cookie `mygo_music_device`，无痕模式会每次
  变成新设备，测试时别用无痕窗口。
- **提交记录**：0.1.40 于 2026-11-21 用 CLI 提交审核，更新日志以跨设备接力为
  首条重点，中英文各一份；输出 `The application was submitted successfully`。

## 实验性设置不保存（2026-11-25，0.1.41）

- **现象**：在手机/浏览器里打开「设置 → 实验性功能 → 烟雾背景」，下次打开应用
  又变回关闭；刷新页面也一样。桌面客户端没有这个问题。
- **根因**：MyGo 是桌面优先的应用，设置写 `PathUserData/settings.json`。浏览器
  （WebView）里没有 `PathUserData`，`settingsPath()` 直接报错，`save()` 看到
  `path == ""` 就返回了；整个 Web 版原本只把音量单独存进 `localStorage`，
  其余设置刷新即丢。这是上游框架在 Web 端的既有缺口，不是懒猫网关的问题。
- **修法**（0.1.41）：新增 `settings_store.go` / `settings_store_js.go` 两个
  平台文件。没有设置文件时（浏览器）从 `localStorage` 的
  `mygo-music.settings` 读取整份设置，保存也写回那里；桌面端仍读写
  `settings.json`，行为不变。`localStorage` 按应用 origin 保存，应用升级、
  刷新页面都不会丢；清除站点数据或换浏览器才会重置。
- **注意**：Web 端设置按浏览器/设备各存一份（和音量一致），不会跨设备同步；
  无痕模式关闭即丢。若以后要求跨设备同步，需要把设置挪到服务端
  `/api/settings`，这是另一项改动。
- **验证**：Playwright 打开 0.1.41 的 Web 版 → 设置 → 实验性功能 → 打开
  「烟雾背景」→ `localStorage['mygo-music.settings']` 里 `fog:true` → 刷新页面
  再进设置，开关仍为开。桌面端 `go test ./...` 通过。
- **提交记录**：0.1.41 于 2026-11-25 用 CLI 提交审核，更新日志继续以跨设备接力
  为首条重点，并加上实验性设置不丢失的修复说明；输出
  `The application was submitted successfully`。

## 息屏断网无声连切 / 换歌一直缓冲（2026-11-25，0.1.43–0.1.44）

- **现象**：0.1.42 上锁屏/息屏后，上一首放完，下一首没有声音，界面一直显示
  「正在缓冲」，并且不断跳歌；用锁屏或通知栏的控制按钮切歌同样无声。开屏后
  恢复正常。0.1.43 加了失败重试后不再跳歌，但用户实测又变成 `一首歌放了就不能
  再放`：一直停在「正在缓冲」，连解锁也不恢复。
- **根因**：手机进入后台后，Android 客户端可能被系统限制网络（官方文档
  「安卓平台后台常住」要求用户允许客户端后台运行和后台流量）。当前歌的整个
  文件早在播放前就下载进内存，所以能正常放完；换歌时 `POST /api/call` 的
  Stream 调用或音频 GET 失败。0.1.42 的失败策略是立刻跳下一首（无声连切）；
  0.1.43 改成退避重试后，**卡死的是请求本身**：连接已经建立但网络没了，请求
  既不发数据也不报错，而 15 秒看门狗只覆盖「已拿到响应头之后的读取」，`Do`
  阶段可以无限挂起。加载一直没有失败，重试策略就永远不会触发，`正在缓冲`
  也就永远显示，解锁后同样挂在原来的请求上。
- **修法**：
  1. `internal/player/stream.go`（0.1.44）：看门狗从**发起请求**就计时，
     15 秒拿不到任何响应（包括响应头）就取消并返回「stalled」，由下载层当作
     可重试失败；拿到数据后每次读到字节都重置计时，已有数据时带 `Range`
     续传（最多 3 次）。
  2. `internal/player/player.go`（0.1.43–0.1.44）：加载失败先原地重试，退避
     1/2/4/8/15/30 秒；`Hidden`（`document.hidden`）为真时无限重试，前台最多
     6 次后才跳过。`RetryNow` 除了重试等待中的歌，还会把**仍卡在加载中**的歌
     直接重新发起（新的一次 Stream + 下载），所以解锁后不必等旧请求超时。
  3. `internal/app/visibility_js.go`：监听 `visibilitychange`，页面回到可见时
     立即调用 `RetryNow`。
  4. 0.1.44 起等待重试时播放条显示「加载失败，正在重试…」，与正常的
     「正在缓冲…」区分，用户/审核能直接看出是网络在重试。
- **给用户的说明**：如果仍出现，请检查手机系统设置里「懒猫微服」客户端的
  后台运行和后台流量（不同厂商叫法不同：允许后台活动、允许后台数据、
  电池不优化等）。这是官方文档写明的客户端限制，应用侧只能做到不丢队列、
  请求不死等、解锁后立即恢复。
- **验证**：`go test ./internal/player/`（新增 `retry_test.go`、`resume_test.go`，
  含「服务器一直不回响应头」和「卡住的加载在回前台时重开」两个用例）；
  `GOOS=js GOARCH=wasm go build ./...`；LPK 侧载后息屏跨过至少两次换歌再解锁。

## 手机拖动进度条后控制失效 / 锁屏按钮失效（2026-11-26，0.1.47）

- **现象**：在手机上拖动音乐组件的进度条没有效果，松手后上一首、下一首、暂停
  全部失效；歌还在放，清掉任务重开应用却显示没有播放。锁屏后，锁屏界面的
  上一首/下一首/暂停/拖动也全部没反应。
- **根因**：客户端拖进度条时发来的 `lzc_media_session_event`（`seekto`）里，
  `data` 偶尔为空、字符串或对象。旧代码直接 `Value.Float()` 取值，Go 的
  `syscall/js` 遇到 `undefined` 会 panic，**整个 Go wasm 程序退出（exit code 2），
  而页面和 `<audio>` 元素继续播放**——所以按钮全死、歌不停、重开无状态。
  锁屏按钮不走事件，而是直接调用页面上的
  `window.__nativePlay/__nativePause/__nativePrev/__nativeNext/__nativeSeekTo`
  （与懒猫音乐 1.0.6 的 `mediaSessionBridge.ts` 一致），旧适配器没定义这些函数。
- **修法**：
  1. `web/lzc-media.js` 的 `seekTime` 接受数字/数字字符串/`{seekTime}`/
     `{position}` 等形状，单位按客户端标准的**秒**处理，只有明显是毫秒的值才
     换算；没有有效数字的 seek 直接丢弃。同时定义 `window.__native*` 五个全局
     函数，事件和全局调用两路都派发。
  2. vendored `internal/web/nowplaying.go` 先判 `Type()` 再取值，并包
     `recover`：以后宿主传来任何异常参数都不会再杀死程序。
  3. 媒体元素模式 seek 直接设 `currentTime`（`SeekInstant`），不再暂停等解码或
     走计时器；元素没有 `src`（`networkState == 0`）时不设，避免抛异常。
  4. 应用内进度条在系统接管指针（`pointercancel`，如纵向滚动）时按取消处理，
     不误 seek，之后按钮保持可用。
- **验证**：Android UA 的 Chrome 里把 seek 数据形状（无 `data`、字符串、毫秒、
  对象、曲尾）全打一遍，均不再崩溃；每次 seek 后 `__nativePause` 和应用内
  暂停键都正常；纵向滚动不 seek，横向拖动正常，拖动后按钮仍可用；
  `go test ./...` 全绿。
- **合规**：提交前把 0.1.47 的修改版源码推到
  <https://github.com/yigiaogiao/mygo-music>（`4da51ba`），商店描述里的 AGPL
  源码地址与提交的包一致。
- **提交记录**：0.1.47 于 2026-11-26 用 CLI 提交审核，输出
  `The application was submitted successfully`。

## 手机上的歌曲菜单与歌曲排序（2026-11-27，0.1.48）

- **改动**：手机（宽度 < 760）上歌曲行的三个点不再显示——系统弹出的菜单是
  桌面式的，行太小、手指难点，还会盖住列表；歌曲行右侧改为显示时长，和宽窗口
  一样。电脑端不变。
- **排序**：「歌曲」栏目按文件修改时间倒序，最新添加的歌曲在最前；同一次扫描
  到的文件按名称排。首页「最近添加」用同一套排序。
- **合规**：修改版源码已推到
  <https://github.com/yigiaogiao/mygo-music>（`7b83721`）。
- **提交记录**：0.1.48 于 2026-11-27 用 CLI 提交审核，输出
  `The application was submitted successfully`。

## 歌曲右键菜单与「下一首播放」（2026-12-01，0.1.49）

- **改动**：歌曲右键菜单只留「播放」「下一首播放」「添加到歌单」；复制链接、
  下载、跳到歌手/专辑页面都去掉。手机仍然不显示三个点。
- **「下一首播放」**：把歌插到当前播放的后面，连着点几首按点击顺序播；歌曲不在
  队列里就加进去，已在队列里就挪到前面，正在播的歌和已排好的不重复插。最后一首
  下一首播放的歌放完后，队列按它所在的列表重建：从搜索结果里加的歌，之后就随机
  这些搜索结果，不再回到原来的歌单。
- **随机**：仍是 `math/rand/v2` 的均匀 `rand.Shuffle`，没有任何偏好加权。
- **合规**：修改版源码已推到
  <https://github.com/yigiaogiao/mygo-music>（`e6ee63a`）。
- **提交记录**：0.1.49 于 2026-12-01 用 CLI 提交审核，输出
  `The application was submitted successfully`。

## 手机长按菜单与手指尺寸（2026-12-01，0.1.50）

- **长按菜单**：手机上长按歌曲停 500ms 不动，就在手指处合成一次右键按下，
  元素按桌面右键打开自己的菜单（播放/下一首播放/添加到歌单）；引擎打开菜单时
  已清掉按压，抬手不会误播，先移动或先抬起则不开。长按是 vendored 补丁
  （新增 `touch.go`，改了 `surface.go`、`menu.go`），重新 `go mod vendor` 后要
  重新应用，见 `lazycat/README.md`。
- **恢复入口**：正在播放页的「更多」按钮在手机上恢复，点它同样打开歌曲菜单；
  歌曲行上的三个点仍不显示。
- **手指尺寸**：触屏上菜单行 44px 高、字号 15px，长菜单限制在一屏内可滚动；
  正在播放页「歌词/待播」页签、侧边栏、设置导航、歌单与本地音乐行都加高到
  44px；圆图标按钮的点击范围扩到 44 DIPs。
- **验证**：mobile Chromium 模拟（390×844，CDP 真实触摸）长按弹出菜单、松手不
  播放、点「播放」正确入队；`internal/app/mobile_touch_test.go` 回归页签和侧边栏
  的 44px 目标。
- **合规**：修改版源码已推到
  <https://github.com/yigiaogiao/mygo-music>（`6f160bb`）。
- **提交记录**：0.1.50 于 2026-12-01 用 CLI 提交审核，输出
  `The application was submitted successfully`。

## 第 6 步：审核关注点（对照自查）

| 审核项 | MyGo 的情况 |
| --- | --- |
| 资料完备、多语言 | `package.yml` 有 zh-CN / en-US；商店资料按第 2 步补齐 |
| 可安装、可加载 | 0.1.36 已在本机侧载验证；健康检查 `/api/health` |
| 稳定、启动快 | 启动即出页面；扫描在后台进行 |
| 响应 <5 分钟 | 网盘扫描大目录可能久，但页面不阻塞，可边扫边用 |
| 无打扰式更新提示 | Web 版关闭了自更新提示 |
| 真实用途 | 音乐播放器；网盘文件类型关联不是必需（非工具类） |
| 数据持久化 | `/lzcapp/var/mygomusic`，重启/升级保留 |
| 免密登录 | 应用没有登录页，身份由网关提供 |

可能被问到的两点，提前在审核备注/描述里说清楚：

1. **首次打开是空状态**，需要用户选一个网盘文件夹。这是设计使然，不是故障；
   空状态页面有明确按钮。
2. **在线歌词需要外网**（`net.internet`）。没有外网时本地 `.lrc` 和播放不受影响。

## 提交前 checklist

- [ ] `lazycat/package.yml` 版本已递增，`cmd/server/main.go` 与 `lazycat/README.md` 对齐
- [ ] `./scripts/build-lpk.sh` 成功，二进制是 `statically linked`
- [ ] `lzc-cli project lint` 无 error
- [ ] 本机侧载 0.1.50 能打开、能播放、重启后数据还在；两台设备能互相接力；
      实验性功能打开后刷新/重开仍保持；手机拖动进度条后按钮正常，锁屏按钮正常；
      手机长按歌曲弹出菜单、松手不误播，菜单行/页签/侧边栏按钮手指好按；
      「歌曲」栏目最新添加的在前；右键菜单只有播放/下一首播放/添加到歌单；
      下一首播放的歌按点击顺序播完，之后从它所在列表继续随机
- [ ] 开发者中心：图标 + 中英文各自的描述/关键词/来源
- [ ] **每个语言都勾选适用平台并上传截图**（桌面 ≥2、手机 ≥3）
- [ ] 网页流程：上传新版本 → 填更新说明 → 提交审核
- [ ] 或 CLI 流程：`lzc-cli appstore login` 已完成，提交前和用户确认

## 后续版本

改 `package.yml` 的 `version` → 重新构建 → 本机侧载验证 → `appstore publish`，
更新日志换成新版本的内容。商店版本和侧载版本共用一个包 ID，不要并行维护两份。
