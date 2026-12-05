---
name: im-change
description: 运行 go-im 在既有设计内的功能微调流程；由 im-workflow 选路后加载，也可手动调用。
---

# 功能微调

1. 读[功能微调阶段表](../../../docs/coding-agent-workflow.md#功能微调--change)。手动调用时先按 `im-workflow` 建立或恢复 `change` 检查点。
2. 主 Agent 在 `assess` 找到原设计、文档和相关测试，明确行为差异及保持不变的契约。发现契约变化就停下来重新选路。
3. 默认由主 Agent 完成。只有已获授权且改动能独立验收时，交给一个隔离 `worker` 完成窄范围改动及其验证；按需用 `tdd`、`golang-code-style` 或 `golang-testing`。不默认安排查证和复核队列，高影响区域才考虑授权后的专项复核。
4. 主 Agent 核对原设计和最终 diff，运行定向回归，记录实际交付目标、版本和冒烟结果。
