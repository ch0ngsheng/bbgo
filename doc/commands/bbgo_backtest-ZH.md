## bbgo backtest

使用策略运行回测

```
bbgo backtest [flags]
```

### 选项

```
      --base-asset-baseline    使用基础资产表现作为竞争基准表现
      --force                  强制执行，无需确认
  -h, --help                   帮助信息
      --output string          报告输出目录
      --session string         指定仅运行一个交易所会话的回测
      --subdir                 在输出目录的子目录中生成报告
      --sync                   同步回测数据
      --sync-exchange string   指定仅同步一个交易所的回测数据
      --sync-from string       从指定时间同步回测数据，这将覆盖回测配置中的时间范围
      --sync-only               仅同步回测数据，不运行回测
  -v, --verbose count          详细级别
      --verify                 验证 K 线回测数据
```

### 从父命令继承的选项

```
      --binance-api-key string           币安 API 密钥
      --binance-api-secret string        币安 API 密钥
      --config string                    配置文件 (默认 "bbgo.yaml")
      --cpu-profile string               CPU 性能分析
      --debug                            调试模式
      --dotenv string                    要加载的 dotenv 文件 (默认 ".env.local")
      --enable-profile-server            启用性能分析服务器绑定
      --log-formatter string             配置日志格式化器
      --max-api-key string               MAX API 密钥
      --max-api-secret string            MAX API 密钥
      --metrics                          启用 Prometheus 指标
      --metrics-port string              Prometheus HTTP 服务器端口 (默认 "9090")
      --no-dotenv                        禁用内置 dotenv
      --profile-server-bind string       性能分析服务器绑定 (默认 "localhost:6060")
      --rollbar-token string             Rollbar 令牌
      --slack-channel string             Slack 交易频道 (默认 "dev-bbgo")
      --slack-error-channel string       Slack 错误频道 (默认 "bbgo-error")
      --slack-token string               Slack 令牌
      --telegram-bot-auth-token string   Telegram 认证令牌
      --telegram-bot-token string        来自 Bot Father 的 Telegram 机器人令牌
```

### 另请参见

* [bbgo](bbgo.md)	 - bbgo 是一个加密货币交易机器人

###### 由 spf13/cobra 自动生成于 15-Jul-2025

