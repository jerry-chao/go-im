---
name: im-bugfix
description: 运行 go-im 先复现再修复的缺陷流程；由 im-workflow 选路后加载，也可手动调用。
---

# 缺陷修复

1. 读[缺陷修复阶段表](../../../docs/coding-agent-workflow.md#缺陷修复--bugfix)。手动调用时先按 `im-workflow` 建立或恢复 `bugfix` 检查点。
2. 用 `diagnosing-bugs` 缩短复现循环。需独立核对且已获授权时，先让 `scout` 只读查证旧版本、日志或现有复现命令，交还预期、实际与最小输入；证据不成立就阻塞，不派人猜修复。
3. 复现门禁通过后，主 Agent 修复；已授权且可隔离时，才把已证实的复现契约交给 `worker`。用 `tdd` 和适用的 Go Skill 保留修复前失败、修复后通过的同一回归。在并发或取消问题中优先查 `golang-concurrency`、`golang-context`。
4. 主 Agent 复查原症状和相邻用例。高影响修复可以请已授权的 `reviewer` 独立检查回归证据；交付时注明修复版本和未验证环境。
