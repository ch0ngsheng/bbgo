### 设置 Slack 通知

前往 Slack 应用页面创建您自己的 Slack 应用：

<https://api.slack.com/apps>

在 *设置/基本信息* 中点击"安装您的应用" -> "安装到工作区"。

在 *功能/OAuth 和权限* 中复制 *Bot User OAuth Token*。

将您的 Slack 机器人令牌放在 `.env.local` 文件中：

```sh
SLACK_TOKEN=xxoox
```

并在您的 `bbgo.yml` 中添加以下通知配置：

```yaml
---
notifications:
  slack:
    defaultChannel: "bbgo-xarb"
    errorChannel: "bbgo-error"

  switches:
    trade: true
    orderUpdate: true
    submitOrder: true
```

确保通过点击"将 Slack 应用添加到频道"将您的机器人添加到公共频道。

## 另请参见

- <https://www.ibm.com/docs/en/z-chatops/1.1.0?topic=slack-adding-your-bot-user-your-channel>

