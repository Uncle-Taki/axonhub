# 外部 HTTP 身份认证协议 v1 · 实现配置说明

> **状态：实现配置说明，并非已批准的正式契约。** AxonHub 消费端实现了本文描述的线上行为。编写本文时未能取得原始规范材料，因此本文根据消费端实现与一份来源未经验证的候选 OpenAPI 文档重建。请将其视为当前版本互操作所需的提供方实现配置，等待与正式 v1 规范核对。未解决的差异列在文末。

版本：`1.0`（配置草稿）。这是私有 HTTP 协议，**不是** OAuth 2.0、OpenID Connect 或 RFC 8693 令牌交换，也不使用 OIDC ID Token。

## 1. 参与方与信任模型

| 参与方 | 职责 |
|---|---|
| 消费端 | AxonHub。持有服务凭证、创建请求、保存 code verifier、兑换令牌，并签发自己的原生仪表板会话。 |
| 提供方 | 完成真人认证，签发一次性跳转令牌，并返回稳定的 `(iss, sub)` 身份。 |
| 浏览器 | 通过 URL 片段把 `token`、`state`、`request_id` 从提供方跳转带回消费端回调。浏览器永远看不到服务凭证。 |

消费端信任已配置的提供方源站、issuer、audience 和服务凭证。提供方是机密的服务器对服务器对端。浏览器不被信任，也不会从提供方获得任何授权数据。

提供方支持 OIDC 时应优先使用现有 OIDC 登录。本协议仅用于只能提供私有跳转令牌交换的提供方。本地账户、角色和项目成员关系始终属于 AxonHub，不从提供方导入。

## 2. 编码与解析规则

- **不透明值**：`token`、`request_id`、`state`、`code_verifier` 和 `code_challenge` 均为 32 个随机字节的无填充 base64url 编码（43 个字符，字符表 `A-Z a-z 0-9 - _`，无 `=`）。解码必须严格且规范化。
- **S256**：`code_challenge = unpadded_base64url(SHA-256(ASCII(code_verifier)))`。verifier 与 `state` 相互独立，且永远不会发送给浏览器。
- **JSON**：每个请求和响应体都是单个 JSON 对象，最大 8192 字节，`Content-Type: application/json`。提供方必须拒绝重复键、尾部多余数据和非法 UTF-8。必填成员必须使用声明的 JSON 类型；可选成员在缺省时必须**省略**，不能发送 `null`；出现时必须不为 `null`。
- **可增量添加的响应成员**：消费端必须忽略未知响应成员，以便提供方新增字段。提供方不得改变已有成员的类型或语义。
- **时间与时长**：时长使用整数秒。面向运维的预绑定示例使用保留原有精度和时区的 RFC 3339，例如 `2026-01-15T10:20:30.123456Z`。
- 所有协议流量均使用 HTTPS。消费端验证 TLS、拒绝提供方 HTTP 重定向、禁用兑换 POST 的自动重发，并限制响应头和响应体大小。

## 3. 创建请求

`POST /api/v1/auth/external/requests`

请求（恰好这五个成员；未知成员会被拒绝）：

```json
{
  "audience": "axonhub-dashboard",
  "redirect_uri": "https://dashboard.example.com/tools/oauth/external/callback",
  "state": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
  "code_challenge": "Wa5m2m7Tu8RFnibL2wz_-Wz7dHQrOG2ui91Cnf57H5w",
  "code_challenge_method": "S256"
}
```

| 成员 | 类型 | 规则 |
|---|---|---|
| `audience` | string | 必须等于已认证客户端。1–128 字符，`^[A-Za-z0-9][A-Za-z0-9._-]*$`。 |
| `redirect_uri` | string | 精确登记的 HTTPS 回调：不含 userinfo、查询参数、片段、通配符或运行时规范化。最长 2048 字节。 |
| `state` | 不透明 string | 43 字符。由消费端生成并绑定其浏览器会话。 |
| `code_challenge` | 不透明 string | 43 字符。使用 S256 计算的 `code_verifier` SHA-256。 |
| `code_challenge_method` | string | 必须为 `S256`。 |

认证：`Authorization: Bearer <service-credential>`。每个提供方客户端使用独立凭证，该凭证不是用户令牌，也不是提供方签名密钥。必须先认证客户端，再查找令牌或修改状态。

成功：`201 Created`。

```json
{
  "request_id": "AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI",
  "login_url": "https://identity.example.com/sign-in?request_id=AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI",
  "expires_in": 300
}
```

| 成员 | 规则 |
|---|---|
| `request_id` | 不透明 string，43 字符。 |
| `login_url` | HTTPS。必须使用已配置的精确源站和路径。可带查询参数承载事务，但不得指向其他主机或路径。 |
| `expires_in` | 整数 1–300 秒，自创建时起算。 |

