## bbgo

bbgo 是一个加密货币交易机器人

```
bbgo [flags]
```

### 选项

```
      --binance-api-key string           币安 API 密钥
      --binance-api-secret string        币安 API 密钥
      --config string                    配置文件 (默认 "bbgo.yaml")
      --cpu-profile string               CPU 性能分析
      --debug                            调试模式
      --dotenv string                    要加载的 dotenv 文件 (默认 ".env.local")
      --enable-profile-server            启用性能分析服务器绑定
  -h, --help                             帮助信息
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

* [bbgo account](bbgo_account.md)	 - 显示用户账户详情（例如：余额）
* [bbgo backtest](bbgo_backtest.md)	 - 使用策略运行回测
* [bbgo balances](bbgo_balances.md)	 - 显示用户账户余额
* [bbgo build](bbgo_build.md)	 - 构建跨平台二进制文件
* [bbgo cancel-order](bbgo_cancel-order.md)	 - 取消订单
* [bbgo deposits](bbgo_deposits.md)	 - 一个测试工具，将查询最近 7 天的充值历史
* [bbgo execute-order](bbgo_execute-order.md)	 - 在特定交易对的余额/持仓上执行买入/卖出
* [bbgo get-order](bbgo_get-order.md)	 - 获取订单状态
* [bbgo hoptimize](bbgo_hoptimize.md)	 - 运行超参数优化器（实验性）
* [bbgo kline](bbgo_kline.md)	 - 连接到交易所的 K 线市场数据流服务
* [bbgo list-orders](bbgo_list-orders.md)	 - 列出用户在特定交易对的交易所中的未平仓订单
* [bbgo margin](bbgo_margin.md)	 - 保证金相关历史
* [bbgo market](bbgo_market.md)	 - 列出交易所中可交易的交易对
* [bbgo optimize](bbgo_optimize.md)	 - 运行优化器
* [bbgo orderbook](bbgo_orderbook.md)	 - 连接到交易所的订单簿市场数据流服务
* [bbgo orderupdate](bbgo_orderupdate.md)	 - 监听订单更新事件
* [bbgo pnl](bbgo_pnl.md)	 - 基于平均成本的盈亏计算器
* [bbgo run](bbgo_run.md)	 - 从配置文件运行策略
* [bbgo submit-order](bbgo_submit-order.md)	 - 向交易所提交订单
* [bbgo sync](bbgo_sync.md)	 - 同步交易和订单历史
* [bbgo trades](bbgo_trades.md)	 - 查询交易历史
* [bbgo tradeupdate](bbgo_tradeupdate.md)	 - 监听交易更新事件
* [bbgo transfer-history](bbgo_transfer-history.md)	 - 显示转账历史
* [bbgo userdatastream](bbgo_userdatastream.md)	 - 监听会话事件（orderUpdate、tradeUpdate、balanceUpdate、balanceSnapshot）
* [bbgo version](bbgo_version.md)	 - 显示版本名称

###### 由 spf13/cobra 自动生成于 15-Jul-2025

