---
name: im-workflow
description: 在 go-im 开始或续跑完整新功能、功能微调、缺陷修复，或引入影响项目交付的外部实践时使用。选择流程并记录阶段证据，不自动发布。
---

# 选路并推进工作流

1. 读 [`docs/coding-agent-workflow.md`](../../../docs/coding-agent-workflow.md) 的选路表。新任务确认属于 `feature`、`change` 或 `bugfix`，用 `bash scripts/im-flow start <id> <type>`；已有 run 用 `bash scripts/im-flow status <id>` 恢复类型与阶段，核对 `HEAD`、diff 和未决项。
2. 按类型加载 `im-feature`、`im-change` 或 `im-bugfix`，由对应 Skill 决定阶段分工和技术 Skill。第三方 Skill 未安装时参照[初始化指南](../../../docs/agent-skills.md)；外部做法按实践登记册记录来源和本地取舍。只在用户授权后委派。
3. 用 `bash scripts/im-flow advance <id> <当前阶段> <证据文件>` 记录通过。缺必需证据或权限用 `block`，排除后 `resume`；方案或实现不成立就 `rework` 回相关阶段。阶段通过不授予发布或环境写权限。
4. 收尾报告实际验证、实际交付范围和观察结果（若本流程要求），按文档区分可复用知识与临时证据。
