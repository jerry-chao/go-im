---
name: im-feature
description: 运行 go-im 的完整新功能或高影响变更流程；由 im-workflow 选路后加载，也可手动调用。
---

# 完整新功能

1. 读[完整新功能阶段表](../../../docs/coding-agent-workflow.md#完整新功能--feature)。手动调用时先按 `im-workflow` 建立或恢复 `feature` 检查点。
2. 需求有实质争议时用 `grilling` 逐项确认；设计接口时用 `codebase-design` 比较边界。已授权委派且要独立查证时，`design` 交给只读 `scout` 对比现状和上游，主 Agent 确认取舍。
3. 详细设计锁定契约、验收命令和指标后，已授权且边界清晰的实现切片交给隔离 `worker`，按需用 `tdd` 和适用的 Go Skill。主 Agent 验证整合后的链路，再把确定的 diff 和契约交给已授权的 `reviewer`；没有委派就标明自审。
4. 由主 Agent 跟踪部署授权和观测结论。只有拿到目标环境的部署、冒烟和指标证据，才能完成交付闭环。优化需要改动时退回对应阶段重跑。
