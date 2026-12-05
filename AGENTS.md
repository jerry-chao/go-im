# go-im：Coding Agent 入口

- **流程**：完整新功能、功能微调、缺陷修复或引入影响交付的外部实践时，加载 `im-workflow` 选路；已有任务先恢复检查点。
- **Skill 初始化**：仅当当前 checkout 缺少本次任务所需的第三方 Skill 时，运行 `bash scripts/init-skills.sh`；无法联网时按 [Agent Skills 初始化](docs/agent-skills.md) 使用原始资料，并说明哪些 Skill 未加载。
- **交付**：实现一个 IM 行为或修复投递问题时，加载 `im-delivery-slice`；先明确一个可观察的结果和一个反例，再选代码改动。
- **术语**：改会话、连接、提交确认、投递或补拉语义前，读 [GLOSSARY.md](GLOSSARY.md)；阶段与非目标见 [ROADMAP.md](ROADMAP.md)。
- **验证**：从仓根执行 [README 的本地检查](README.md#本地验证)及本次场景测试。没执行的检查和没有覆盖的场景要分开报告。
- **协作**：需要交接、积累知识、委派或接入工具时，读 [Coding Agent 工作流](docs/coding-agent-workflow.md)。
- **授权**：仅在用户明确授权后委派子 Agent；合并到共享分支、推送、部署或写入运行环境前，确认本次具体操作已获授权。流程放行和测试通过不等于授权。
