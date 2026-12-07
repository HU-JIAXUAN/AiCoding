# ADR 0016 · Release 按交付物验收

Accepted · 2026-12-07

同一提交的两次 Windows CI 中，Release 引擎耗时 40.502 秒和 55.732 秒。其中交付包 Go 回归分别耗时 40.355 秒和 55.506 秒，实际 ZIP 分别耗时 2.443 秒和 3.357 秒。[第一次运行](https://github.com/HU-JIAXUAN/AiCoding/actions/runs/47825264127) · [第二次运行](https://github.com/HU-JIAXUAN/AiCoding/actions/runs/47825274489)

Release 每次核对所选源码及递归子模块、验证发布说明、生成 ZIP、清单与 SHA-256。源码或说明校验失败时停止打包。10 秒用于观察这段命令的耗时。CI 另记录从源码检出、构建到上传的完整耗时。

Full 承担 Go、C、电机、Skill 与安装行为回归。每周或手动 CI 对交付包运行 race 和完整 vet，对随包入口运行可达漏洞扫描。普通发布独立完成。

main 和标签的推送 hook 核对待推提交对应的整树收据。历史收据可用于查询和推送，重新执行 Release 总是生成本次交付物。Smoke 和 Full 保留原有结果复用。

本决定更新 ADR 0013–0015 中 Release 的执行与缓存规则。命令与触发方式见 [CI](../COMMANDS.md#ci)。
