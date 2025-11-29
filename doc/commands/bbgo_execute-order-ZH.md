## bbgo execute-order

在特定交易对的余额/持仓上执行买入/卖出

```
bbgo execute-order --session SESSION --symbol SYMBOL --side SIDE --target-quantity TOTAL_QUANTITY --slice-quantity SLICE_QUANTITY [flags]
```

### 选项

```
      --deadline duration               订单执行的截止时间，例如 1h
      --delay-interval duration         成交后的订单延迟时间 (默认 3s)
  -h, --help                             帮助信息
      --order-update-rate-limit string   订单更新速率限制，语法：1+1/1m (默认 "1s")
      --price-ticks int                  跳跃价差的价格档位数，默认为 0
      --session string                   用于同步的交易所会话名称
      --side string                      交易方向：买入或卖出
      --slice-quantity string            切片数量
      --stop-price string                止损价格 (默认 "0")
      --symbol string                    交易对，如 btcusdt
      --target-quantity string           目标数量
      --update-interval duration         订单更新时间 (默认 10s)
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

