/**
 * i18n (Internationalization) module for OmniVideoRip.
 * Supports: zh-CN (default), en, ja, zh-TW.
 * Auto-detects system locale via Go backend, falls back to navigator.language.
 */

const I18N_TRANSLATIONS = {
  "zh-CN": {
    // Header
    "brand.tagline": "全网视频极速抓取平台",
    "lang.auto": "🌐 自动 (系统语言)",
    // Mode tabs
    "mode.single": "🔗 单链接下载",
    "mode.batch": "📋 批量多链接排队下载",
    "mode.hint.single": "粘贴单个视频页面地址，自动分析可用分辨率",
    "mode.hint.single.active": "单视频极速分析模式已启用。输入单个链接即可快速提取并自由选择分辨率。",
    "mode.hint.batch.active": "多视频批量排队模式已启用。支持多平台跨站混合输入，每平台自动独立并发提取。",
    // Input
    "input.placeholder": "在此粘贴任意视频地址 (如 YouTube, Bilibili, TikTok, X, MissAV, GGJav...)",
    "input.paste": "📋 粘贴",
    "input.paste.title": "一键粘贴剪贴板",
    "input.detect.auto": "自动识别",
    "btn.analyze": "解析画质",
    // Batch
    "batch.placeholder": "在此粘贴多个视频地址，每行一个链接 (或空格分隔)。例如:\nhttps://www.youtube.com/watch?v=HlLx7oE7q3I\nhttps://missav.live/dm26/ja/jac-082\nhttps://www.bilibili.com/video/BV1xx411c7mD",
    "batch.paste": "📋 粘贴剪贴板多链接",
    "batch.clear": "清空列表",
    "batch.quality.label": "画质:",
    "batch.quality.best": "最佳画质 (推荐)",
    "batch.quality.audio": "仅音频 (MP3)",
    "batch.submit": "开始批量下载",
    // Path
    "path.label": "📁 下载保存位置:",
    "path.placeholder": "选择或输入视频保存路径",
    "path.browse": "更改目录 📁",
    "path.browse.short": "更改",
    // Cookies
    "cookie.label": "🍪 登录态 Cookies:",
    "cookie.status.none": "未导入 cookies.txt (仅 YouTube 风控拦截时需要)",
    "cookie.status.short.none": "Cookies",
    "cookie.status.loaded": "已加载: {file}",
    "cookie.help.btn": "❓ 如何导出",
    "cookie.clear.btn": "清除",
    "cookie.browse": "导入 cookies.txt 📄",
    "cookie.browse.short": "导入",
    // HLS mixed-resolution normalization
    "hls.normalize.label": "🎞️ 变分辨率 HLS 切片:",
    "hls.normalize.desc.off": "检测到画质混杂时仅提示，保持秒级无损合并",
    "hls.normalize.desc.on": "检测到画质混杂时自动重编码统一最高分辨率（优先显卡硬编）",
    "hls.normalize.toggle": "自动统一分辨率重编码",
    "hls.normalize.toggle.short": "统一变分辨率",
    "hls.normalize.title": "当 HLS 源站切片混杂不同分辨率（如 720p 中混入 480p）时，自动调用 FFmpeg（优先显卡硬编）统一重编码为恒定最高分辨率；正常视频仍秒级无损合并",
    // Resolution card
    "res.loading.title": "正在读取视频标题...",
    "res.label": "🎯 请选择下载画质 / 分辨率:",
    "res.close": "✕ 关闭",
    "res.confirm": "开始下载",
    "res.best": "最佳画质 (Best Quality)",
    "res.best.note": "自动拼接最高画质与最佳音轨 (推荐)",
    "res.best.note.short": "自动混流最优视频轨与音频轨",
    "res.original": "原画",
    // Active downloads
    "active.title": "⚡ 正在下载",
    "active.badge": "{n} 个进行中",
    "active.pause": "⏸️ 暂停",
    "active.delete": "🗑️ 删除",
    "active.delete.title": "删除任务并清理缓存",
    "active.msg.default": "正在全力下载切片与数据...",
    // Queue
    "queue.title": "当前队列",
    "queue.badge": "{n} 个任务",
    "queue.waiting": "⏳ 等待中: {n}",
    "queue.failed": "❌ 失败: {n}",
    "queue.done": "✅ 已完成: {n}",
    "queue.clear": "清空队列与缓存 🧹",
    "queue.status.queued": "⏳ 排队等待中",
    "queue.status.paused": "⏸️ 已暂停",
    "queue.status.failed": "❌ 下载失败",
    "queue.status.completed": "✅ 下载完成",
    "queue.resume": "▶️ 继续下载",
    "queue.copy.path": "📋 复制路径",
    "queue.error.prefix": "⚠️ 错误: ",
    "queue.file.prefix": "📂 文件: ",
    "queue.file.saved": "已保存至本地",
    "queue.waiting.msg": "排队等待空闲通道启动...",
    // Update
    "update.ytdlp.title": "🔄 正在更新 yt-dlp 解析引擎...",
    "update.ytdlp.checking": "🔄 正在检测 yt-dlp 版本...",
    "update.app.btn": "🔄 检查更新",
    "update.app.btn.title": "检查并一键更新主程序（内置更新自动校验 SHA-256，不再弹出 SmartScreen 警告）",
    "update.app.auto": "自动检查",
    "update.app.auto.title": "启动时自动检查 GitHub 新版本",
    "update.app.badge": "NEW",
    "update.app.available": "发现主程序新版本 v{ver}，可一键热更新并重启（免 SmartScreen 提示）",
    "update.app.install": "⬆️ 更新到 v{ver}",
    "update.app.install.now": "⬆️ 立即更新并重启",
    "update.app.notes": "查看说明",
    "update.app.title": "🔄 正在更新主程序...",
    "update.app.checking": "🔄 正在检查主程序更新...",
    "update.app.latest": "✅ 已是最新版 (v{ver})",
    "update.app.restarting": "✅ v{ver} 更新完成，正在重启进入新版...",
    "update.app.retry": "🔄 重试更新",
    "update.ytdlp.btn": "🔄 更新 yt-dlp",
    "update.ytdlp.btn.title": "检查并更新 yt-dlp 解析引擎 (针对各视频网站反爬高频更新)",
    "update.ytdlp.done": "✅ yt-dlp 官方组件更新成功！",
    "update.ytdlp.retry": "🔄 重试更新",
    "update.ffmpeg.title": "🔄 正在更新 FFmpeg 组件...",
    "update.ffmpeg.checking": "🔄 正在检测 FFmpeg 组件...",
    "update.ffmpeg.btn": "🔄 更新 ffmpeg",
    "update.ffmpeg.btn.title": "检查并更新 ffmpeg 组件 (音视频合并库，通常无需更新)",
    "update.ffmpeg.done": "✅ FFmpeg 组件更新成功！",
    "update.ffmpeg.retry": "🔄 重试更新",
    "update.checking.btn": "⏳ 检测中...",
    "update.connecting": "正在连接 GitHub 官方源比对版本...",
    "update.downloading": "正在下载...",
    "update.from.github": "正在从 GitHub 官方源获取最新版本...",
    "update.ffmpeg.detecting": "正在检测 FFmpeg 运行库...",
    "update.fail": "❌ 更新失败: {err}",
    "update.ffmpeg.fail": "❌ FFmpeg 更新失败: {err}",
    "update.fail.timeout": "网络连接超时",
    // Version bar
    "ver.app.label": "主程序",
    "ver.ytdlp.label": "yt-dlp",
    "ver.ffmpeg.label": "ffmpeg",
    "ver.loading": "加载中...",
    "ver.ytdlp.missing": "未安装 (需点击更新)",
    "ver.ffmpeg.missing": "未安装 (需点击更新)",
    // Platforms Ecosystem & Showcase
    "showcase.eyebrow": "1,200+ PLATFORMS POWERED BY UNIVERSAL & NATIVE ENGINES",
    "showcase.title": "支持全网超千家音视频与社媒平台",
    "showcase.subtitle": "集成全网 1,200+ 站点解析生态与自研 16 线程并发流解密引擎，全球主流社媒短视频、海内外长剧集、高码率切片原画一键极速抓取。",
    "showcase.search.btn": "查询全部支持网站名录 (可搜索 1,200+ 站点)",
    "showcase.more": "+ 1,200 更多平台",
    "modal.platforms.title": "🔍 支持网站全量查询名录",
    "modal.platforms.subtitle": "收录全球 1,200+ 主流媒体、社交平台与自研解密站点，输入关键字即可实时筛选",
    "modal.search.placeholder": "搜索支持网站或域名（例如：YouTube, B站, TVer, TikTok, Twitter, SupJav...）",
    "modal.count.total": "共 {n}+ 站点",
    "modal.count.found": "找到 {n} 个站点",
    "modal.empty.title": "未找到匹配的预置名称",
    "modal.empty": "未找到匹配的预置名称，但 OmniVideoRip 内置全网 1,200+ 站点通用解析引擎，您可以直接粘贴视频链接进行智能嗅探与通用解析！",
    "modal.card.fill": "点击填入 {name} 网址",
    "modal.more": "已显示前 {max} 个结果（共 {n} 个），请输入更精确的关键字筛选...",
    "cat.all": "全部 (1,200+)",
    "cat.popular": "热门主流",
    "cat.social": "社交短视频",
    "cat.streaming": "流媒体/电视",
    "cat.japan": "日韩专区",
    "cat.audio": "音乐音频",
    "cat.adult": "成人正片解密",
    "platform.generic": "全网通用解析",
    // History
    "history.eyebrow": "RECENT COMPLETED",
    "history.title": "历史记录",
    "history.clear": "清空记录",
    "history.default.filename": "下载视频.mp4",
    // Footer
    "footer.text": "OmniVideoRip Desktop Client © 2026 · 全网视频极速抓取平台",
    // AdSense
    "ad.top": "Google AdSense 广告展示位 (TOP BANNER - 728x90 / 响应式)",
    "ad.bottom": "Google AdSense 广告展示位 (BOTTOM BANNER - 728x90 / 响应式)",
    // Alerts
    "alert.analyze.fail": "解析视频失败: {err}",
    "alert.cookie.fail": "设置 Cookies 失败: {err}",
    "yt.modal.title": "🍪 YouTube 人机验证与导入 cookies.txt 指南",
    "yt.modal.subtitle": "当前代理节点触发了 YouTube 风控拦截 · 导入登录态 cookies.txt 即可解决",
    "yt.modal.banner": "因为 Windows 版 Chrome/Edge 正在运行时会锁定并加密数据库，直接读取浏览器极易报错。使用浏览器扩展导出一次 cookies.txt 文本文件是最稳定、免关浏览器的解法：",
    "yt.modal.badge": "⭐ 三步完成设置 (导入一次即可长期记住路径)",
    "yt.modal.s1": "在 Chrome / Edge 安装免费扩展 Get cookies.txt LOCALLY，并在浏览器“扩展管理 → 详情”里打开【在无痕模式下启用】。",
    "yt.modal.s2": "新开一个【无痕/隐私窗口】登录 YouTube (youtube.com)，点扩展图标 → Export 保存 cookies.txt 到固定目录；完成后直接点右上角 ✕ 关闭无痕窗口（切勿点退出登录，普通窗口导出极易因后台 Cookie 轮换快速失效）。",
    "yt.modal.s3": "点击下方【选择并导入 cookies.txt】选中刚刚保存的文件，完成后重新点击“解析画质”或切换一个干净的海外代理节点重试。",
    "yt.modal.btn_ext": "1. 打开 Get cookies.txt LOCALLY 扩展商店",
    "yt.modal.btn_import": "2. 选择并导入 cookies.txt",
    "alert.download.fail": "创建下载任务失败: {err}",
    "alert.batch.empty": "请至少输入一个视频播放页面链接！",
    "alert.batch.fail": "批量提交任务失败: {err}",
    "alert.copy.ok": "文件路径已成功复制到剪贴板！",
    // Dynamic states
    "analyzing": "正在解析画质...",
    "joining.queue": "正在加入下载队列...",
    "download.error": "下载遇到异常",
    "download.starting": "正在建立视频流连接...",
    "download.queued.msg": "排队等待中...",
    "download.starting.multi": "开始极速多线程下载...",
    // Title
    "page.title": "OmniVideoRip | 全网视频极速抓取器",
    "page.meta.description": "OmniVideoRip 全能视频抓取器。支持 YouTube、Bilibili、GGJav、MissAV、TikTok、X (Twitter)、Instagram 等 1,200+ 站点的高清音视频本地极速提取与多任务批量排队下载。",
    // Platform name for resolution meta
    "res.meta": "{platform} · 时长: {duration}",
    "res.duration.unknown": "未知",
    "res.title.unknown": "未知视频标题",
    // Video meta mock
    "mock.title": "示例全网视频标题",
    // SupJav Modal & Tutorial
    "supjav.guide.badge": "🎯 自动抓流",
    "supjav.guide.title": "打开免 F12 自动抓流窗口，自动捕获任意网页的 .m3u8 视频流",
    "supjav.modal.title": "⚡ SupJav 自动抓流与验证指引",
    "supjav.modal.subtitle": "免 F12 自动捕获 .m3u8 播放流 · 支持独立窗口验证后自动回填",
    "supjav.modal.banner": "SupJav 全站受 Cloudflare Turnstile 人机验证保护且播放线路经过动态混淆。推荐使用下方【打开窗口自动抓流】，完成验证并点击播放后即可自动捕获 .m3u8 并开启 16 线程满速下载：",
    "cf.modal.title": "🛡️ {site} 防爬拦截与自动抓流",
    "cf.modal.subtitle": "免 F12 自动捕获 .m3u8 播放流 · 验证并点播后自动回填",
    "cf.modal.banner": "{site} 当前开启了 Cloudflare 人机验证或防爬保护，常规后台请求会被拦截。点击下方【打开窗口自动抓流】，只需在弹出窗口内完成验证并点击播放，软件会自动捕获 .m3u8 真实视频流并回填下载：",
    "sniff.modal.title": "🎯 {site} 自动抓流嗅探",
    "sniff.modal.subtitle": "免 F12 自动监听网页 .m3u8 播放流 · 点击播放后自动回填",
    "sniff.modal.banner": "常规解析暂未直接提取到 {site} 的视频源（可能需要点击播放或由前端脚本动态加载）。点击下方【打开窗口自动抓流】，在弹出窗口中点击视频播放，软件会自动捕获 .m3u8 并回填开启 16 线程下载：",
    "supjav.modal.m1.badge": "⭐ 推荐方案：浏览器按 F12 提取 .m3u8 视频流 (100% 成功)",
    "supjav.modal.m1.title": "四步快速获取真实 .m3u8 播放流地址",
    "supjav.modal.m1.s1": "点击下方【1. 在浏览器中打开视频页】，手动勾选一次 Cloudflare “确认您是人类”复选框。",
    "supjav.modal.m1.s2": "在浏览器页面按下键盘 F12（或右键页面选择“检查 / Inspect”），点击顶部【Network (网络)】标签，在过滤框中输入 m3u8。",
    "supjav.modal.m1.s3": "点击网页中的视频播放按钮（若列表为空可按 F5 刷新后再点播放），列表中会出现 .m3u8 条目（如 master.m3u8 / index.m3u8）。",
    "supjav.modal.m1.s4": "右键该 .m3u8 条目 → 选择【复制 (Copy) → 复制链接地址 (Copy URL)】，随后点击下方【2. 读取剪贴板 .m3u8 并下载】即可 16 线程极速直下！",
    "supjav.modal.m1.btn_open": "启动独立小窗口打开",
    "supjav.modal.m1.btn_clip": "2. 读取剪贴板 .m3u8 并下载",
    "supjav.modal.m2.badge": "⚡ 手动粘贴：直接输入 .m3u8 链接或 cURL 命令",
    "supjav.modal.m2.title": "粘贴从 F12 Network 复制的 .m3u8 地址",
    "supjav.modal.m2.desc": "您也可以将从 F12 网络面板复制的 .m3u8 链接（或 Copy as cURL 命令）直接粘贴到下方输入框：",
    "supjav.modal.m2.ph": "在此粘贴 F12 抓取的 https://.../master.m3u8 链接或 cURL...",
    "supjav.modal.m2.btn": "🚀 立即解析下载",
    "supjav.modal.btn_browser": "1. 在浏览器中打开视频页",
    "supjav.modal.btn_close": "我知道了，返回主界面",
    "supjav.clip.success": "✅ 已成功从剪贴板识别到 .m3u8 视频流地址，正在解析并准备下载...",
    "supjav.clip.empty": "⚠️ 剪贴板中未检测到 .m3u8 链接。请在浏览器按 F12 -> Network -> 搜索 m3u8 -> 右键复制 .m3u8 链接地址后再试！",
    "supjav.window.opened": "🌐 已打开视频页！请完成人机验证后按 F12 -> Network -> 筛选 m3u8 -> 播放视频并右键复制 .m3u8 链接地址。",
    // Delete Task Confirmation
    "confirm.delete.title": "🗑️ 删除任务确认",
    "confirm.delete.message": "确定要删除该下载任务吗？",
    "confirm.delete.subtext": "⚠️ 该操作将同时清理未完成的临时分片与下载缓存，释放磁盘空间。",
    "confirm.delete.cancel": "取消",
    "confirm.delete.ok": "确认删除并清理缓存",
    "clear.queue.title": "🧹 清空队列与缓存",
    "clear.queue.message": "当前队列中有 {n} 个等待中或下载到一半（已暂停）的任务。正在下载中的任务不会被清空，请选择操作：",
    "clear.queue.subtext": "⚠️ “清空全部队列与缓存”会移除所有暂停/排队任务及其断点缓存；“仅清空已完成/失败”会保留未完成的下载进度。",
    "clear.queue.cancel": "取消",
    "clear.queue.done_only": "仅清空已完成/失败",
    "clear.queue.all": "清空全部队列与缓存",
    "sniff.card.badge": "🚀 推荐方案：自动抓流嗅探（无需按 F12 / 复制粘贴）",
    "sniff.card.title": "后台自动监听 .m3u8 播放流并自动回填",
    "sniff.card.desc": "软件通过浏览器调试协议自动监听网络里的 .m3u8 请求。遇到需要点人机验证或点播放的页面，点击【打开窗口自动抓流】，只需在窗口中点一下验证/播放，抓到地址会自动关窗并回填下载：",
    "sniff.btn.window": "1. 打开窗口自动抓流（免 F12）",
    "sniff.btn.headless": "2. 后台静默自动抓流",
    "sniff.btn.cancel": "⏹️ 监听中... 点击取消",
    "sniff.status.window": "🎯 已打开独立监听窗口！页面加载后将自动滚动并尝试静音起播（如遇人机验证请先手动勾选；若未自动起播也可手动点播放或切线路），捕获流地址后自动回填...",
    "sniff.status.headless": "⚡ 正在后台静默加载页面并自动监听 .m3u8 请求（约 5~15 秒）...",
    "sniff.status.success": "✅ 已自动捕获 .m3u8 视频流，正在返回主界面解析画质！",
    "sniff.status.challenge": "🛡️ 检测到站点开启了人机验证，无法后台静默抓取。请点击上方【打开窗口自动抓流】手动勾选一次验证并播放，抓到地址会自动回填。",
    "sniff.status.failed": "⚠️ 自动抓流未成功: {err}",
    "confirm.delete.prompt": "确定要删除该下载任务吗？该操作将同时清理未完成的临时分片与下载缓存文件。",
  },

  en: {
    "brand.tagline": "Universal Video Extraction Platform",
    "lang.auto": "🌐 Auto (System)",
    "mode.single": "🔗 Single URL",
    "mode.batch": "📋 Batch Multi-URL Queue",
    "mode.hint.single": "Paste a single video page URL to auto-analyze available resolutions",
    "mode.hint.single.active": "Single video analysis mode enabled. Enter one URL to quickly extract and choose resolution.",
    "mode.hint.batch.active": "Batch multi-URL queue mode enabled. Supports cross-platform mixed input with per-platform concurrent extraction.",
    "input.placeholder": "Paste any video URL here (e.g. YouTube, Bilibili, TikTok, X, MissAV, GGJav...)",
    "input.paste": "📋 Paste",
    "input.paste.title": "Paste from clipboard",
    "input.detect.auto": "Auto Detect",
    "btn.analyze": "Analyze",
    "batch.placeholder": "Paste multiple video URLs, one per line (or space-separated). Example:\nhttps://www.youtube.com/watch?v=HlLx7oE7q3I\nhttps://missav.live/dm26/ja/jac-082\nhttps://www.bilibili.com/video/BV1xx411c7mD",
    "batch.paste": "📋 Paste URLs from Clipboard",
    "batch.clear": "Clear List",
    "batch.quality.label": "Quality:",
    "batch.quality.best": "Best Quality (Recommended)",
    "batch.quality.audio": "Audio Only (MP3)",
    "batch.submit": "Start Batch Download",
    "path.label": "📁 Save to:",
    "path.placeholder": "Select or enter video save path",
    "path.browse": "Browse 📁",
    "path.browse.short": "Change",
    "cookie.label": "🍪 Session Cookies:",
    "cookie.status.none": "No cookies.txt loaded (only needed if YouTube asks for bot check)",
    "cookie.status.short.none": "Cookies",
    "cookie.status.loaded": "Loaded: {file}",
    "cookie.help.btn": "❓ How to export",
    "cookie.clear.btn": "Clear",
    "cookie.browse": "Import cookies.txt 📄",
    "cookie.browse.short": "Import",
    "hls.normalize.label": "🎞️ Mixed-Res HLS:",
    "hls.normalize.desc.off": "Warn only when mixed resolutions are found; keep instant lossless remux",
    "hls.normalize.desc.on": "Auto re-encode mixed-resolution segments to constant max quality (GPU preferred)",
    "hls.normalize.toggle": "Auto-unify resolution",
    "hls.normalize.toggle.short": "Unify Res",
    "hls.normalize.title": "When HLS segments mix resolutions (e.g. 480p fallback inside 720p), re-encode via FFmpeg (GPU hardware encoder preferred) to a constant resolution; normal streams still remux losslessly in seconds",
    "res.loading.title": "Loading video title...",
    "res.label": "🎯 Select download quality / resolution:",
    "res.close": "✕ Close",
    "res.confirm": "Start Download",
    "res.best": "Best Quality",
    "res.best.note": "Auto-merge highest video + best audio track (Recommended)",
    "res.best.note.short": "Auto-mux best video and audio tracks",
    "res.original": "Original",
    "active.title": "⚡ Downloading",
    "active.badge": "{n} active",
    "active.pause": "⏸️ Pause",
    "active.delete": "🗑️ Delete",
    "active.delete.title": "Delete task and clear cache",
    "active.msg.default": "Downloading segments and data...",
    "queue.title": "Current Queue",
    "queue.badge": "{n} tasks",
    "queue.waiting": "⏳ Waiting: {n}",
    "queue.failed": "❌ Failed: {n}",
    "queue.done": "✅ Done: {n}",
    "queue.clear": "Clear Queue & Cache 🧹",
    "queue.status.queued": "⏳ Queued",
    "queue.status.paused": "⏸️ Paused",
    "queue.status.failed": "❌ Failed",
    "queue.status.completed": "✅ Completed",
    "queue.resume": "▶️ Resume",
    "queue.copy.path": "📋 Copy Path",
    "queue.error.prefix": "⚠️ Error: ",
    "queue.file.prefix": "📂 File: ",
    "queue.file.saved": "Saved locally",
    "queue.waiting.msg": "Waiting for available slot...",
    "update.ytdlp.title": "🔄 Updating yt-dlp engine...",
    "update.app.btn": "🔄 Check Update",
    "update.app.btn.title": "Check and hot-update the desktop client (SHA-256 verified, avoids SmartScreen warnings)",
    "update.app.auto": "Auto-check",
    "update.app.auto.title": "Automatically check GitHub Releases on startup",
    "update.app.badge": "NEW",
    "update.app.available": "OmniVideoRip v{ver} is available — one-click verified update & restart",
    "update.app.install": "⬆️ Update to v{ver}",
    "update.app.install.now": "⬆️ Update & Restart",
    "update.app.notes": "Release Notes",
    "update.app.title": "🔄 Updating OmniVideoRip...",
    "update.app.checking": "🔄 Checking for app updates...",
    "update.app.latest": "✅ Up to date (v{ver})",
    "update.app.restarting": "✅ v{ver} installed, restarting now...",
    "update.app.retry": "🔄 Retry Update",
    "update.ytdlp.checking": "🔄 Checking yt-dlp version...",
    "update.ytdlp.btn": "🔄 Update yt-dlp",
    "update.ytdlp.btn.title": "Check and update yt-dlp parser engine (frequent anti-scrape updates)",
    "update.ytdlp.done": "✅ yt-dlp updated successfully!",
    "update.ytdlp.retry": "🔄 Retry Update",
    "update.ffmpeg.title": "🔄 Updating FFmpeg...",
    "update.ffmpeg.checking": "🔄 Checking FFmpeg...",
    "update.ffmpeg.btn": "🔄 Update ffmpeg",
    "update.ffmpeg.btn.title": "Check and update ffmpeg component (A/V merge library, rarely needs updating)",
    "update.ffmpeg.done": "✅ FFmpeg updated successfully!",
    "update.ffmpeg.retry": "🔄 Retry Update",
    "update.checking.btn": "⏳ Checking...",
    "update.connecting": "Connecting to GitHub to compare versions...",
    "update.downloading": "Downloading...",
    "update.from.github": "Fetching latest version from GitHub...",
    "update.ffmpeg.detecting": "Detecting FFmpeg runtime...",
    "update.fail": "❌ Update failed: {err}",
    "update.ffmpeg.fail": "❌ FFmpeg update failed: {err}",
    "update.fail.timeout": "Network connection timed out",
    "ver.app.label": "App",
    "ver.ytdlp.label": "yt-dlp",
    "ver.ffmpeg.label": "ffmpeg",
    "ver.loading": "Loading...",
    "ver.ytdlp.missing": "Not installed (click update)",
    "ver.ffmpeg.missing": "Not installed (click update)",
    // Platforms Ecosystem & Showcase
    "showcase.eyebrow": "1,200+ PLATFORMS POWERED BY UNIVERSAL & NATIVE ENGINES",
    "showcase.title": "Over 1,200 Supported Video & Social Sites",
    "showcase.subtitle": "Powered by a universal extraction ecosystem covering 1,200+ sites and our proprietary 16-thread stream decryption engine. Download short videos, full series, and high-bitrate HLS streams at full speed.",
    "showcase.search.btn": "Browse All Supported Sites (Search 1,200+ Sites)",
    "showcase.more": "+ 1,200 More Sites",
    "modal.platforms.title": "🔍 Supported Sites Directory",
    "modal.platforms.subtitle": "Over 1,200 mainstream video sites, social media, and native decryption platforms. Type keywords to filter instantly.",
    "modal.search.placeholder": "Search supported sites or domains (e.g., YouTube, Bilibili, TVer, TikTok, Twitter, SupJav...)",
    "modal.count.total": "{n}+ Sites Total",
    "modal.count.found": "{n} Sites Found",
    "modal.empty.title": "No Matching Preset Found",
    "modal.empty": "No exact presets found, but OmniVideoRip includes the universal 1,200+ site extractor engine. Simply paste your video URL to parse and download!",
    "modal.card.fill": "Click to fill {name} URL",
    "modal.more": "Showing first {max} of {n} results. Type a more specific keyword to narrow down...",
    "cat.all": "All (1,200+)",
    "cat.popular": "Popular",
    "cat.social": "Shorts & Social",
    "cat.streaming": "Streaming & TV",
    "cat.japan": "Japan & Asia",
    "cat.audio": "Audio & Music",
    "cat.adult": "Adult Decryptors",
    "platform.generic": "Universal Parser",
    "history.eyebrow": "RECENT COMPLETED",
    "history.title": "History",
    "history.clear": "Clear History",
    "history.default.filename": "downloaded_video.mp4",
    "footer.text": "OmniVideoRip Desktop Client © 2026 · Universal Video Extraction Platform",
    "ad.top": "Google AdSense Ad Slot (TOP BANNER - 728x90 / Responsive)",
    "ad.bottom": "Google AdSense Ad Slot (BOTTOM BANNER - 728x90 / Responsive)",
    "alert.analyze.fail": "Failed to analyze video: {err}",
    "alert.cookie.fail": "Failed to update cookie settings: {err}",
    "yt.modal.title": "🍪 YouTube Bot Check & cookies.txt Import Guide",
    "yt.modal.subtitle": "Current proxy node triggered YouTube bot protection · Import cookies.txt to authenticate",
    "yt.modal.banner": "On Windows, Chrome and Edge lock and encrypt their cookie databases while running. Exporting a Netscape cookies.txt file once via a browser extension is the cleanest workaround without closing your browser:",
    "yt.modal.badge": "⭐ 3 Simple Steps (Saved automatically after import)",
    "yt.modal.s1": "Install 'Get cookies.txt LOCALLY' in Chrome/Edge and enable 'Allow in Incognito / InPrivate' in its extension settings.",
    "yt.modal.s2": "Open an Incognito/InPrivate window, sign in to youtube.com, click the extension → Export to save cookies.txt, then simply close that incognito window (do NOT sign out; exporting from a normal window often expires quickly due to YouTube cookie rotation).",
    "yt.modal.s3": "Click [Select & Import cookies.txt] below, choose your saved file, and retry parsing—or switch to a cleaner proxy node.",
    "yt.modal.btn_ext": "1. Open Extension Store Page",
    "yt.modal.btn_import": "2. Select & Import cookies.txt",
    "alert.download.fail": "Failed to create download task: {err}",
    "alert.batch.empty": "Please enter at least one video URL!",
    "alert.batch.fail": "Failed to submit batch tasks: {err}",
    "alert.copy.ok": "File path copied to clipboard!",
    "analyzing": "Analyzing...",
    "joining.queue": "Adding to download queue...",
    "download.error": "Download encountered an error",
    "download.starting": "Establishing video stream connection...",
    "download.queued.msg": "Queued, waiting...",
    "download.starting.multi": "Starting high-speed multi-thread download...",
    "page.title": "OmniVideoRip | Universal Video Extraction",
    "page.meta.description": "OmniVideoRip universal video extractor. Supports YouTube, Bilibili, GGJav, MissAV, TikTok, X (Twitter), Instagram and 1,200+ sites for HD local extraction and batch queue download.",
    "res.meta": "{platform} · Duration: {duration}",
    "res.duration.unknown": "Unknown",
    "res.title.unknown": "Unknown video title",
    "mock.title": "Sample Video Title",
    // SupJav Modal & Tutorial
    "supjav.guide.badge": "🎯 Auto-Sniff",
    "supjav.guide.title": "Open zero-F12 auto-capture window to sniff .m3u8 streams from any webpage",
    "supjav.modal.title": "⚡ SupJav Auto-Capture & Verification Guide",
    "supjav.modal.subtitle": "Zero-F12 .m3u8 Auto-Sniffing · Auto-fills right after verification & play",
    "supjav.modal.banner": "SupJav uses Cloudflare Turnstile and obfuscated stream players. Click 'Open Window & Auto-Capture' below, complete the check and click Play — OmniVideoRip will capture the .m3u8 URL automatically:",
    "cf.modal.title": "🛡️ {site} Anti-Bot & Auto Stream Capture",
    "cf.modal.subtitle": "Zero-F12 .m3u8 Auto-Sniffing · Auto-fills after verification & play",
    "cf.modal.banner": "{site} is protected by Cloudflare verification or anti-bot checks. Click 'Open Window & Auto-Capture' below, pass the check and click Play — the .m3u8 stream will be captured automatically:",
    "sniff.modal.title": "🎯 {site} Auto Stream Sniffer",
    "sniff.modal.subtitle": "Zero-F12 .m3u8 Network Listener · Auto-fills when video starts playing",
    "sniff.modal.banner": "Direct extraction did not find a stream on {site} (the player may load .m3u8 dynamically after clicking Play). Click 'Open Window & Auto-Capture' below, play the video, and OmniVideoRip will capture the .m3u8 automatically:",
    "supjav.modal.m1.badge": "⭐ Recommended: Press F12 in Browser to Grab .m3u8 Stream (100% Works)",
    "supjav.modal.m1.title": "4 Easy Steps to Extract the .m3u8 Stream URL",
    "supjav.modal.m1.s1": "Click '1. Open Video in Browser' below and check the Cloudflare 'Verify you are human' box.",
    "supjav.modal.m1.s2": "Press F12 on your keyboard (or right-click page -> Inspect), select the 'Network' tab at the top, and type 'm3u8' in the filter box.",
    "supjav.modal.m1.s3": "Click Play on the video (if no item appears, press F5 to refresh and click Play again) until an .m3u8 request (e.g. master.m3u8 / index.m3u8) shows up.",
    "supjav.modal.m1.s4": "Right-click the .m3u8 item -> Copy -> Copy URL, then click '2. Read Clipboard .m3u8 & Download' below for 16-thread full-speed download!",
    "supjav.modal.m1.btn_open": "Open in Standalone Window",
    "supjav.modal.m1.btn_clip": "2. Read Clipboard .m3u8 & Download",
    "supjav.modal.m2.badge": "⚡ Manual Paste: Paste .m3u8 URL or cURL Command",
    "supjav.modal.m2.title": "Paste .m3u8 Link Copied from F12 Network Tab",
    "supjav.modal.m2.desc": "You can also paste the .m3u8 link (or Copy as cURL command) copied from F12 Network directly below:",
    "supjav.modal.m2.ph": "Paste https://.../master.m3u8 link or cURL here...",
    "supjav.modal.m2.btn": "🚀 Parse & Download",
    "supjav.modal.btn_browser": "1. Open Video in Browser",
    "supjav.modal.btn_close": "Got It, Return",
    "supjav.clip.success": "✅ Detected .m3u8 stream URL from clipboard, starting analysis...",
    "supjav.clip.empty": "⚠️ No .m3u8 link found in clipboard. Please press F12 -> Network -> filter 'm3u8' -> right-click and Copy URL first!",
    "supjav.window.opened": "🌐 Video page opened! Complete verification, press F12 -> Network -> filter 'm3u8', play the video, and copy the .m3u8 URL.",
    // Delete Task Confirmation
    "confirm.delete.title": "🗑️ Confirm Task Deletion",
    "confirm.delete.message": "Are you sure you want to delete this download task?",
    "confirm.delete.subtext": "⚠️ This will also remove any incomplete segment and cache files to free disk space.",
    "confirm.delete.cancel": "Cancel",
    "confirm.delete.ok": "Delete & Clear Cache",
    "clear.queue.title": "🧹 Clear Queue & Cache",
    "clear.queue.message": "There are {n} queued or paused (in-progress) task(s) in the queue. Active downloads will NOT be interrupted. Choose how to clear:",
    "clear.queue.subtext": "⚠️ 'Clear All Queue & Cache' removes paused/queued tasks and their resume caches; 'Completed & Failed Only' preserves partial downloads.",
    "clear.queue.cancel": "Cancel",
    "clear.queue.done_only": "Completed & Failed Only",
    "clear.queue.all": "Clear All Queue & Cache",
    "sniff.card.badge": "🚀 Recommended: Auto Stream Sniffer (No F12 Needed)",
    "sniff.card.title": "Automatically Capture .m3u8 Stream & Headers",
    "sniff.card.desc": "OmniVideoRip listens to network .m3u8 requests via DevTools protocol automatically. Click 'Open Window & Auto-Capture', pass any check or click Play, and the stream URL will auto-fill as soon as it loads:",
    "sniff.btn.window": "1. Open Window & Auto-Capture (No F12)",
    "sniff.btn.headless": "2. Silent Background Capture",
    "sniff.btn.cancel": "⏹️ Listening... Click to Cancel",
    "sniff.status.window": "🎯 Capture window opened! It will auto-scroll and try muted playback once loaded (pass any human verification manually; you can also click Play or switch servers manually)...",
    "sniff.status.headless": "⚡ Silently loading page in background to capture .m3u8 stream (5-15s)...",
    "sniff.status.success": "✅ .m3u8 stream captured automatically! Returning to analyze quality...",
    "sniff.status.challenge": "🛡️ Human verification detected; silent capture stopped. Click 'Open Window & Auto-Capture' above to complete verification and auto-capture.",
    "sniff.status.failed": "⚠️ Auto-capture did not succeed: {err}",
    "confirm.delete.prompt": "Are you sure you want to delete this download task? This will also remove any incomplete segment and cache files.",
  },

  ja: {
    "brand.tagline": "全ネット動画高速ダウンロードプラットフォーム",
    "lang.auto": "🌐 自動 (システム言語)",
    "mode.single": "🔗 単一リンクダウンロード",
    "mode.batch": "📋 一括マルチリンクキュー",
    "mode.hint.single": "動画ページURLを貼り付けて、利用可能な解像度を自動分析",
    "mode.hint.single.active": "単一動画解析モードが有効です。URLを入力して解像度を自由に選択できます。",
    "mode.hint.batch.active": "一括マルチURLキューモードが有効です。クロスプラットフォーム混合入力をサポートし、プラットフォーム別に並行抽出します。",
    "input.placeholder": "任意の動画URLをここに貼り付け (YouTube, Bilibili, TikTok, X, MissAV, GGJav...)",
    "input.paste": "📋 貼付",
    "input.paste.title": "クリップボードから貼り付け",
    "input.detect.auto": "自動検出",
    "btn.analyze": "画質解析",
    "batch.placeholder": "複数の動画URLを貼り付け（1行に1リンク、またはスペース区切り）。例：\nhttps://www.youtube.com/watch?v=HlLx7oE7q3I\nhttps://missav.live/dm26/ja/jac-082\nhttps://www.bilibili.com/video/BV1xx411c7mD",
    "batch.paste": "📋 クリップボードから複数URL貼付",
    "batch.clear": "リストをクリア",
    "batch.quality.label": "画質:",
    "batch.quality.best": "最高画質 (推奨)",
    "batch.quality.audio": "音声のみ (MP3)",
    "batch.submit": "一括ダウンロード開始",
    "path.label": "📁 保存先:",
    "path.placeholder": "動画の保存パスを選択または入力",
    "path.browse": "フォルダ変更 📁",
    "path.browse.short": "変更",
    "cookie.label": "🍪 ログイン Cookies:",
    "cookie.status.none": "cookies.txt 未読込 (YouTube ボット検証時のみ必要)",
    "cookie.status.short.none": "Cookies",
    "cookie.status.loaded": "読込済み: {file}",
    "cookie.help.btn": "❓ 書き出し方法",
    "cookie.clear.btn": "解除",
    "cookie.browse": "cookies.txt を読み込む 📄",
    "cookie.browse.short": "読込",
    "hls.normalize.label": "🎞️ 混在解像度 HLS:",
    "hls.normalize.desc.off": "解像度混在を検出時は通知のみ（高速な無劣化結合を維持）",
    "hls.normalize.desc.on": "解像度混在を検出時は最高解像度に自動再エンコード（GPU優先）",
    "hls.normalize.toggle": "解像度を自動統一",
    "hls.normalize.toggle.short": "解像度統一",
    "hls.normalize.title": "HLS セグメントに異なる解像度が混在する場合（720p 内に 480p が混入等）、FFmpeg（GPU ハードウェアエンコード優先）で一定の最高解像度に再エンコードします。通常動画は無劣化のまま高速結合されます",
    "res.loading.title": "動画タイトルを読み込み中...",
    "res.label": "🎯 ダウンロード画質 / 解像度を選択:",
    "res.close": "✕ 閉じる",
    "res.confirm": "ダウンロード開始",
    "res.best": "最高画質 (Best Quality)",
    "res.best.note": "最高画質と最適音声トラックを自動マージ (推奨)",
    "res.best.note.short": "最適な映像・音声トラックを自動ミックス",
    "res.original": "オリジナル",
    "active.title": "⚡ ダウンロード中",
    "active.badge": "{n} 件実行中",
    "active.pause": "⏸️ 一時停止",
    "active.delete": "🗑️ 削除",
    "active.delete.title": "タスクを削除してキャッシュをクリア",
    "active.msg.default": "セグメントとデータをダウンロード中...",
    "queue.title": "現在のキュー",
    "queue.badge": "{n} 件のタスク",
    "queue.waiting": "⏳ 待機中: {n}",
    "queue.failed": "❌ 失敗: {n}",
    "queue.done": "✅ 完了: {n}",
    "queue.clear": "キューとキャッシュをクリア 🧹",
    "queue.status.queued": "⏳ キュー待機中",
    "queue.status.paused": "⏸️ 一時停止中",
    "queue.status.failed": "❌ ダウンロード失敗",
    "queue.status.completed": "✅ ダウンロード完了",
    "queue.resume": "▶️ 再開",
    "queue.copy.path": "📋 パスをコピー",
    "queue.error.prefix": "⚠️ エラー: ",
    "queue.file.prefix": "📂 ファイル: ",
    "queue.file.saved": "ローカルに保存済み",
    "queue.waiting.msg": "空きスロットを待機中...",
    "update.ytdlp.title": "🔄 yt-dlp エンジンを更新中...",
    "update.app.btn": "🔄 更新確認",
    "update.app.btn.title": "本体を確認してワンクリック更新（SHA-256 検証済み・SmartScreen 警告を回避）",
    "update.app.auto": "自動確認",
    "update.app.auto.title": "起動時に GitHub リリースを自動確認",
    "update.app.badge": "NEW",
    "update.app.available": "新バージョン v{ver} が利用可能です（ワンクリック更新＆再起動）",
    "update.app.install": "⬆️ v{ver} に更新",
    "update.app.install.now": "⬆️ 今すぐ更新して再起動",
    "update.app.notes": "リリースノート",
    "update.app.title": "🔄 アプリ本体を更新中...",
    "update.app.checking": "🔄 アプリの更新を確認中...",
    "update.app.latest": "✅ 最新版です (v{ver})",
    "update.app.restarting": "✅ v{ver} の更新完了、再起動しています...",
    "update.app.retry": "🔄 再試行",
    "update.ytdlp.checking": "🔄 yt-dlp バージョンを確認中...",
    "update.ytdlp.btn": "🔄 yt-dlp 更新",
    "update.ytdlp.btn.title": "yt-dlp パーサーエンジンを確認・更新 (動画サイトのアンチスクレイプ対策に頻繁に更新)",
    "update.ytdlp.done": "✅ yt-dlp の更新に成功しました！",
    "update.ytdlp.retry": "🔄 再試行",
    "update.ffmpeg.title": "🔄 FFmpeg を更新中...",
    "update.ffmpeg.checking": "🔄 FFmpeg を確認中...",
    "update.ffmpeg.btn": "🔄 ffmpeg 更新",
    "update.ffmpeg.btn.title": "ffmpeg コンポーネントを確認・更新 (通常は更新不要)",
    "update.ffmpeg.done": "✅ FFmpeg の更新に成功しました！",
    "update.ffmpeg.retry": "🔄 再試行",
    "update.checking.btn": "⏳ 確認中...",
    "update.connecting": "GitHub 公式ソースに接続してバージョンを比較中...",
    "update.downloading": "ダウンロード中...",
    "update.from.github": "GitHub 公式ソースから最新版を取得中...",
    "update.ffmpeg.detecting": "FFmpeg ランタイムを検出中...",
    "update.fail": "❌ 更新に失敗: {err}",
    "update.ffmpeg.fail": "❌ FFmpeg 更新に失敗: {err}",
    "update.fail.timeout": "ネットワーク接続タイムアウト",
    "ver.app.label": "アプリ",
    "ver.ytdlp.label": "yt-dlp",
    "ver.ffmpeg.label": "ffmpeg",
    "ver.loading": "読込中...",
    "ver.ytdlp.missing": "未インストール (更新をクリック)",
    "ver.ffmpeg.missing": "未インストール (更新をクリック)",
    // Platforms Ecosystem & Showcase
    "showcase.eyebrow": "1,200+ PLATFORMS POWERED BY UNIVERSAL & NATIVE ENGINES",
    "showcase.title": "世界中の主要動画・SNSプラットフォームに対応",
    "showcase.subtitle": "1,200以上のサイトを網羅する汎用抽出エンジンと独自開発の 16スレッド並行 HLS 復号エンジンを搭載。世界中の主要 SNS ショート動画から長編ドラマ、高画質配信までワンクリックで最高速保存。",
    "showcase.search.btn": "全対応サイト一覧・検索 (1,200以上のサイトを検索)",
    "showcase.more": "+ 1,200 以上のサイト",
    "modal.platforms.title": "🔍 対応動画サイト検索ディレクトリ",
    "modal.platforms.subtitle": "世界中の 1,200 以上の主要配信・SNS・独自復号サイトを収録。キーワード入力で瞬時に検索できます。",
    "modal.search.placeholder": "対応サイト名やドメインで検索（例：YouTube, Bilibili, TVer, TikTok, Twitter, SupJav...）",
    "modal.count.total": "全 {n}+ サイト",
    "modal.count.found": "{n} 件のサイト",
    "modal.empty.title": "一致するプリセットが見つかりません",
    "modal.empty": "完全一致するプリセットは見つかりませんでしたが、OmniVideoRip は 1,200 以上のサイトに対応した汎用解析エンジンを搭載しています。動画リンクを貼り付けるだけで自動解析・ダウンロードが可能です！",
    "modal.card.fill": "クリックして {name} のURLを入力",
    "modal.more": "最初の {max} 件を表示中（全 {n} 件）。より具体的なキーワードで絞り込んでください...",
    "cat.all": "すべて (1,200+)",
    "cat.popular": "人気・主要",
    "cat.social": "ショート・SNS",
    "cat.streaming": "配信・テレビ",
    "cat.japan": "日本・アジア",
    "cat.audio": "音楽・音声",
    "cat.adult": "成人・独自復号",
    "platform.generic": "汎用パーサー",
    "history.eyebrow": "RECENT COMPLETED",
    "history.title": "履歴",
    "history.clear": "履歴をクリア",
    "history.default.filename": "ダウンロード動画.mp4",
    "footer.text": "OmniVideoRip Desktop Client © 2026 · 全ネット動画高速ダウンロード",
    "ad.top": "Google AdSense 広告スロット (TOP BANNER - 728x90 / レスポンシブ)",
    "ad.bottom": "Google AdSense 広告スロット (BOTTOM BANNER - 728x90 / レスポンシブ)",
    "alert.analyze.fail": "動画の解析に失敗: {err}",
    "alert.cookie.fail": "Cookies 設定の更新に失敗しました: {err}",
    "yt.modal.title": "🍪 YouTube ボット検証 & cookies.txt 導入ガイド",
    "yt.modal.subtitle": "現在のプロキシノードが YouTube により制限されました · cookies.txt を読み込んで認証してください",
    "yt.modal.banner": "Windows の Chrome / Edge は起動中に Cookie DB をロック・暗号化するため、拡張機能から cookies.txt を1回書き出して読み込む方法がブラウザを閉じずに使えて最も安定しています：",
    "yt.modal.badge": "⭐ 3ステップ設定 (1度読み込めばパスを記憶します)",
    "yt.modal.s1": "Chrome / Edge に「Get cookies.txt LOCALLY」を導入し、拡張機能の詳細設定で「シークレット モードでの実行を許可する」を有効にします。",
    "yt.modal.s2": "シークレットウィンドウで youtube.com にログインして Export で cookies.txt を保存し、ログアウトせずにそのままシークレットウィンドウを閉じます（通常ウィンドウでは Google の自動 Cookie ローテーションによりすぐ失効しやすくなります）。",
    "yt.modal.s3": "下の【cookies.txt を選択して読み込む】から保存したファイルを選び、再度解析するか別のプロキシノードをお試しください。",
    "yt.modal.btn_ext": "1. 拡張機能ストアを開く",
    "yt.modal.btn_import": "2. cookies.txt を選択して読み込む",
    "alert.download.fail": "ダウンロードタスクの作成に失敗: {err}",
    "alert.batch.empty": "少なくとも1つの動画URLを入力してください！",
    "alert.batch.fail": "一括タスクの送信に失敗: {err}",
    "alert.copy.ok": "ファイルパスをクリップボードにコピーしました！",
    "analyzing": "解析中...",
    "joining.queue": "ダウンロードキューに追加中...",
    "download.error": "ダウンロードエラーが発生",
    "download.starting": "動画ストリーム接続を確立中...",
    "download.queued.msg": "キュー待機中...",
    "download.starting.multi": "高速マルチスレッドダウンロードを開始...",
    "page.title": "OmniVideoRip | 全ネット動画高速ダウンロード",
    "page.meta.description": "OmniVideoRip 全機能動画ダウンローダー。YouTube、Bilibili、GGJav、MissAV、TikTok、X (Twitter)、Instagram 等 1,200+ サイトのHD動画をローカルに高速抽出・一括キューダウンロード。",
    "res.meta": "{platform} · 再生時間: {duration}",
    "res.duration.unknown": "不明",
    "res.title.unknown": "不明な動画タイトル",
    "mock.title": "サンプル動画タイトル",
    // SupJav Modal & Tutorial
    "supjav.guide.badge": "🎯 自動取得",
    "supjav.guide.title": "F12不要の自動取得ウィンドウを開き、任意のページから .m3u8 を自動検出します",
    "supjav.modal.title": "⚡ SupJav 自動取得 & 認証ガイド",
    "supjav.modal.subtitle": "F12不要の .m3u8 自動監視 · 認証・再生後に自動で取り込み",
    "supjav.modal.banner": "SupJav は Cloudflare Turnstile と動的プレーヤーで保護されています。下の「ウィンドウを開いて自動取得」を押し、認証と再生をクリックすると .m3u8 を自動取得します：",
    "cf.modal.title": "🛡️ {site} 認証対策 & 自動ストリーム取得",
    "cf.modal.subtitle": "F12不要の .m3u8 自動監視 · 認証・再生後に自動で取り込み",
    "cf.modal.banner": "{site} は Cloudflare 認証またはボット対策で保護されています。下の「ウィンドウを開いて自動取得」を押し、認証と再生をクリックするだけで .m3u8 を自動取得します：",
    "sniff.modal.title": "🎯 {site} 自動ストリーム取得",
    "sniff.modal.subtitle": "F12不要の .m3u8 自動監視 · 再生ボタンをクリックするだけで自動取り込み",
    "sniff.modal.banner": "{site} から直接動画ストリームを取得できませんでした（再生操作後に動的に .m3u8 が読み込まれる場合があります）。下の「ウィンドウを開いて自動取得」で動画を再生すると自動で取り込みます：",
    "supjav.modal.m1.badge": "⭐ 推奨方法: ブラウザで F12 を押して .m3u8 ストリームを取得 (100% 確実)",
    "supjav.modal.m1.title": "4ステップで .m3u8 ストリームURLを取得",
    "supjav.modal.m1.s1": "下の【1. ブラウザで動画ページを開く】をクリックし、Cloudflare の「人間であることを確認します」にチェックを入れます。",
    "supjav.modal.m1.s2": "キーボードの F12 キーを押す（または右クリック → 検証 / Inspect）と開発者ツールが開くので、上部の【Network (ネットワーク)】タブを選び、検索欄に m3u8 と入力します。",
    "supjav.modal.m1.s3": "動画の再生ボタンをクリックします（表示されない場合は F5 で再読み込みして再生）。一覧に .m3u8 項目（master.m3u8 / index.m3u8 等）が表示されます。",
    "supjav.modal.m1.s4": ".m3u8 項目を右クリック → 【コピー (Copy) → リンクのアドレスをコピー (Copy URL)】を選択し、下の【2. クリップボードの .m3u8 を読み取って保存】をクリックします！",
    "supjav.modal.m1.btn_open": "独立小ウィンドウで開く",
    "supjav.modal.m1.btn_clip": "2. クリップボードの .m3u8 を読み取って保存",
    "supjav.modal.m2.badge": "⚡ 手動貼り付け: .m3u8 URL または cURL を直接入力",
    "supjav.modal.m2.title": "F12 Network からコピーした .m3u8 リンクを貼り付け",
    "supjav.modal.m2.desc": "F12 ネットワークパネルからコピーした .m3u8 リンク（または Copy as cURL）を直接下に貼り付けることもできます：",
    "supjav.modal.m2.ph": "https://.../master.m3u8 リンクまたは cURL をここに貼り付け...",
    "supjav.modal.m2.btn": "🚀 解析してダウンロード",
    "supjav.modal.btn_browser": "1. ブラウザで動画ページを開く",
    "supjav.modal.btn_close": "閉じて戻る",
    "supjav.clip.success": "✅ クリップボードから .m3u8 ストリームURLを検出しました。解析を開始します...",
    "supjav.clip.empty": "⚠️ クリップボードに .m3u8 リンクが見つかりません。ブラウザで F12 -> Network -> m3u8 で検索し、URLをコピーしてからお試しください！",
    "supjav.window.opened": "🌐 動画ページを開きました！認証完了後、F12 -> Network -> m3u8 でフィルタし、動画を再生して .m3u8 URLをコピーしてください。",
    // Delete Task Confirmation
    "confirm.delete.title": "🗑️ タスク削除の確認",
    "confirm.delete.message": "このダウンロードタスクを削除してもよろしいですか？",
    "confirm.delete.subtext": "⚠️ 未完了のセグメントおよびダウンロードキャッシュも同時に削除されます。",
    "confirm.delete.cancel": "キャンセル",
    "confirm.delete.ok": "削除してキャッシュをクリア",
    "clear.queue.title": "🧹 キューとキャッシュをクリア",
    "clear.queue.message": "キュー内に待機中・一時停止中（途中までダウンロード済み）のタスクが {n} 件あります。ダウンロード中のタスクは影響を受けません。操作を選択してください：",
    "clear.queue.subtext": "⚠️「すべてクリア」は待機・一時停止中のタスクと途中キャッシュも削除します。「完了・失敗のみ」は途中経過を保持します。",
    "clear.queue.cancel": "キャンセル",
    "clear.queue.done_only": "完了・失敗のみクリア",
    "clear.queue.all": "すべてクリア（キャッシュ含む）",
    "sniff.card.badge": "🚀 おすすめ：自動ストリーム取得（F12 操作不要）",
    "sniff.card.title": "バックグラウンドで .m3u8 を自動監視・自動入力",
    "sniff.card.desc": "デバッグプロトコルで .m3u8 通信を自動監視します。「ウィンドウを開いて自動取得」を押し、認証や再生をクリックするだけで URL を自動取得して戻ります：",
    "sniff.btn.window": "1. ウィンドウを開いて自動取得（F12不要）",
    "sniff.btn.headless": "2. バックグラウンドでサイレント取得",
    "sniff.btn.cancel": "⏹️ 監視中... クリックで中止",
    "sniff.status.window": "🎯 監視ウィンドウを開きました！読み込み後に自動スクロール＆ミュート再生を試行します（人間確認がある場合は手動で完了してください）...",
    "sniff.status.headless": "⚡ バックグラウンドで .m3u8 をサイレント監視中（約 5〜15 秒）...",
    "sniff.status.success": "✅ .m3u8 ストリームを自動取得しました！画質解析を開始します...",
    "sniff.status.challenge": "🛡️ 人間確認（Cloudflare 等）を検出したためサイレント取得を中止しました。上の「ウィンドウを開いて自動取得」をご利用ください。",
    "sniff.status.failed": "⚠️ 自動取得に失敗しました: {err}",
    "confirm.delete.prompt": "このダウンロードタスクを削除してもよろしいですか？未完了のセグメントおよびダウンロードキャッシュも同時に削除されます。",
  },

  "zh-TW": {
    "brand.tagline": "全網影片極速擷取平台",
    "lang.auto": "🌐 自動 (系統語言)",
    "mode.single": "🔗 單連結下載",
    "mode.batch": "📋 批次多連結排隊下載",
    "mode.hint.single": "貼上單一影片頁面網址，自動分析可用解析度",
    "mode.hint.single.active": "單一影片極速分析模式已啟用。輸入單一連結即可快速擷取並自由選擇解析度。",
    "mode.hint.batch.active": "多影片批次排隊模式已啟用。支援多平台跨站混合輸入，每平台自動獨立並行擷取。",
    "input.placeholder": "在此貼上任意影片網址 (如 YouTube, Bilibili, TikTok, X, MissAV, GGJav...)",
    "input.paste": "📋 貼上",
    "input.paste.title": "一鍵貼上剪貼簿",
    "input.detect.auto": "自動識別",
    "btn.analyze": "解析畫質",
    "batch.placeholder": "在此貼上多個影片網址，每行一個連結（或空格分隔）。例如：\nhttps://www.youtube.com/watch?v=HlLx7oE7q3I\nhttps://missav.live/dm26/ja/jac-082\nhttps://www.bilibili.com/video/BV1xx411c7mD",
    "batch.paste": "📋 貼上剪貼簿多連結",
    "batch.clear": "清空列表",
    "batch.quality.label": "畫質:",
    "batch.quality.best": "最佳畫質 (推薦)",
    "batch.quality.audio": "僅音訊 (MP3)",
    "batch.submit": "開始批次下載",
    "path.label": "📁 下載儲存位置:",
    "path.placeholder": "選擇或輸入影片儲存路徑",
    "path.browse": "變更目錄 📁",
    "path.browse.short": "變更",
    "cookie.label": "🍪 登入態 Cookies:",
    "cookie.status.none": "未匯入 cookies.txt (僅 YouTube 風控攔截時需要)",
    "cookie.status.short.none": "Cookies",
    "cookie.status.loaded": "已載入: {file}",
    "cookie.help.btn": "❓ 如何匯出",
    "cookie.clear.btn": "清除",
    "cookie.browse": "匯入 cookies.txt 📄",
    "cookie.browse.short": "匯入",
    "hls.normalize.label": "🎞️ 變解析度 HLS 切片:",
    "hls.normalize.desc.off": "偵測到畫質混雜時僅提示，維持秒級無損合併",
    "hls.normalize.desc.on": "偵測到畫質混雜時自動重編碼統一最高解析度（優先顯卡硬編）",
    "hls.normalize.toggle": "自動統一解析度重編碼",
    "hls.normalize.toggle.short": "統一變解析度",
    "hls.normalize.title": "當 HLS 來源切片混雜不同解析度（如 720p 中混入 480p）時，自動呼叫 FFmpeg（優先顯卡硬編）統一重編碼為恆定最高解析度；正常影片仍秒級無損合併",
    "res.loading.title": "正在讀取影片標題...",
    "res.label": "🎯 請選擇下載畫質 / 解析度:",
    "res.close": "✕ 關閉",
    "res.confirm": "開始下載",
    "res.best": "最佳畫質 (Best Quality)",
    "res.best.note": "自動拼接最高畫質與最佳音軌 (推薦)",
    "res.best.note.short": "自動混流最優影片軌與音訊軌",
    "res.original": "原畫",
    "active.title": "⚡ 正在下載",
    "active.badge": "{n} 個進行中",
    "active.pause": "⏸️ 暫停",
    "active.delete": "🗑️ 刪除",
    "active.delete.title": "刪除任務並清理快取",
    "active.msg.default": "正在全力下載切片與資料...",
    "queue.title": "目前佇列",
    "queue.badge": "{n} 個任務",
    "queue.waiting": "⏳ 等待中: {n}",
    "queue.failed": "❌ 失敗: {n}",
    "queue.done": "✅ 已完成: {n}",
    "queue.clear": "清空佇列與快取 🧹",
    "queue.status.queued": "⏳ 排隊等待中",
    "queue.status.paused": "⏸️ 已暫停",
    "queue.status.failed": "❌ 下載失敗",
    "queue.status.completed": "✅ 下載完成",
    "queue.resume": "▶️ 繼續下載",
    "queue.copy.path": "📋 複製路徑",
    "queue.error.prefix": "⚠️ 錯誤: ",
    "queue.file.prefix": "📂 檔案: ",
    "queue.file.saved": "已儲存至本機",
    "queue.waiting.msg": "排隊等待空閒通道啟動...",
    "update.ytdlp.title": "🔄 正在更新 yt-dlp 解析引擎...",
    "update.ytdlp.checking": "🔄 正在偵測 yt-dlp 版本...",
    "update.app.btn": "🔄 檢查更新",
    "update.app.btn.title": "檢查並一鍵更新主程式（內建更新自動校驗 SHA-256，不再彈出 SmartScreen 警告）",
    "update.app.auto": "自動檢查",
    "update.app.auto.title": "啟動時自動檢查 GitHub 新版本",
    "update.app.badge": "NEW",
    "update.app.available": "發現主程式新版本 v{ver}，可一鍵熱更新並重啟（免 SmartScreen 提示）",
    "update.app.install": "⬆️ 更新到 v{ver}",
    "update.app.install.now": "⬆️ 立即更新並重啟",
    "update.app.notes": "查看說明",
    "update.app.title": "🔄 正在更新主程式...",
    "update.app.checking": "🔄 正在檢查主程式更新...",
    "update.app.latest": "✅ 已是最新版 (v{ver})",
    "update.app.restarting": "✅ v{ver} 更新完成，正在重啟進入新版...",
    "update.app.retry": "🔄 重試更新",
    "update.ytdlp.btn": "🔄 更新 yt-dlp",
    "update.ytdlp.btn.title": "檢查並更新 yt-dlp 解析引擎（針對各影片網站反爬蟲高頻更新）",
    "update.ytdlp.done": "✅ yt-dlp 官方元件更新成功！",
    "update.ytdlp.retry": "🔄 重試更新",
    "update.ffmpeg.title": "🔄 正在更新 FFmpeg 元件...",
    "update.ffmpeg.checking": "🔄 正在偵測 FFmpeg 元件...",
    "update.ffmpeg.btn": "🔄 更新 ffmpeg",
    "update.ffmpeg.btn.title": "檢查並更新 ffmpeg 元件（音影片合併庫，通常無需更新）",
    "update.ffmpeg.done": "✅ FFmpeg 元件更新成功！",
    "update.ffmpeg.retry": "🔄 重試更新",
    "update.checking.btn": "⏳ 偵測中...",
    "update.connecting": "正在連線 GitHub 官方源比對版本...",
    "update.downloading": "正在下載...",
    "update.from.github": "正在從 GitHub 官方源取得最新版本...",
    "update.ffmpeg.detecting": "正在偵測 FFmpeg 執行庫...",
    "update.fail": "❌ 更新失敗: {err}",
    "update.ffmpeg.fail": "❌ FFmpeg 更新失敗: {err}",
    "update.fail.timeout": "網路連線逾時",
    "ver.app.label": "主程式",
    "ver.ytdlp.label": "yt-dlp",
    "ver.ffmpeg.label": "ffmpeg",
    "ver.loading": "載入中...",
    "ver.ytdlp.missing": "未安裝 (需點擊更新)",
    "ver.ffmpeg.missing": "未安裝 (需點擊更新)",
    // Platforms Ecosystem & Showcase
    "showcase.eyebrow": "1,200+ PLATFORMS POWERED BY UNIVERSAL & NATIVE ENGINES",
    "showcase.title": "支援全網超千家影音與社群平台",
    "showcase.subtitle": "整合全網 1,200+ 網站解析生態與自研 16 執行緒並行串流解密核心，全球主流社群短影音、海內外長劇集、高碼率切片原畫一鍵極速下載。",
    "showcase.search.btn": "查詢全部支援網站名錄 (可搜尋 1,200+ 網站)",
    "showcase.more": "+ 1,200 更多平台",
    "modal.platforms.title": "🔍 支援網站全量查詢名錄",
    "modal.platforms.subtitle": "收錄全球 1,200+ 主流媒體、社群平台與自研解密網站，輸入關鍵字即可即時篩選",
    "modal.search.placeholder": "搜尋支援網站或網域（例如：YouTube, B站, TVer, TikTok, Twitter, SupJav...）",
    "modal.count.total": "共 {n}+ 網站",
    "modal.count.found": "找到 {n} 個網站",
    "modal.empty.title": "未找到相符的預置名稱",
    "modal.empty": "未找到相符的預置名稱，但 OmniVideoRip 內建全網 1,200+ 站點通用解析引擎，您可以直接貼上影片連結進行智慧嗅探與通用解析！",
    "modal.card.fill": "點擊填入 {name} 網址",
    "modal.more": "已顯示前 {max} 個結果（共 {n} 個），請輸入更精確的關鍵字篩選...",
    "cat.all": "全部 (1,200+)",
    "cat.popular": "熱門主流",
    "cat.social": "社群短影音",
    "cat.streaming": "串流媒體/電視",
    "cat.japan": "日韓專區",
    "cat.audio": "音樂音訊",
    "cat.adult": "成人正片解密",
    "platform.generic": "全網通用解析",
    "history.eyebrow": "RECENT COMPLETED",
    "history.title": "歷史紀錄",
    "history.clear": "清空紀錄",
    "history.default.filename": "下載影片.mp4",
    "footer.text": "OmniVideoRip Desktop Client © 2026 · 全網影片極速擷取平台",
    "ad.top": "Google AdSense 廣告展示位 (TOP BANNER - 728x90 / 響應式)",
    "ad.bottom": "Google AdSense 廣告展示位 (BOTTOM BANNER - 728x90 / 響應式)",
    "alert.analyze.fail": "解析影片失敗: {err}",
    "alert.cookie.fail": "設定 Cookies 失敗: {err}",
    "yt.modal.title": "🍪 YouTube 人機驗證與匯入 cookies.txt 指南",
    "yt.modal.subtitle": "目前代理節點觸發了 YouTube 風控攔截 · 匯入登入態 cookies.txt 即可解決",
    "yt.modal.banner": "由於 Windows 版 Chrome/Edge 執行時會鎖定並加密資料庫，直接讀取瀏覽器極易失敗。使用瀏覽器擴充功能匯出一次 cookies.txt 檔案是最穩定、免關閉瀏覽器的解法：",
    "yt.modal.badge": "⭐ 三步驟完成設定 (匯入一次即可長期記住路徑)",
    "yt.modal.s1": "在 Chrome / Edge 安裝免費擴充功能 Get cookies.txt LOCALLY，並在「擴充功能詳情」中開啟【在無痕模式下啟用】。",
    "yt.modal.s2": "開一個新的【無痕/隱私視窗】登入 YouTube (youtube.com)，點擴充圖示 → Export 儲存 cookies.txt；匯出後直接點右上角 ✕ 關閉無痕視窗即可（切勿點登出，一般視窗匯出容易因背景 Cookie 輪換快速失效）。",
    "yt.modal.s3": "點擊下方【選擇並匯入 cookies.txt】選中剛剛儲存的檔案，完成後重新點擊「解析畫質」或切換乾淨的海外代理節點重試。",
    "yt.modal.btn_ext": "1. 開啟 Get cookies.txt LOCALLY 商店",
    "yt.modal.btn_import": "2. 選擇並匯入 cookies.txt",
    "alert.download.fail": "建立下載任務失敗: {err}",
    "alert.batch.empty": "請至少輸入一個影片播放頁面連結！",
    "alert.batch.fail": "批次提交任務失敗: {err}",
    "alert.copy.ok": "檔案路徑已成功複製到剪貼簿！",
    "analyzing": "正在解析畫質...",
    "joining.queue": "正在加入下載佇列...",
    "download.error": "下載遇到異常",
    "download.starting": "正在建立影片串流連線...",
    "download.queued.msg": "排隊等待中...",
    "download.starting.multi": "開始極速多執行緒下載...",
    "page.title": "OmniVideoRip | 全網影片極速擷取器",
    "page.meta.description": "OmniVideoRip 全能影片擷取器。支援 YouTube、Bilibili、GGJav、MissAV、TikTok、X (Twitter)、Instagram 等 1,200+ 站點的高清音影片本地極速擷取與多任務批次排隊下載。",
    "res.meta": "{platform} · 時長: {duration}",
    "res.duration.unknown": "未知",
    "res.title.unknown": "未知影片標題",
    "mock.title": "範例全網影片標題",
    // SupJav Modal & Tutorial
    "supjav.guide.badge": "🎯 自動抓流",
    "supjav.guide.title": "開啟免 F12 自動抓流視窗，自動捕獲任意網頁的 .m3u8 影片流",
    "supjav.modal.title": "⚡ SupJav 自動抓流與驗證指引",
    "supjav.modal.subtitle": "免 F12 自動捕獲 .m3u8 播放流 · 支援獨立視窗驗證後自動回填",
    "supjav.modal.banner": "SupJav 全站受 Cloudflare Turnstile 人機驗證保護且播放線路經過動態混淆。推薦使用下方【開啟視窗自動抓流】，完成驗證並點擊播放後即可自動捕獲 .m3u8 並開啟 16 執行緒滿速下載：",
    "cf.modal.title": "🛡️ {site} 防爬攔截與自動抓流",
    "cf.modal.subtitle": "免 F12 自動捕獲 .m3u8 播放流 · 驗證並點播後自動回填",
    "cf.modal.banner": "{site} 目前開啟了 Cloudflare 人機驗證或防爬保護，常規後台請求會被攔截。點擊下方【開啟視窗自動抓流】，只需在彈出視窗內完成驗證並點擊播放，軟體會自動捕獲 .m3u8 真實影片串流並回填下載：",
    "sniff.modal.title": "🎯 {site} 自動抓流嗅探",
    "sniff.modal.subtitle": "免 F12 自動監聽網頁 .m3u8 播放流 · 點擊播放後自動回填",
    "sniff.modal.banner": "常規解析暫未直接提取到 {site} 的影片來源（可能需要點擊播放或由前端腳本動態載入）。點擊下方【開啟視窗自動抓流】，在彈出視窗中點擊影片播放，軟體會自動捕獲 .m3u8 並回填開啟 16 執行緒下載：",
    "supjav.modal.m1.badge": "⭐ 推薦方案：瀏覽器按 F12 擷取 .m3u8 影片串流 (100% 成功)",
    "supjav.modal.m1.title": "四步快速取得真實 .m3u8 播放串流網址",
    "supjav.modal.m1.s1": "點擊下方【1. 在瀏覽器中打開影片頁】，手動勾選一次 Cloudflare「確認您是人類」核取方塊。",
    "supjav.modal.m1.s2": "在瀏覽器頁面按下鍵盤 F12（或右鍵頁面選擇「檢查 / Inspect」），點擊頂部【Network (網路)】分頁，在過濾框中輸入 m3u8。",
    "supjav.modal.m1.s3": "點擊網頁中的影片播放按鈕（若列表為空可按 F5 重新整理後再點播放），列表中會出現 .m3u8 項目（如 master.m3u8 / index.m3u8）。",
    "supjav.modal.m1.s4": "右鍵該 .m3u8 項目 → 選擇【複製 (Copy) → 複製連結網址 (Copy URL)】，隨後點擊下方【2. 讀取剪貼簿 .m3u8 並下載】即可 16 執行緒極速直下！",
    "supjav.modal.m1.btn_open": "啟動獨立小視窗打開",
    "supjav.modal.m1.btn_clip": "2. 讀取剪貼簿 .m3u8 並下載",
    "supjav.modal.m2.badge": "⚡ 手動貼上：直接輸入 .m3u8 連結或 cURL 指令",
    "supjav.modal.m2.title": "貼上從 F12 Network 複製的 .m3u8 網址",
    "supjav.modal.m2.desc": "您也可以將從 F12 網路面板複製的 .m3u8 連結（或 Copy as cURL 指令）直接貼到下方輸入框：",
    "supjav.modal.m2.ph": "在此貼上 F12 抓取的 https://.../master.m3u8 連結或 cURL...",
    "supjav.modal.m2.btn": "🚀 立即解析下載",
    "supjav.modal.btn_browser": "1. 在瀏覽器中打開影片頁",
    "supjav.modal.btn_close": "我知道了，返回主介面",
    "supjav.clip.success": "✅ 已成功從剪貼簿識別到 .m3u8 影片串流網址，正在解析並準備下載...",
    "supjav.clip.empty": "⚠️ 剪貼簿中未偵測到 .m3u8 連結。請在瀏覽器按 F12 -> Network -> 搜尋 m3u8 -> 右鍵複製 .m3u8 連結網址後再試！",
    "supjav.window.opened": "🌐 已打開影片頁！請完成人機驗證後按 F12 -> Network -> 篩選 m3u8 -> 播放影片並右鍵複製 .m3u8 連結網址。",
    // Delete Task Confirmation
    "confirm.delete.title": "🗑️ 刪除任務確認",
    "confirm.delete.message": "確定要刪除該下載任務嗎？",
    "confirm.delete.subtext": "⚠️ 此操作將同時清理未完成的暫存切片與下載快取，釋放磁碟空間。",
    "confirm.delete.cancel": "取消",
    "confirm.delete.ok": "確認刪除並清理快取",
    "clear.queue.title": "🧹 清空佇列與快取",
    "clear.queue.message": "目前佇列中有 {n} 個等待中或下載到一半（已暫停）的任務。正在下載中的任務不會被清空，請選擇操作：",
    "clear.queue.subtext": "⚠️「清空全部佇列與快取」會移除所有暫停/排隊任務及其斷點快取；「僅清空已完成/失敗」會保留未完成的下載進度。",
    "clear.queue.cancel": "取消",
    "clear.queue.done_only": "僅清空已完成/失敗",
    "clear.queue.all": "清空全部佇列與快取",
    "sniff.card.badge": "🚀 推薦方案：自動抓流嗅探（無需按 F12 / 複製貼上）",
    "sniff.card.title": "背景自動監聽 .m3u8 播放流並自動回填",
    "sniff.card.desc": "軟體透過瀏覽器除錯協定自動監聽網路中的 .m3u8 請求。遇到需要點人機驗證或點播放的頁面，點擊【開啟視窗自動抓流】，只需在視窗中點一下驗證/播放，抓到網址會自動關窗並回填下載：",
    "sniff.btn.window": "1. 開啟視窗自動抓流（免 F12）",
    "sniff.btn.headless": "2. 背景靜默自動抓流",
    "sniff.btn.cancel": "⏹️ 監聽中... 點擊取消",
    "sniff.status.window": "🎯 已開啟獨立監聽視窗！頁面載入後將自動捲動並嘗試靜音起播（如遇人機驗證請先手動勾選；若未自動起播也可手動點播放或切線路），捕獲流網址後自動回填...",
    "sniff.status.headless": "⚡ 正在背景靜默載入頁面並自動監聽 .m3u8 請求（約 5~15 秒）...",
    "sniff.status.success": "✅ 已自動捕獲 .m3u8 影片流，正在返回主介面解析畫質！",
    "sniff.status.challenge": "🛡️ 偵測到站點開啟了人機驗證，無法背景靜默抓取。請點擊上方【開啟視窗自動抓流】手動勾選一次驗證並播放，抓到網址會自動回填。",
    "sniff.status.failed": "⚠️ 自動抓流未成功: {err}",
    "confirm.delete.prompt": "確定要刪除該下載任務嗎？此操作將同時清理未完成的暫存切片與下載快取檔案。",
  },
};

