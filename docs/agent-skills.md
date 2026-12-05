# Agent Skills 初始化

在新 checkout 的仓根执行 `bash scripts/init-skills.sh`。需要 Bash（Windows 用 Git Bash）、Git、curl、tar、diff、SHA-256 工具，以及访问 GitHub 下载地址。不需要 Node、MCP 或 Go 工具链。然后在新的 Agent 会话用 `/im-workflow`；隔离 worktree 若看不到同样的本地 Skill，按需在该 checkout 初始化。无法联网时，用下表的原始资料继续工作并标明未加载的 Skill。

脚本中的白名单、上游提交及 SHA-256 是安装规格。脚本校验归档、仅提取选中的 Skill 和许可、不执行上游脚本、不改全局配置。第三方内容写入被 Git 忽略的 `.agents/skills/<name>/`；只有项目自有的 workflow 和领域 Skill 跟踪到仓库。重复运行会检查并保留一致内容，已有目录内容不同会报错，不覆盖。不要再对同一 checkout 装同名插件；菜单里有同名个人 Skill 时，按项目文件路径加载固定版本，避免混用。

## 为什么选这两套

| 层 | 当前采用 | Go 官方或项目依据 |
|---|---|---|
| 通用工程方法 | [Matt Pocock Skills](https://github.com/mattpocock/skills)：`grilling`（需求决策）、`codebase-design`（接口与模块）、`tdd`（纵向红绿循环）、`diagnosing-bugs`（最小复现） | 用仓内 workflow 和 `GLOSSARY.md` 管阶段、术语及发布；不启用会创建远程 issue 或接管流程的上游 Skill，也不需要运行上游 issue tracker 设置。 |
| Go 风格与错误 | 社区项目 [samber/cc-skills-golang](https://github.com/samber/cc-skills-golang) 的 `golang-code-style`、`golang-error-handling` | [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)、[Go 1.13 errors](https://go.dev/blog/go1.13-errors)；[Google Go Style Guide](https://google.github.io/styleguide/go/) 与 [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) 是团队实践参考，不全盘照搬。 |
| Go 服务端并发与验证 | 同一社区项目的 `golang-context`、`golang-concurrency`、`golang-testing` | [context](https://pkg.go.dev/context)、[Go Memory Model](https://go.dev/ref/mem)、[Race Detector](https://go.dev/doc/articles/race_detector) 和 [`testing`](https://pkg.go.dev/testing)。 |

Go 官方文档负责核对语言与工具语义；Samber 提供可加载的社区指引，不是官方发布的 Skill，也不要求引入其推荐的库或工具。按当前 `go.mod` 与项目约定筛选建议。外部 Skill 是方法参考；若它建议分派 Agent、安装依赖、写 issue、改生产或执行其他命令，仍按项目约定和当前任务的授权判断。测试与项目证据优先于通用建议。

## 更新与维护

在发布变更或项目遇到实际缺口时复查，而不是跟随 `main` 自动更新：

1. 比较原提交与候选提交的选中目录、随附脚本、依赖、许可与工具权限。记录采用原因和复查条件到[实践登记册](practice-register.md)。
2. 更新 `scripts/init-skills.sh` 中相应提交与归档 SHA-256。增减白名单时同步 `.gitignore` 的具体路径，别忽略整个 `.agents/skills/`。
3. 在干净 checkout 验证初始化、重复安装、Git 忽略以及项目 Skill 的路由。已有 checkout 先检查差异，把准备升级的旧本地目录移到备份位置，再重跑初始化。校验不一致时先查清归档变化原因，不绕过校验。