提供方必须在返回成功前持久化 `state`、`code_challenge`、`audience` 和 `redirect_uri`，并将最终跳转令牌绑定到该记录。

错误（见第 6 节）：`400 INVALID_REQUEST`、`401 UNAUTHORIZED_CLIENT`、`403 REQUEST_NOT_ALLOWED`、`413`/`415 INVALID_REQUEST`、`429 RATE_LIMIT_EXCEEDED`、`500 INTERNAL_ERROR`、`503 SERVICE_UNAVAILABLE`。

## 4. 浏览器片段与回调

真人认证完成后，提供方将浏览器带回已登记的回调，并使用**精确**的身份片段：

```
https://dashboard.example.com/tools/oauth/external/callback#token=<opaque>&state=<opaque>&request_id=<opaque>
```

- 片段只包含这三个字段。不得附带邮箱、角色、项目、令牌 audience 或凭证。
- `state` 和 `request_id` 必须与创建记录一致。
- 回调是消费端独立文档，不是 API 端点。它在发出任何请求前从地址栏清除片段，然后以 `application/json` 向同源回调路径 POST `{"token","state","request_id"}`。
- 回调文档响应头包含 `Cache-Control: no-store`、`Referrer-Policy: no-referrer`、`X-Content-Type-Options: nosniff` 和严格 CSP（内联脚本哈希白名单、`connect-src 'self'`、`base-uri 'none'`、`frame-ancestors 'none'`、`form-action 'none'`、`worker-src 'none'`）。
- 浏览器 POST 必须同源（`Origin` 精确等于配置的公网源、可信 `Host`、`Sec-Fetch-Site: same-origin`），携带 `X-AxonHub-External-Auth: 1` 头，并包含每个流程独立的 `Secure`、`HttpOnly`、`SameSite=Lax` Cookie。兑换前会用该 Cookie 值与加密流程记录比对。
- 部署在子路径时，回调挂载在该前缀之下。
- 关闭外部认证后，回调路径仍然保留：它仍会清除在途片段，但不发起任何兑换。

## 5. 兑换请求

`POST /api/v1/auth/external/redirect-tokens/redeem`

请求（恰好这五个成员）：

```json
{
  "token": "AwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwM",
  "request_id": "AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI",
  "audience": "axonhub-dashboard",
  "redirect_uri": "https://dashboard.example.com/tools/oauth/external/callback",
  "code_verifier": "EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE"
}
```

提供方在消耗任何内容之前必须：

1. 认证服务客户端；
2. 要求请求记录存在且未过期；
3. 将令牌、`audience`、精确 `redirect_uri` 和 `S256(code_verifier)` 与记录比对；
4. 确认令牌尚未被消耗。

所有检查与消耗必须原子完成。同一有效令牌的并发兑换只能有一个成功。错误的令牌、verifier、audience、request ID 或回调必须返回通用令牌错误，且**不得**消耗有效令牌。成功消耗前不得返回任何身份信息。

成功：`200 OK`，返回身份（见 5.1）。

错误：输入格式错误返回 `400 INVALID_REQUEST`；令牌不可用、绑定不匹配、过期或重放返回 `400 INVALID_TOKEN`。两者都必须通用，不得区分未知 request ID 与错误 verifier。`401 UNAUTHORIZED_CLIENT` 先于令牌查找。`429`/`503` 见第 6 节。

### 5.1 身份响应

```json
{ "iss": "https://identity.example.com", "sub": "employee-7f23" }
```

| 成员 | 必填 | 规则 |
|---|---|---|
| `iss` | 是 | 稳定 issuer 字符串。消费端与配置的 issuer 精确比较。最长 2048 字节，HTTPS。 |
| `sub` | 是 | 不透明、稳定、不可重新分配的主体标识。区分大小写。1–255 个字符。身份键严格为 `(iss, sub)`。 |
| `email` | 否 | 可变的联系地址，格式合法，最长 320 字节。永远不作为身份键。 |
| `email_verified` | 否 | 布尔值；只能与 `email` 同时出现。`true` 表示提供方已验证。 |
| `name` | 否 | 显示文本，1–200 个字符。永远不作为授权或绑定依据。 |
| `auth_time` | 否 | 真人认证时间的 Unix 秒，不是令牌签发或资料更新时间。 |

消费端忽略未知成员（测试提供方会附带 `is_owner`、`role` 和 `project_id`，以证明它们无效）。可变资料字段永远不会授予角色、选择项目或绑定账户。

## 6. 状态、错误与响应头契约