// Current locale state
let _currentLocale = "zh-CN";

/**
 * Resolve locale string to a supported key.
 * e.g. "en-US" -> "en", "ja-JP" -> "ja", "zh-TW" -> "zh-TW", "zh-Hant" -> "zh-TW", "zh-CN" -> "zh-CN"
 */
function resolveLocale(raw) {
  if (!raw) return "zh-CN";
  const lower = raw.toLowerCase().replace("_", "-");

  if (lower.startsWith("zh")) {
    if (lower.includes("tw") || lower.includes("hk") || lower.includes("hant") || lower.includes("mo")) {
      return "zh-TW";
    }
    return "zh-CN";
  }
  if (lower.startsWith("ja")) return "ja";
  if (lower.startsWith("en")) return "en";

  // Fallback: try exact match
  if (I18N_TRANSLATIONS[raw]) return raw;

  return "zh-CN";
}

/**
 * Get translated string by key. Supports {placeholder} substitution.
 * @param {string} key - Translation key
 * @param {Object} [params] - Placeholder values, e.g. { n: 3, err: "timeout" }
 * @returns {string}
 */
function t(key, params) {
  const dict = I18N_TRANSLATIONS[_currentLocale] || I18N_TRANSLATIONS["zh-CN"];
  let text = dict[key];
  if (text === undefined) {
    // Fallback to zh-CN
    text = I18N_TRANSLATIONS["zh-CN"][key];
  }
  if (text === undefined) return key; // Return key itself as ultimate fallback

  if (params) {
    for (const [k, v] of Object.entries(params)) {
      text = text.replace(new RegExp(`\\{${k}\\}`, "g"), String(v));
    }
  }
  return text;
}

