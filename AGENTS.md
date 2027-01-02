# AGENTS.md — SnapBridge 决策原则

本文件是本仓的取舍总纲。使用说明正主 README.zh-CN.md，版本变化正主 CHANGELOG.md。
与细节文档冲突时以细节文档为准并回来改这里；原则之间冲突时按编号小的优先。

## 原则（带优先级）

1. **原始像素直通**：原始截图像素直接用于预览和 PNG 导出；无标注时直接编码原始裁切像素，不经重采样或中间转换。
2. **取消不丢东西**：取消重新选区保留原选区、标注和撤销记录；取消截图不创建文件。用户的中间状态宁可留着，不替他清掉。
3. **更新只用签名完整包**。从 GitHub Releases 下载完整包并校验文件大小、SHA-256 和 Ed25519 签名。拒绝降级和未通过验签的包。
4. **守卫在入口**：截图模式、标注工具和预设选区在操作开始时校验，内部信任已校验的状态，不在深层重复设防。
5. **保存幂等不覆盖**：并发保存用原子创建的唯一文件名，重复保存不覆盖已有截图；每次完成复制在 Pictures\SnapBridge\年-月 落一份 PNG。
6. **一次复制多格式**：剪贴板同时放图片、文件和路径，由接收软件选格式；三种复制方式（图片+路径/只要图片/只要路径）是用户显式选择，不自动猜。
7. **接管可归还**：接管 Print Screen 走当前用户注册表设置，托盘菜单取消勾选即归还 Windows；不破坏 Win+Shift+S 等系统路径。

## 构建与验证

- 本地一条命令验收：`pwsh -NoProfile -File scripts/ci.ps1`（gofmt 检查、依赖校验、vet、测试带覆盖率、Windows 编译，产物落 .verification/ci）。
- 构建使用 `go build -trimpath -ldflags "-s -w -H windowsgui" -o .verification/SnapBridge.exe .`，Go 版本以 go.mod 为准，Windows x64。
- 桌面交互验证使用 `scripts/smoke-test.ps1`。截图测试需要可访问的交互桌面。更新托盘程序时确认没有未保存的编辑，再退出、备份和替换，重新启动后核对实际进程的路径及版本。

## 发布和跨机协作

- 从 `origin/main` 同步最新提交，保留本地改动。动手前确认其他维护者的工作范围。源码归档和便携 EXE 不代表当前分支，Git 会忽略部分构建产物。
- 常规 CI 和正式构建优先使用 GitHub 托管 Windows。只有 `windows-result.yml` 确认同一次任务明确耗尽额度、尚未分配 Runner 且未执行步骤时，才允许 `ci240-winpub-snap` 测试和构建。拉取请求、付款失败/卡异常、超时、取消或测试失败均不得切换（spending limit/budget 耗尽属额度耗尽、切 240；付款失败/卡异常不切；判定失败/超时默认 route=hosted，不挂发布链）。240 不接收私钥和发布写权限。
- 手动运行 `release.yml` 只测试打包。正式发布前核对 CI、应用版本、`mygo.json`、更新日志和已有 Release。在 `main` 当前提交推送未使用的 `vX.Y.Z` 标签。工作流通过 `./build.ps1 -ForRelease` 构建，独立的 GitHub 托管任务在 `update-signing` 环境用本项目密钥签名、验签，随后发布。说明或维护工具变更无需创建应用版本。
- 仅使用 GitHub Releases，保留历史版本，不向 R2 上传。旧客户端若仍请求停用的更新地址，应从本仓库最新正式 Release 手动升级一次。打包其他产品前核对便携 EXE 的版本与 GitHub 附件 SHA-256，排除旧版和备份。
- 发布后在 PowerShell 设置 `$env:MYGO_VERIFY_ROUTES='1'`，运行 `go test -count=1 -v -run '^(TestPublishedUpdateIntegrity|TestPublishedReleaseRoutes)$' .`，核验 GitHub 直连、`gh-proxy.com` 和 `gh-proxy.org` 的清单、完整包及签名。

## 成功标准（基线/护栏，待实测补数）

- 护栏：ci.ps1 全绿才算可发布；更新包签名校验不过不安装。
- 待测：启动耗时、截图到剪贴板延迟、内存占用、更新成功率，尚无基线数字。