每个响应：

- `Content-Type: application/json`（恰好一种媒体类型）；
- `Cache-Control: no-store`（必需）；
- 可选 `X-Request-ID`（长度受限，不含凭证或个人信息）。

错误体：`{"error":"<CODE>","message":"<安全文本，1–200 字符>"}`。消息不得包含凭证、令牌、主体标识或基础设施信息。消费端不会记录或返回提供方响应体。

| 状态 | `error` | 含义 |
|---|---|---|
| 400 | `INVALID_REQUEST` | 请求体格式错误、未知/重复成员、类型错误、超出大小或内容类型错误。 |
| 400 | `INVALID_TOKEN` | 仅兑换：令牌不可用、绑定不匹配、过期或重放。 |
| 401 | `UNAUTHORIZED_CLIENT` | 客户端认证失败。必须包含 `WWW-Authenticate: Bearer`。 |
| 403 | `REQUEST_NOT_ALLOWED` | 仅创建：该客户端不允许此操作。 |
| 413 / 415 | `INVALID_REQUEST` | 请求体过大 / 不支持的媒体类型。 |
| 429 | `RATE_LIMIT_EXCEEDED` | 必须包含整数 `Retry-After` 秒数。 |
| 500 | `INTERNAL_ERROR` | 提供方内部失败。 |
| 503 | `SERVICE_UNAVAILABLE` | 临时不可用；可选整数 `Retry-After`。 |

消费端映射：`INVALID_TOKEN` 拒绝登录；客户端认证和配置类拒绝报告为提供方配置错误；`429` 触发限流；传输失败、响应格式错误和 `5xx` 报告为不可用。

## 7. 生命周期与状态

- 创建响应的 `expires_in` 为 1–300 秒。消费端本地流程最长五分钟，且不超过自身截止时间。
- 跳转令牌最长应存活 60 秒，且不超过创建请求的过期时间。
- 消费端在联系提供方之前先预留有界、加密的待处理记录，然后作为本地一次性声明，在兑换**之前**原子删除它。读取结果不确定，或删除未恰好影响一行时，必须在调用提供方之前停止。
- 提供方调用结果不确定（超时、连接断开、`5xx` 或无法验证的响应）后，消费端不会重试。本地声明已消耗，必须重新登录。
- 待处理记录和提供方冷却状态持久保存在共享主库中，并被所有副本共享。所有副本必须使用同一主库和同一事务密钥。

## 8. 消费端资格判断与会话

外部认证绝不替代原生认证：

- 本地账户必须已激活，并已由运维人员预绑定。登录时不创建绑定；不存在即时创建账户、邮箱匹配、角色导入或项目选择。
- 绑定以精确的 `(iss, sub)` 为键，并携带本地用户 ID 和用户的 `created_at` 时间戳，用于识别删除后的 ID 重用。
- 账户及其 OIDC 身份在同一个主机范围的读取事务中从**主库**一次性读取。仅允许 OIDC 登录的限制基于该快照判断。策略读取失败或边未加载时返回通用不可用响应，绝不签发会话；判断为受限时返回通用拒绝。
- 消费端签发自己的原生 JWT，沿用现有有效期、续期和本地 RBAC。API Key、角色、项目隔离以及 OIDC/密码登录流程均不变。
- 移除提供方绑定或停用远端用户不会撤销已签发的本地会话。需要立即取消访问时，应停用本地用户或使用现有本地会话控制。

## 9. 提供方与运维职责

消费端无法证明提供方侧属性。提供方和运维人员必须：

- 实现跳转令牌的持久、原子一次性语义，包括重启、故障切换和还原场景；
- 在消耗前校验令牌与 audience、request ID、回调和 S256 challenge 的绑定，并先认证服务客户端；
- 保持主体标识稳定且不可重新分配，并精确、区分大小写地处理 issuer；
- 禁止 AxonHub 和提供方端点参与代理 POST 重试、缓存、Service Worker、分析脚本以及请求头/请求体跟踪；
- 谨慎地跨所有副本轮换服务凭证和消费端事务密钥，并在主库连续性不确定时保持外部登录关闭；
- 把已签发的本地会话视为独立于提供方注销或绑定移除。

## 10. 未解决的规范差异

在取得原始 v1 规范材料并完成核对前，以下问题仍然开放：

- 正式规范的创建/兑换请求成员、错误码和状态映射是否与本配置完全一致。
- 正式契约是否要求本配置视为可选的某个响应成员，或相反。
- 提供方侧令牌存活上限、还原后的持久一次性语义以及故障切换保证属于提供方责任，本文未做验证。

在上述差异关闭之前，不得声称本版本完全符合已批准的 v1 规范。