/**
 * Apply translations to all elements with data-i18n attribute.
 */
function applyStaticTranslations() {
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    const key = el.getAttribute("data-i18n");
    const translated = t(key);
    if (translated !== key) {
      el.textContent = translated;
    }
  });

  // Handle special attributes
  document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
    const key = el.getAttribute("data-i18n-placeholder");
    const translated = t(key);
    if (translated !== key) {
      el.placeholder = translated;
    }
  });

  document.querySelectorAll("[data-i18n-title]").forEach((el) => {
    const key = el.getAttribute("data-i18n-title");
    const translated = t(key);
    if (translated !== key) {
      el.title = translated;
    }
  });

  // Update page title
  document.title = t("page.title");

  // Update html lang attribute
  const langMap = { "zh-CN": "zh-CN", en: "en", ja: "ja", "zh-TW": "zh-TW" };
  document.documentElement.lang = langMap[_currentLocale] || "zh-CN";
}

// Language change listener callbacks
const _changeListeners = [];

/**
 * Initialize i18n. Detects system locale or loads manual preference from localStorage.
 */
async function initI18n() {
  const saved = localStorage.getItem("user_language") || "auto";

  if (saved !== "auto" && I18N_TRANSLATIONS[saved]) {
    _currentLocale = saved;
    console.log(`[i18n] Using user manual language: ${_currentLocale}`);
  } else {
    let rawLocale = null;
    try {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.GetSystemLocale) {
        rawLocale = await window.go.main.App.GetSystemLocale();
      }
    } catch (e) {
      console.warn("Failed to get system locale from backend:", e);
    }

    if (!rawLocale) {
      rawLocale = navigator.language || navigator.userLanguage || "zh-CN";
    }

    _currentLocale = resolveLocale(rawLocale);
    console.log(`[i18n] Auto-detected system locale: ${rawLocale} → resolved: ${_currentLocale}`);
  }

  applyStaticTranslations();
  syncLangSelectUI();
}

