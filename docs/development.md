# 开发与测试

## 目录

| 位置 | 用途 |
| --- | --- |
| `main.go` | 管理器命令行入口 |
| `internal/manager/` | 应用发现、安装、一键升级、模型路由守卫钩子引擎、备份还原、本地服务和 Go 测试 |
| `internal/manager/patch/` | 桌面主进程和界面补丁、Lucide 与 Model Routing Guard 许可 |
| `internal/manager/web/` | 独立管理器页面 |
| `cmd/package/` | 跨平台打包工具和产物测试 |
| `tests/` | Playwright 界面、路由守卫进程级自检和安装流程测试 |
| `install.ps1` | Windows 公开脚本入口（支持 `-Upgrade` 一键升级），发布时同步更新版本和摘要 |

## 本地运行

使用 Go 1.23 或更高版本。管理器仅依赖标准库，构建时嵌入页面和补丁。从仓库根目录运行以下命令。

```sh
go run . -action scan
go run .
```

管理页仅监听本机回环地址。点击「退出管理器」可结束服务，运行 30 分钟后自动结束。

命令行安装使用 `go run . -app "<应用目录>" -action install`，旧版一键升级使用 `go run . -action upgrade -wait`，卸载将动作改为 `remove`；只读审计历史会话的 Helium 暴露记录可使用 `go run . -action scan-helium --only-helium`（支持 `--since`、`--json`、`--full-ids`）。未加 `-wait` 且应用仍在运行时，命令行会停止操作。

## 构建和测试

```sh
go run ./cmd/package
go test -count=1 ./...
go vet ./...
```

打包会写入 `dist/`，覆盖同名的 Windows x64 和两种 macOS 架构产物。缺少 Windows 产物时，打包测试会跳过。

界面测试需要 Node.js 和 npm。可用 `CHROME_PATH` 指定现有 Chromium，跳过浏览器安装步骤。

```sh
npm install
npx playwright install chromium
npm test
```

Windows 集成测试需要本机可识别的 Antigravity。可用 `AG_ORIGINAL` 指定原始 `app.asar`，用 `AG_MANAGER` 指定管理器程序。安装和还原只在临时副本上执行，截图保存在 `.local/previews/`。

```powershell
go build -o .local/manager-test.exe .
npm run test:manager
```

## 兼容性与文件位置

Windows 自动检查用户和系统注册表的卸载项、App Paths、常用目录及 PATH。macOS 检查系统和用户 Applications 目录及 Spotlight。

Windows 已在 2.43.1 的临时副本上验证安装、卸载和原包恢复。管理器检查应用包名、主入口、预加载接口与完整性。应用更新后仍需验证界面行为。请勿用于其他 IDE 或来历不明的安装包。

安装需要目标目录的写权限。补丁修改 `app.asar` 中的主进程和预加载脚本。Windows 在原包旁保存备份和记录，卸载后仍会保留。macOS 使用 `ditto` 复制应用，更新副本资源元数据，再用 `codesign` 本地签名。副本不具有原厂签名。

为支持设置内卸载，安装时还会保存一份按摘要命名的管理器程序。Windows 位于 `resources`，macOS 位于副本旁。卸载完成后可手动删除不再使用的管理器副本。卸载不会主动删除会话或账号数据。
