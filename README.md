# Antigravity UI

面向 Antigravity 桌面版的非官方界面补丁。仓库只提供补丁、安装管理器和测试，不分发 Antigravity 本体。请先安装原版应用。

## Windows 快速开始

[Windows PowerShell 脚本](https://raw.githubusercontent.com/sj817/Antigravity-UI/main/install.ps1) · [查看脚本源码](./install.ps1) · [直接下载 Windows x64 管理器](https://github.com/sj817/Antigravity-UI/releases/latest/download/AG-UI-windows-amd64.exe)

将脚本保存为 install.ps1，在 PowerShell 中运行。脚本将版本固定的管理器下载到当前用户的本地应用数据目录，核对 SHA-256 后启动。也可直接下载 EXE。不需要安装 Node.js 或 Go。

1. 默认浏览器会打开本地管理页。核对扫描出的路径和版本，点击「一键安装」或「更新补丁」。如果应用还在运行，保持管理页打开并正常退出应用。
2. 安装完成后，重新打开 Antigravity。管理器不会替你强制结束进程。
3. 卸载时，打开 **Antigravity → 设置 → 左侧栏底部 → Antigravity UI · 界面补丁 → 一键卸载**。先保存工作，确认「退出并卸载」后应用会正常退出。等卸载程序还原完成再启动原版。旧版本没有此入口，可直接使用独立管理器卸载。

管理器只在本机回环地址提供临时页面，可点击「退出管理器」结束服务。服务运行 30 分钟后自动结束。

## macOS 预览版

[Apple Silicon](https://github.com/sj817/Antigravity-UI/releases/latest/download/AG-UI-macOS-arm64.zip) · [Intel](https://github.com/sj817/Antigravity-UI/releases/latest/download/AG-UI-macOS-amd64.zip)

解压并打开 Antigravity UI Manager.app。通过管理页安装后，使用 ~/Applications/Antigravity UI.app 启动副本。不要同时运行两个版本。卸载会将该副本移至废纸篓。原应用包保留。

Mac 管理器从 Windows 交叉构建，已检查包结构和架构，尚未实机验证。没有 Apple 开发者签名或公证，系统可能限制启动。管理器调用系统 ditto 复制应用，更新副本资源元数据并用 codesign 本地签名。副本不具有原厂签名。

## 功能

- Ctrl+Alt+U 切换活动视图。已固定会话单独置顶，其余按状态和时间分组。
- 额度圆环适配双周期、单周期与空数据。悬停额度行查看重置倒计时。没有有效重置时间时只高亮。请求失败时标注缓存，成功返回空列表时清空旧值。
- 右键会话行或正文文件链接可复制路径、复制相对路径、在文件资源管理器或访达中显示。
- Ctrl 单击会话中的 HTTP 或 HTTPS 链接，使用系统浏览器打开。Mac 也支持 Command 单击。

## 兼容与备份

Windows 自动查找用户和系统注册表的卸载项、App Paths、常用目录及 PATH。Mac 检查系统和用户 Applications 目录及 Spotlight。未识别时选择「手动选择」。

Windows 已在 2.43.1 的临时副本上验证安装、卸载和原包恢复。管理器检查应用包名、主入口、预加载接口与完整性，但无法保证更新后的全部界面行为。请勿用于其他 IDE 或来历不明的安装包。

安装需要目标目录的写权限。管理器会修改副本或目标应用的 app.asar 中的主进程和预加载脚本。Windows 备份和记录在 app.asar 旁，以 .ag-ui- 开头的后缀区分文件版本。不要删除备份。独立管理器卸载或设置内卸载后仍保留备份和记录。为支持桌面卸载，安装时还会保存一份按摘要命名的 AG-UI 管理器程序，Windows 位于 resources，Mac 位于副本旁。卸载完成后可以手动删除不再使用的管理器副本。不会主动删除会话或账号数据。

Windows 版没有发行者签名。可使用 [发布页](https://github.com/sj817/Antigravity-UI/releases) 中的 SHA256SUMS.txt 核对下载文件。

## 本地构建和测试

Go 1.23 或更高版本。生产代码仅依赖标准库。

```sh
go run . -action scan
go run .
go run ./cmd/package
go test -count=1 ./...
```

用 `go run . -app "<应用目录>" -action install` 安装，使用 `-action remove` 卸载。命令行在应用运行时会停止。

安装测试依赖后运行 `npx playwright install chromium` 和 `npm test`。可用 CHROME_PATH 指定测试浏览器。Windows 集成测试先运行 `go build -o manager-test.exe .`，再运行 `npm run test:manager`。需要本机有可用的原版应用，可用 AG_ORIGINAL 指定原始 app.asar。写入操作只在临时测试目录进行。

图标许可见 [Lucide-LICENSE.txt](./Lucide-LICENSE.txt)。