/**
 * Manually switch language.
 * @param {string} lang - 'auto', 'zh-CN', 'zh-TW', 'en', 'ja'
 */
async function setLanguage(lang) {
  localStorage.setItem("user_language", lang);

  if (lang === "auto") {
    let rawLocale = null;
    try {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.GetSystemLocale) {
        rawLocale = await window.go.main.App.GetSystemLocale();
      }
    } catch (e) {
      console.warn("Failed to get system locale:", e);
    }
    if (!rawLocale) {
      rawLocale = navigator.language || navigator.userLanguage || "zh-CN";
    }
    _currentLocale = resolveLocale(rawLocale);
  } else if (I18N_TRANSLATIONS[lang]) {
    _currentLocale = lang;
  }

  applyStaticTranslations();
  syncLangSelectUI();

  // Notify listeners
  _changeListeners.forEach((fn) => {
    try {
      fn(_currentLocale);
    } catch (err) {
      console.warn("Error in lang change listener:", err);
    }
  });
}

function syncLangSelectUI() {
  const select = document.getElementById("lang-select");
  if (select) {
    const saved = localStorage.getItem("user_language") || "auto";
    select.value = saved;
  }
}

function onLanguageChange(fn) {
  if (typeof fn === "function") {
    _changeListeners.push(fn);
  }
}

/**
 * Get current active locale key ('zh-CN', 'zh-TW', 'en', 'ja').
 */
function getCurrentLocale() {
  return _currentLocale;
}

/**
 * Get current setting ('auto', 'zh-CN', 'zh-TW', 'en', 'ja').
 */
function getLanguageSetting() {
  return localStorage.getItem("user_language") || "auto";
}

// Export for use in app.js
window.i18n = {
  t,
  initI18n,
  setLanguage,
  getCurrentLocale,
  getLanguageSetting,
  applyStaticTranslations,
  onLanguageChange,
};
