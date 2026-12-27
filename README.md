# Antigravity UI

Antigravity 桌面版的非官方界面补丁，提供活动视图、额度提醒和会话右键菜单。请先安装原版 Antigravity。

## Windows 快速开始

在 **PowerShell** 中复制执行以下命令，打开安装管理器。无需安装 Go 或 Node.js。

```powershell
irm https://raw.githubusercontent.com/sj817/Antigravity-UI/main/install.ps1 | iex
```

这条命令会直接执行远程脚本。建议先[查看脚本源码](./install.ps1)。脚本下载并校验 v1.0.0 管理器的 SHA-256，启动后由你选择是否安装补丁。

1. 在浏览器打开的本地管理页中核对应用路径和版本。未识别时点击「手动选择」。
2. 点击「一键安装」或「更新补丁」。如果 Antigravity 正在运行，先保存工作，保持管理页打开并正常退出应用。
3. 等管理页提示完成，再打开 Antigravity。

## 直接下载

| 系统 | 管理器 |
| --- | --- |
| Windows x64 | [下载 EXE](https://github.com/sj817/Antigravity-UI/releases/latest/download/AG-UI-windows-amd64.exe) |
| macOS 预览版 | [Apple Silicon](https://github.com/sj817/Antigravity-UI/releases/latest/download/AG-UI-macOS-arm64.zip) · [Intel](https://github.com/sj817/Antigravity-UI/releases/latest/download/AG-UI-macOS-amd64.zip) |

Windows 版没有发行者签名。可在[发布页](https://github.com/sj817/Antigravity-UI/releases)下载 `SHA256SUMS.txt` 核对文件。

macOS 版尚未在真机上验证，也没有 Apple 开发者签名或公证，系统可能限制启动。解压并打开 `Antigravity UI Manager.app`，安装后从 `~/Applications/Antigravity UI.app` 启动副本。请勿同时运行两个版本。

## 使用技巧

- **活动视图**　按 `Ctrl+Alt+U` 切换。已固定会话单独置顶，其余按状态和时间分组。
- **额度提醒**　点击侧栏圆环查看可用的额度周期。悬停额度行可查看重置倒计时，缺少重置时间时仅高亮。请求失败时标明缓存，返回空列表时清空旧值。
- **文件路径**　右键会话行或正文文件链接，可复制路径、复制相对路径，或在资源管理器和访达中定位。
- **网页链接**　按住 `Ctrl` 点击 HTTP 或 HTTPS 链接，用系统浏览器打开。Mac 也支持 `Command`。普通点击保留原有行为。

## 卸载与备份

打开 **设置 → 左侧栏底部 → Antigravity UI · 界面补丁 → 一键卸载**。保存工作后确认「退出并卸载」，等待还原完成再启动原版。旧版没有此入口时，可重新运行上面的命令，在独立管理器中卸载。

Windows 安装会修改 `resources/app.asar`。请保留同目录的 `app.asar.ag-ui-*` 备份和记录。macOS 仅修改应用副本，卸载时将副本移至废纸篓，保留原应用。

[开发与测试](./docs/development.md) · [兼容性与文件位置](./docs/development.md#兼容性与文件位置) · [Lucide 图标许可](./internal/manager/patch/Lucide-LICENSE.txt)
