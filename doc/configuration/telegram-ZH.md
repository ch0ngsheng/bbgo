### 设置 Telegram 机器人通知

打开您的 Telegram 应用，与 @botFather 聊天

输入 `/newbot` 创建新机器人

输入机器人显示名称。例如 `your_bbgo_bot`

输入机器人用户名。这应该是全局唯一的。例如 `bbgo_bot_711222333`

Botfather 将回复您的机器人令牌。*请妥善保管机器人令牌*

在您的 `.env.local` 文件中添加 `TELEGRAM_BOT_TOKEN`，例如：

```shell
TELEGRAM_BOT_TOKEN=347374838:ABFTjfiweajfiawoejfiaojfeijoaef
```

对于 Telegram 聊天认证（您的机器人需要验证是您），如果您只需要一个固定的认证令牌，可以在 `.env.local` 文件中设置 `TELEGRAM_BOT_AUTH_TOKEN`，例如：

```sh
TELEGRAM_BOT_AUTH_TOKEN=itsme55667788
```
 
提醒策略使用 Telegram 机器人通知，无需进一步配置。您可以查看 `config/` 目录中的 [pricealert yaml 文件](../../config/pricealert-tg.yaml) 作为示例。

运行您的 bbgo。

打开您的 Telegram 应用，搜索您的机器人 `bbgo_bot_711222333`

发送 `/auth`，然后发送您的认证令牌以获得授权。

完成！您的通知将被路由到 Telegram 聊天。

## 使用 OTP 进行身份验证

BBGO 支持 Telegram 的一次性密码（OTP）认证，因此您可以通过一次性密码进行身份验证。

当您首次使用 Telegram 令牌运行 bbgo 时，它将在 PNG 文件（名为 otp-xxxx.png）和控制台输出中生成一个 otp 令牌。

您应该将 otp 令牌存储在安全的地方，如 1Password。

为了持久保存 OTP 密钥，您应该使用 redis 配置您的 BBGO，只需在您的 `bbgo.yaml` 中添加以下配置：

```yaml
persistence:
  json:
    directory: var/data
  redis:
    host: 127.0.0.1
    port: 6379
    db: 0
```

