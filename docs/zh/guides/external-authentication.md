# 外部 HTTP 身份认证

AxonHub 可使用实现 External Authentication Protocol v1 的身份提供方，为已有的仪表板用户登录。AxonHub 签发自己的仪表板会话，并继续使用本地账户、角色和项目成员关系授权。此功能默认关闭，与密码和 OpenID Connect 登录相互独立。该 HTTP 协议单独定义，并未实现 OAuth、OIDC 或 RFC 8693 令牌交换。

完整的线上协议参考见[外部身份认证协议 v1 实现配置说明](external-authentication-protocol.md)及其 [OpenAPI 草图](../../reference/external-authentication-v1.openapi.yaml)。两者均根据当前实现重建，仍需与正式协议核对。提供方支持时应优先使用现有 OIDC。

## 注册仪表板

在每个身份提供方登记 audience、独立的服务凭证及精确的 HTTPS 回调地址。回调路径由 `server.base_path` 加 `/oauth/external/callback` 组成，并使用 `server.public_url` 的域名。例如，挂载在 `/tools` 时登记 `https://dashboard.example.com/tools/oauth/external/callback`。按需保留公网端口，省略查询参数、片段及结尾斜杠。

通过部署的密钥管理工具设置 AxonHub 进程环境中的服务凭证和事务加密密钥。各凭证应独立生成，且至少有 256 位随机熵。事务密钥由 32 随机字节编码为无填充 base64url。同一部署的副本使用同一密钥，不同部署使用不同密钥。下例只包含环境变量名称。

```yaml
server:
  public_url: "https://dashboard.example.com"
  base_path: ""

external_auth:
  enabled: true
  transaction_key_env: AXONHUB_EXTERNAL_TRANSACTION_KEY
  providers:
    - id: directory
      display_name: "Company Directory"
      issuer: "https://identity.example.com"
      api_origin: "https://identity-api.example.com"
      login_url: "https://identity.example.com/sign-in"
      audience: "axonhub-dashboard"
      callback_uri: "https://dashboard.example.com/oauth/external/callback"
      credential_env: AXONHUB_DIRECTORY_SERVICE_CREDENTIAL
      timeout: 5s
      links:
        - subject: "employee-7f23"
          user_id: 42
          user_created_at: "2026-01-15T10:20:30.123456Z"
```

API 源站通过 HTTPS 接收 `/api/v1/auth/external/requests`（201）和 `/api/v1/auth/external/redirect-tokens/redeem`（200）的 POST 请求。签发者地址精确比较，可与 API 主机不同。`login_url` 须是允许的精确源站和路径，不带查询参数。身份提供方可在返回的登录链接中添加事务查询参数，但认证完成后须使用已登记的回调地址。私有证书应配置可信 CA。提供方须支持 HTTP/1.1，AxonHub 验证 TLS 证书且拒绝跟随提供方重定向。

登录页面从现有系统状态接口读取提供方 ID 和显示名称。浏览器向同源 `/oauth/external/start` 发送 JSON POST（如 `{"provider":"directory"}`），并添加 `X-AxonHub-External-Auth: 1`。可选的 `returnPath` 仅允许 `/`、`/project/playground` 或 `/project/requests`，无需添加部署路径前缀。AxonHub 使用 S256 和独立的浏览器预认证 Cookie。回调页面先清除 URL 片段，然后仅向同源回调路径提交 `token`、`state` 和 `request_id`。浏览器沿用现有机制保存 AxonHub 自己签发的会话令牌。

## 预绑定用户

1. 在 AxonHub 创建或选择已激活的本地用户，并使用正常的管理界面设置项目成员关系和权限。
2. 通过本地审批和提供方的权威目录核实该人员与两个账户之间的关系，并通过受认证的运维渠道获取精确的 `sub`。显示名称和邮箱可能变更，不能作为身份键。
3. 从 AxonHub 主库读取用户的数字 ID 和完整的 `created_at`。有只读权限时可用 `SELECT id, created_at, status FROM users WHERE id = 42 AND deleted_at = 0;`。按原有精度和时区写成 RFC 3339 时间。即使数字 ID 被重新使用，创建时间也能将映射约束到原账户。
4. 将绑定添加到对应提供方，将相同配置部署到所有副本。一个部署中，每对签发者与主体只能出现一次，并区分大小写。提供方邮箱变更后，仍会解析到原本的本地用户。

登录要求已有绑定和已激活的本地用户。流程不会代替提供方创建账户、按邮箱绑定、授予角色或选择项目。提供方不返回邮箱时，仍可登录到已绑定账户。要阻止后续外部登录，应在所有副本上移除绑定。修改签发者或主体前应重新核实并明确更新绑定。

外部登录不会绕过账户已有的本地登录策略。仅允许 OIDC 登录的账户（专为 OIDC 创建的账户，或绑定了启用 `oidc_login_only` 的 OIDC 提供方的账户），即使存在有效的外部绑定，也会被拒绝。账户激活状态、角色和项目成员关系仍由本地授权流程校验。

## 运维要求

- 在受信任的反向代理终止公网 HTTPS，保留公网上登记的 Host，将启动和回调路径转发到 AxonHub，并避免公开后端监听端口。不要通过转发头生成回调地址。禁止代理缓存、Service Worker、分析脚本或请求头和请求体跟踪覆盖这些端点。回调页独立提供并使用严格的内容安全策略。
- 所有副本使用同一权威数据库主实例并同步时钟。SQLite 适合单实例。多副本应使用支持持久化且不会回滚已提交事务的共享主库故障切换。在关闭自动迁移时，应先运行常规 Ent 迁移。
- 事务最多保留五分钟。数据库最多容纳 4,096 个待处理事务，浏览器已经发送 8 个待处理的预认证 Cookie 时，新登录请求会被拒绝；启动时分批清理过期记录。兑换前先删除本地加密验证材料。服务中断或响应丢失后只能重新登录。反向代理应禁用 AxonHub 及提供方认证端点的 POST 重试。
- AxonHub 在每个实例进行限流，并通过主库共享提供方的 `Retry-After` 冷却状态。入口代理应根据部署规模配置限流。日志不得包含请求体、响应体、Cookie 或完整的提供方登录链接。
- 如果无法确认主库连续性，在提升新主库或还原数据前保持外部登录关闭。恢复前轮换所有副本的独立事务密钥，旧事务将无法解密并自然过期。安全敏感配置变更时，避免同时运行新旧密钥或绑定的副本。
- 已签发会话遵循本地的过期和撤销行为。提供方注销、停用账户或移除绑定不会自动撤销现有 AxonHub 会话。需要立即取消本地访问时，应停用本地账户或使用已有的本地会话管理方式。

回滚时设置 `external_auth.enabled: false` 并重启所有副本。适当时删除提供方应用注册。禁用后，回调仍会清除已在途的 URL 片段，且不会调用兑换接口。密码和 OIDC 登录继续遵循其各自的配置。

上线前使用测试账户和凭证在独立环境验证提供方。确认并发兑换的原子性，以及故障、切换和还原后的一次性语义。AxonHub 的验证使用本地模拟提供方。
