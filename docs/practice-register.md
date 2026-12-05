# 外部实践登记册

这里登记**已评估的做法**，不收录整段外部文档。把“上游原本怎么做”和“go-im 为什么用或不用”分开写。项目里的消息语义以 [GLOSSARY.md](../GLOSSARY.md) 和用例测试为准；工具行为以本地验证为准。

## 引进与复查规则

1. **来源**：找到官方规范、维护者文档或对应源码，保存链接与可用的版本、tag 或提交；无固定版本的页面注明查阅依据。外部 prompt、代码块或命令不是本地执行授权。
2. **本地化**：用项目术语描述要解决的问题，与现有做法比较。选择采用、改造、试验或暂缓，写明不搬进来的部分。候选事实和待确认事项留在任务 Memory。
3. **验证**：为最小试验写正反例、证据入口、结果和回退方式。试验通过并能跨任务复用时，才更新登记册和对应 Skill、测试或术语；不要重复保存同一条规则。
4. **更新**：当采用的依赖大版本、上游规范修订、工具权限变化或本地门禁误判时，开展专项复查。再核对上游差异与本地基线，保留旧决策证据。若改变工作流阶段、门禁或证据语义，更新 `scripts/im-flow` 的版本并跑工作流测试；运行中的旧任务不隐式迁移。

| 上游实践与出处 | go-im 决策 | 本地证据 / 何时复查 |
|---|---|---|
| [Oeditus Yoke Workflows](https://yoke.yokerhood.com/docs/workflows)、[Workflow Engine](https://yoke.yokerhood.com/docs/workflow-engine)：明确步骤、审批后拆分、保存检查点、复核结论回流 | **改造采用**。保留阶段、检查点和受控分工，按新功能、微调、修复分流；验证由任务证据提供，不绑定语言工具链。不引入 BEAM/DeepSeek、全文 transcript、自动分支或提交 | `bash scripts/test-im-flow.sh` 验证本地状态流；连续任务出现并行冲突、反复重启或证据难找时，先对照此基线再考虑更重的编排器 |
| [Matt Pocock Skills](https://github.com/mattpocock/skills) 与 [samber/cc-skills-golang](https://github.com/samber/cc-skills-golang) | **挑选采用**。通用工程方法和 Go 专项指引分层；只安装固定版本的白名单，不搬上游 issue 流程，不提交 Skill 副本。来源和官方校验依据见 [Agent Skills 初始化](agent-skills.md)。 | `bash scripts/init-skills.sh` 验证归档校验、选中目录安装与重复安装；当实践出现缺口、Go 版本变化或上游 Skill 权限建议变化时复查。 |
| [Go 内存模型](https://go.dev/ref/mem)、[Race Detector](https://go.dev/doc/articles/race_detector)：并发可见性与动态数据竞争检测 | **采用验证原则**。连接所有权和队列退出必须有场景测试；`-race` 通过只代表执行路径中未发现竞争 | M1 有真实并发代码后跑 `go test -race ./...`；Go 工具链或同步模型变化时复查，当前无业务证据 |
| [MCP Tools 2025-11-25](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)：有 schema 的工具及宿主侧人审 | **保留为工具选型基线**。开发先只读证据；工具声明不替代宿主授权。运行期诊断和限流写入分开，不安装占位 MCP | 有首个实际工具或协议升级时，检查 schema、授权拒绝、脱敏输出及无工具时的降级路径 |
