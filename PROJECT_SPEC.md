# Museum Curation Hub 项目规格

## 项目目标

Museum Curation Hub 为馆藏数字化整理团队提供一个后端服务，用于登记文物数字档案、沉淀策展说明、组织同行复核，并安排保存状态检查。服务重点是让同一件藏品在登记、复核、保存检查三个环节之间保持可追溯状态。

## 用户角色

- 策展人：登记藏品、补充说明并发起复核。
- 复核员：阅读策展信息并给出通过或退回修改的结论。
- 保存专员：安排和完成数字文件的保存状态检查。

## 核心实体

- Artifact：一件数字化馆藏的档案、年代、媒介和当前阶段。
- CuratorNote：围绕藏品来源、描述和处理建议的策展说明。
- ReviewCase：复核员对待审藏品作出的结论与理由。
- PreservationCheck：保存专员执行的校验任务及结果。

## 业务流程

### 登记与补充说明

策展人通过 `POST /api/artifacts` 登记档案，再通过 `POST /api/artifacts/{id}/notes` 添加可见说明。服务校验名称、年代、媒介和说明内容，并把说明写入对应档案的活动记录。成功后档案保持 draft 阶段；重复标识或无效资料会被拒绝。

### 提交和处理复核

策展人在档案具备说明后调用 `POST /api/artifacts/{id}/submit-review`。服务把档案转为 review_pending 并创建复核事项。复核员调用 `POST /api/reviews/{id}/decision` 写入 approve 或 revise 决定；通过会使档案进入 reviewed，退回会使档案回到 draft 并保留理由。缺少说明、重复决定或未知复核事项会失败。

### 保存检查

保存专员通过 `POST /api/artifacts/{id}/preservation-checks` 为已复核档案安排检查，随后调用 `POST /api/preservation-checks/{id}/complete` 记录通过或异常。成功检查会更新档案最后检查时间；异常检查会标记需要关注并保留观察结果。未复核档案和重复完成检查会失败。

## 状态与规则

Artifact 的正常阶段是 draft、review_pending、reviewed。只有 draft 可以被提交复核，只有 review_pending 可以接受复核结论，只有 reviewed 可以安排保存检查。每件档案至少要有一条说明才能提交复核。每条活动记录都包含时间、动作和操作者，用于把跨环节变化串联起来。

## 接口与验证

服务提供 `/healthz`、档案登记、说明、复核提交、复核决定、保存检查安排和完成接口。运行验证会启动服务，访问健康检查，创建一件档案、补充说明并提交复核，确认响应中出现 review_pending。公开单元测试覆盖状态转换、说明校验、复核决定和检查完成的正常路径与边界。
