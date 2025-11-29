## bbgo submit-order

向交易所提交订单

```
bbgo submit-order --session SESSION --symbol SYMBOL --side SIDE --quantity QUANTITY [--price PRICE] [flags]
```

### 选项

```
  -h, --help                       帮助信息
      --margin-side-effect string  保证金订单副作用
      --market                     以市价单提交订单
      --price string               交易价格
      --quantity string            交易数量
      --session string             用于同步的交易所会话名称
      --side string                交易方向：买入或卖出
      --symbol string              交易对，如 btcusdt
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

