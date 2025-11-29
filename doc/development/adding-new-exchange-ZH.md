# 添加新交易所

打开一个问题并将以下检查清单粘贴到该问题中。

您应该发送多个小的拉取请求来实现它们。

**请避免发送包含大量更改的拉取请求**

**重要** -- 对于底层 http API，请使用 `requestgen` <https://github.com/c9s/requestgen> 来生成请求。

## 检查清单

交易所接口 - （必需）现货交易的最低要求

- [ ] QueryMarkets
- [ ] QueryTickers
- [ ] QueryOpenOrders
- [ ] SubmitOrders
- [ ] CancelOrders
- [ ] NewStream

交易历史服务接口 - （可选）用于同步用户交易数据

- [ ] QueryClosedOrders
- [ ] QueryTrades

订单查询服务接口 - （可选）用于查询订单状态

- [ ] QueryOrder

回测服务 - （可选，回测需要）K 线数据用于回测

- [ ] QueryKLines

转换函数（必需）：

- [ ] 市场数据转换函数
    - [ ] toGlobalMarket
    - [ ] toGlobalTicker
    - [ ] toGlobalKLine
- [ ] 用户数据转换函数
    - [ ] toGlobalOrder
    - [ ] toGlobalTrade
    - [ ] toGlobalAccount
    - [ ] toGlobalBalance

流

- [ ] UserDataStream
    - [ ] 交易消息解析器
    - [ ] 订单消息解析器
    - [ ] 账户消息解析器
    - [ ] 余额消息解析器
- [ ] MarketDataStream
    - [ ] 订单簿消息解析器（或深度）
    - [ ] K 线消息解析器（回测和策略需要）
    - [ ] 公开交易消息解析器（可选）
    - [ ] 行情消息解析器（可选）
- [ ] ping/pong 处理。（您可以重用现有的 types.StandardStream）
- [ ] 心跳处理或保活处理。（已包含在 types.StandardStream 中）
- [ ] 处理重连。（已包含在 types.StandardStream 中）

数据库

- [ ] 为交易所添加新的 K 线表（回测需要）
    - [ ] 添加 MySQL 迁移 SQL
    - [ ] 添加 SQLite 迁移 SQL

交易所工厂

- [ ] 将交易所构造函数添加到交易所实例工厂函数。
- [ ] 向 ExchangeSession 结构体添加扩展字段。（可选）

# 工具

- 使用工具将 JSON 响应转换为 Go 结构体 <https://mholt.github.io/json-to-go/>
- 使用 requestgen 生成请求构建器 <https://github.com/c9s/requestgen>
- 使用 callbackgen 生成回调 <https://github.com/c9s/callbackgen>

# 实现

转到 `pkg/types/exchange.go` 并添加您的交易所类型：

```
const (
	ExchangeMax      = ExchangeName("max")
	ExchangeBinance  = ExchangeName("binance")
	ExchangeFTX      = ExchangeName("ftx")
	ExchangeOKEx     = ExchangeName("okex")
        ExchangeKucoin   = ExchangeName("kucoin")
        ExchangeBacktest = ExchangeName("backtest")
)
```

转到 `pkg/cmd/cmdutil/exchange.go` 并将您的交易所添加到工厂

```
func NewExchangeStandard(n types.ExchangeName, key, secret, passphrase, subAccount string) (types.Exchange, error) {
	switch n {

	case types.ExchangeFTX:
		return ftx.NewExchange(key, secret, subAccount), nil

	case types.ExchangeBinance:
		return binance.New(key, secret), nil

	case types.ExchangeOKEx:
		return okex.New(key, secret, passphrase), nil

    // ...
	}
}
```

## 使用 requestgen

### 别名

您可以将 go:generate 别名放在文件顶部：

```
//go:generate -command GetRequest requestgen -method GET
//go:generate -command PostRequest requestgen -method POST
//go:generate -command DeleteRequest requestgen -method DELETE
```

请注意，别名仅在同一文件中有效。

### 定义请求类型名称

请按以下格式定义请求类型名称：

```
{Verb}{Service}{Resource}Request
```

例如：

```
type GetMarginMarketsRequest struct {
	client requestgen.APIClient
}
```

然后您可以在该类型上附加 go:generate 命令：

```

//go:generate GetRequest -url "/api/v3/wallet/m/limits" -type GetMarginBorrowingLimitsRequest -responseType .MarginBorrowingLimitMap
```

## 反序列化时间戳

对于毫秒时间戳，您可以使用 `types.MillisecondTimestamp`，它会自动将时间戳转换为
time.Time：

```
type MarginInterestRecord struct {
  Currency     string                     `json:"currency"`
  CreatedAt    types.MillisecondTimestamp `json:"created_at"`
}
```

## 反序列化数字

对于数字字段，特别是浮点数，请使用 `fixedpoint.Value`，它可以解析 int、float64、字符串中的 float64：

```
type A struct {
  Amount       fixedpoint.Value           `json:"amount"`
}
```

## 测试市场数据流

### 测试订单簿流

```shell
godotenv -f .env.local -- go run ./cmd/bbgo orderbook --config config/bbgo.yaml --session kucoin --symbol BTCUSDT
```

## 测试用户数据流

```shell
godotenv -f .env.local -- go run ./cmd/bbgo --config config/bbgo.yaml userdatastream --session kucoin
```

## 测试 RESTful 端点

您可以选择会话名称进行测试设置：

```shell
export BBGO_SESSION=ftx
export BBGO_SESSION=kucoin
export BBGO_SESSION=binance
```

### 测试用户账户余额

```shell
godotenv -f .env.local -- go run ./cmd/bbgo balances --session $BBGO_SESSION
```

### 测试订单提交

```shell
godotenv -f .env.local -- go run ./cmd/bbgo submit-order --session $BBGO_SESSION --symbol=BTCUSDT --side=buy --price=18000 --quantity=0.001
```

### 测试未平仓订单查询

```shell
godotenv -f .env.local -- go run ./cmd/bbgo list-orders --session $BBGO_SESSION --symbol=BTCUSDT open
godotenv -f .env.local -- go run ./cmd/bbgo list-orders --session $BBGO_SESSION --symbol=BTCUSDT closed
```

### 测试订单状态

```shell
godotenv -f .env.local -- go run ./cmd/bbgo get-order --session $BBGO_SESSION --order-id ORDER_ID
```

### 测试订单取消

```shell
godotenv -f .env.local -- go run ./cmd/bbgo cancel-order --session $BBGO_SESSION --order-uuid 61c745c44592c200014abdcf
```

