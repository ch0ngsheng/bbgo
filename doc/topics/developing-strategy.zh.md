# 开发策略

BBGO 中有两种类型的策略：

1. 内置策略：如 grid、bollmaker、pricealert 策略，它们包含在预编译的二进制文件中。
2. 外部策略：您不想公开的自定义或私有策略。

对于内置策略，它们位于 BBGO 源代码仓库的 `pkg/strategy` 目录中。

对于外部策略，您可以创建一个私有仓库作为独立的 go 包，并将您的策略放在其中。

一般来说，策略是 Go 结构体，定义在 Go 包中。

## 快速开始

要添加您的第一个策略，最快的方法是将其添加为内置策略。

只需编辑 `pkg/cmd/strategy/builtin.go` 并在那里导入您的策略包。

当 BBGO 启动时，策略将作为包被导入，并将其结构体注册到引擎中。

您也可以创建一个名为 `pkg/cmd/strategy/short.go` 的新文件并导入您的策略包。

```
import (
    _ "github.com/c9s/bbgo/pkg/strategy/short"
)
```

在 BBGO 源代码仓库中为您的策略创建一个目录：

```shell
mkdir -p pkg/strategy/short
```

在 `pkg/strategy/short/strategy.go` 打开一个新文件并粘贴最简单的策略代码：

```go
package short

import (
	"context"
	"fmt"

	"github.com/c9s/bbgo/pkg/bbgo"
	"github.com/c9s/bbgo/pkg/types"
)

const ID = "short"

func init() {
	// 将我们的结构体类型注册到 BBGO
	// 注意，您不需要填充字段。
	// BBGO 使用反射来解析您提供的类型信息。
	bbgo.RegisterStrategy(ID, &Strategy{})
}

type Strategy struct {
    Symbol string `json:"symbol"`
    Interval types.Interval `json:"interval"`
}

func (s *Strategy) Subscribe(session *bbgo.ExchangeSession) {
	session.Subscribe(types.KLineChannel, s.Symbol, types.SubscribeOptions{Interval: s.Interval})
}

func (s *Strategy) Run(ctx context.Context, orderExecutor bbgo.OrderExecutor, session *bbgo.ExchangeSession) error {
	session.MarketDataStream.OnKLineClosed(func(k types.KLine) {
	    fmt.Println(k)
	})
    return nil
}
```

这是最简单的策略，只有约 30 行代码，它订阅来自配置的给定交易对的 K 线通道，当 K 线收盘时，它将 K 线打印到控制台。

请注意，当 Run() 执行时，用户数据流尚未连接到交易所，但历史市场数据已经加载，因此如果您需要在启动时提交订单，请确保在事件闭包（如 `OnKLineClosed` 或 `OnStart`）内编写您的订单提交代码。

现在您可以准备配置文件，创建一个名为 `bbgo.yaml` 的文件，内容如下：

```yaml
exchangeStrategies:
- on: binance
  short:
    symbol: ETHUSDT
    interval: 1m
```

然后，您应该能够通过运行以下命令来运行此策略：

```shell
go run ./cmd/bbgo run
```

## 策略结构体

BBGO 加载 YAML 配置文件并将设置重新解组到您的结构体中作为 JSON 字符串，因此您可以定义 json 标签以从 YAML 配置中获取设置。

例如，如果您在一个名为 `short` 的包中编写策略，要加载以下配置：

```yaml
externalStrategies:
- on: binance
  short:
    symbol: BTCUSDT
```

您可以编写以下结构体来加载 symbol 设置：

```go
package short

type Strategy struct {
    Symbol string `json:"symbol"`
}

```

要使用 Symbol 设置，您可以从策略的 Run 方法中获取值：

```go
func (s *Strategy) Run(ctx context.Context, session *bbgo.ExchangeSession) error {
    // 您需要导入 "log" 包
    log.Println("%s", s.Symbol)
    return nil
}
```

现在您有了 Go 结构体和 Go 包，但 BBGO 不知道您的策略，因此您需要注册您的策略。

在您的包中定义一个 ID 常量：

```go
const ID = "short"
```

然后使用您刚刚定义的 ID 和结构体引用调用 bbgo.RegisterStrategy：

```go
func init() {
	bbgo.RegisterStrategy(ID, &Strategy{})
}
```

请注意，您不需要填充结构体中的字段，BBGO 只需要知道结构体的类型。

（BBGO 使用反射从给定的结构体中解析字段，并在内部从给定的结构体类型分配新的结构体对象）

## 交易所会话

`*bbgo.ExchangeSession` 表示与加密货币交易所的连接，它也是一个连接您所需一切的枢纽，例如标准指标、账户信息、余额信息、市场数据流、用户数据流、交易所 API 等。

默认情况下，BBGO 检查您定义的环境变量以检测要创建的交易所会话。

例如，像 `BINANCE_API_KEY`、`BINANCE_API_SECRET` 这样的环境变量将被转换为连接到币安的交易所会话。

您不仅可以连接到多个不同的加密货币交易所，还可以使用一些不同的选项为同一个加密货币交易所创建多个会话。

为此，请在您的 `bbgo.yaml` 配置文件中添加以下部分：

```yaml
---
sessions:
  binance:
    exchange: binance
    envVarPrefix: binance
  binance_cross_margin:
    exchange: binance
    envVarPrefix: binance
    margin: true
  binance_margin_ethusdt:
    exchange: binance
    envVarPrefix: binance
    margin: true
    isolatedMargin: true
    isolatedMarginSymbol: ETHUSDT
  okex1:
    exchange: okex
    envVarPrefix: okex
  okex2:
    exchange: okex
    envVarPrefix: okex
```

您可以在配置文件中为每个策略指定要挂载的交易所会话，这很简单：

```yaml
exchangeStrategies:

- on: binance_margin_ethusdt
  short:
    symbol: ETHUSDT

- on: binance_margin
  foo:
    symbol: ETHUSDT

- on: binance
  bar:
    symbol: ETHUSDT
```

## 市场数据流和用户数据流

当 BBGO 连接到交易所时，它会为不同目的分配两个流对象。

它们是：

- MarketDataStream 从交易所接收市场数据，例如 K 线数据（蜡烛图或柱状图）、市场公开交易。
- UserDataStream 接收您的个人交易数据，例如订单、已执行的交易、余额更新和其他私人信息。

要将您的市场数据订阅添加到 `MarketDataStream`，您可以在策略代码的 `Subscribe` 中注册您的订阅，例如：

```go
func (s *Strategy) Subscribe(session *bbgo.ExchangeSession) {
	session.Subscribe(types.KLineChannel, s.Symbol, types.SubscribeOptions{Interval: "1m"})
}
```

由于回测引擎是基于 K 线的引擎，要订阅市场交易，您需要检查是否在回测环境中：

```go
func (s *Strategy) Subscribe(session *bbgo.ExchangeSession) {
    if !bbgo.IsBackTesting {
        session.Subscribe(types.MarketTradeChannel, s.Symbol, types.SubscribeOptions{})
    }
}
```

要从市场数据流接收市场数据，您需要注册事件回调：

```go
func (s *Strategy) Run(ctx context.Context, orderExecutor bbgo.OrderExecutor, session *bbgo.ExchangeSession) error {
	session.MarketDataStream.OnKLineClosed(func(kline types.KLine) {
	    // 在这里处理收盘 K 线事件
	})
	session.MarketDataStream.OnMarketTrade(func(trade types.Trade) {
	    // 在这里处理市场交易事件
	})
}
```

在上面的示例中，我们将事件回调注册到当前交易所会话的市场数据流，这里的市场数据流对象是会话范围的市场数据流，因此它与也使用同一交易所会话的其他策略共享，因此您可能会收到不同交易对或时间间隔的 K 线。

最好添加一个条件来过滤 K 线事件：

```go
func (s *Strategy) Run(ctx context.Context, orderExecutor bbgo.OrderExecutor, session *bbgo.ExchangeSession) error {
    session.MarketDataStream.OnKLineClosed(func(kline types.KLine) {
        if kline.Symbol != s.Symbol || kline.Interval != s.Interval {
			return
        }
		// 在这里处理您的 K 线
    })
}
```

您也可以使用 KLineWith 方法将您的 K 线闭包与过滤条件包装在一起：

```go
func (s *Strategy) Run(ctx context.Context, orderExecutor bbgo.OrderExecutor, session *bbgo.ExchangeSession) error {
	session.MarketDataStream.OnKLineClosed(types.KLineWith("BTCUSDT", types.Interval1m, func(kline types.KLine) {
	    // 在这里处理您的 K 线
	})
}
```

请注意，当 Run() 方法执行时，用户数据流和市场数据流尚未连接。

## 提交订单

要下订单，您可以调用 `SubmitOrders` 交易所 API：

```go
createdOrders, err := session.Exchange.SubmitOrders(ctx, types.SubmitOrder{
    Symbol:   "BTCUSDT",
    Type:     types.OrderTypeLimit,
    Price:    fixedpoint.NewFromFloat(18000.0),
    Quantity: fixedpoint.NewFromFloat(1.0),
})
if err != nil {
    log.WithError(err).Errorf("can not submit orders")
}

log.Infof("createdOrders: %+v", createdOrders)
```

有一些预定义的订单类型您可以使用：

- `types.OrderTypeLimit`
- `types.OrderTypeMarket`
- `types.OrderTypeStopMarket`
- `types.OrderTypeStopLimit`
- `types.OrderTypeLimitMaker` - 强制订单成为挂单方。

虽然是加密货币市场，但上述订单类型实际上来自股票市场：

限价单是买入或卖出股票时对要支付的最大价格或要收到的最小价格（"限价"）进行限制的订单。如果订单成交，它只会在指定的限价或更好的价格成交。但是，不能保证执行。当您认为可以以低于当前报价的价格买入或以高于当前报价的价格卖出时，限价单可能是合适的。

市价单是以市场当前最佳可用价格买入或卖出股票的订单。市价单通常确保执行，但不保证指定价格。当主要目标是立即执行交易时，市价单是最优的。当您认为股票价格合适时，当您确定希望订单成交时，或者当您希望立即执行时，市价单通常是合适的。

止损单是一旦股票以或通过指定价格（"止损价"）交易时以市价买入或卖出股票的订单。如果股票达到止损价，订单将变为市价单，并以下一个可用市价成交。

## 用户数据流

UserDataStream 是与加密货币交易所的认证连接。您可以从用户数据流接收以下数据类型：

- OrderUpdate
- TradeUpdate
- BalanceUpdate

当您向交易所提交订单时，您可能想知道订单何时成交或未成交，用户数据流是让您接收订单更新事件的实时通知。

要从用户数据流获取订单更新：

```go
session.UserDataStream.OnOrderUpdate(func(order types.Order) {
	if order.Status == types.OrderStatusFilled {
		log.Infof("your order is filled: %+v", order)
    }
})
```

但是，订单更新只包含订单的状态、价格、数量，如果您提交市价单，您将不知道订单执行的实际价格。

一个订单可能被市场中不同大小的交易成交，通过收集交易，您可以计算订单执行的平均价格和您用于订单的总交易手续费。

如果您需要获取交易执行的详细信息，您需要交易更新事件：

```go
session.UserDataStream.OnTrade(func(trade types.Trade) {
    log.Infof("trade price %f, fee %f %s", trade.Price.Float64(), trade.Fee.Float64(), trade.FeeCurrency)
})
```

要监控您的余额变化，您可以使用余额更新事件回调：

```go
session.UserDataStream.OnBalanceUpdate(func(balances types.BalanceMap) {
    log.Infof("balance update: %+v", balances)
})
```

请注意，正如我们上面提到的，用户数据流是会话范围的流，这意味着您可能会收到其他策略的订单更新事件。

为了防止这种情况，您需要为您的策略管理您的活跃订单：

```go
activeBook := bbgo.NewActiveOrderBook("BTCUSDT")
activeBook.Bind(session.UserDataStream)
```

然后，当您创建一些订单时，您可以将您的订单注册到活跃订单簿，以便它可以管理订单更新：

```go
createdOrders, err := session.Exchange.SubmitOrders(ctx, types.SubmitOrder{
    Symbol:   "BTCUSDT",
    Type:     types.OrderTypeLimit,
    Price:    fixedpoint.NewFromFloat(18000.0),
    Quantity: fixedpoint.NewFromFloat(1.0),
})
if err != nil {
    log.WithError(err).Errorf("can not submit orders")
}

activeBook.Add(createdOrders...)
```

## 通知

您可以使用通知 API 向 Telegram 或 Slack 发送通知：

```go
bbgo.Notify(message)
bbgo.Notify(message, objs...)
bbgo.Notify(format, arg1, arg2, arg3, objs...)
bbgo.Notify(object, object2, object3)
```

请注意，如果您使用第三种格式，简单参数（float、bool、string... 等）将用于调用 fmt.Sprintf，额外的参数将作为附件呈现。

例如：

```go
bbgo.Notify("%s found support price: %f", "BTCUSDT", 19000.0, kline)
```

上面的调用将使用给定的浮点数 19000 呈现第一个格式字符串，然后将 kline 对象作为附件附加。

## 处理交易和盈亏

为了管理每个策略的交易和订单，BBGO 设计了一个订单执行器 API，帮助您从策略中收集相关的交易和订单，这样来自其他策略的交易不会干扰您的逻辑。

为此，您可以使用 *bbgo.GeneralOrderExecutor：

```go
var profitStats = types.NewProfitStats(s.Market)
var position = types.NewPositionFromMarket(s.Market)
var tradeStats = &types.TradeStats{}
orderExecutor := bbgo.NewGeneralOrderExecutor(session, s.Symbol, ID, instanceID, position)

// 绑定交易事件以更新盈亏统计
orderExecutor.BindProfitStats(profitStats)

// 绑定交易事件以更新交易统计
orderExecutor.BindTradeStats(tradeStats)
orderExecutor.Bind()
```

## 优雅关闭

当 BBGO 关闭时，您可能希望清理策略的未平仓订单，为此，您可以使用 OnShutdown API 注册您的处理程序。

```go
bbgo.OnShutdown(func(ctx context.Context, wg *sync.WaitGroup) {
    defer wg.Done()

    _, _ = fmt.Fprintln(os.Stderr, s.TradeStats.String())
    if err := s.orderExecutor.GracefulCancel(ctx) ; err != nil {
		log.WithError(err).Error("graceful cancel order error")
    }
})
```

## 持久化

当您需要调整参数并重启 BBGO 进程时，内存中的所有内容都会在重启后重置，我们如何保持这些数据？

尽管 BBGO 是用 Golang 编写的，但 BBGO 提供了一个有用的动态系统来帮助您持久化数据。

如果您有一些状态需要在关闭前保留，您可以简单地在字段上添加 `persistence` 结构体标签，BBGO 将自动保存和恢复您的状态。例如，

```go
type Strategy struct {
	Position    *types.Position    `persistence:"position"`
	ProfitStats *types.ProfitStats `persistence:"profit_stats"`
	TradeStats  *types.TradeStats  `persistence:"trade_stats"`
}
```

并记住在您的 bbgo.yaml 配置中添加 `persistence` 部分：

```yaml
persistence:
  redis:
    host: 127.0.0.1
    port: 6379
    db: 0
```

在策略的 Run 方法中，您需要检查这些字段是否为 nil，并且需要初始化它们：

```go
	if s.Position == nil {
		s.Position = types.NewPositionFromMarket(s.Market)
	}

	if s.ProfitStats == nil {
		s.ProfitStats = types.NewProfitStats(s.Market)
	}

	if s.TradeStats == nil {
		s.TradeStats = types.NewTradeStats(s.Symbol)
	}
```

就是这样。按 Ctrl-C，您应该看到 BBGO 保存您的策略状态。


## 退出方法集

要将内置退出方法集成到您的策略中，只需添加一个类型为 bbgo.ExitMethodSet 的字段：

```go
type Strategy struct {
	ExitMethods bbgo.ExitMethodSet `json:"exits"`
}

func (s *Strategy) Subscribe(session *bbgo.ExchangeSession) {
	s.ExitMethods.SetAndSubscribe(session, s)
}

func (s *Strategy) Run() {
    s.ExitMethods.Bind(session, s.orderExecutor)
}
```

然后您可以使用以下配置结构来配置您的退出设置，如下所示：

```yaml
- on: binance
  pivotshort:
    exits:
    # (0) roiStopLoss 是持仓 ROI（当前为价格变动）的止损百分比
    - roiStopLoss:
        percentage: 0.8%

    # (1) roiTakeProfit 用于通过持仓 ROI（当前为价格变动）的百分比强制获利
    # 当 ROI 超过百分比时强制获利。
    - roiTakeProfit:
        percentage: 35%

    # (2) 保护性止损 -- 短期
    - protectiveStopLoss:
        activationRatio: 0.6%
        stopLossRatio: 0.1%
        placeStopOrder: false

    # (3) 保护性止损 -- 长期
    - protectiveStopLoss:
        activationRatio: 5%
        stopLossRatio: 1%
        placeStopOrder: false

    # (4) lowerShadowTakeProfit 用于当下影线高度 / 最低价 > lowerShadowRatio 时获利
    # 您可以通过以下 SQL 获取简单统计：
    # SELECT ((close - low) / close) AS shadow_ratio FROM binance_klines WHERE symbol = 'ETHUSDT' AND `interval` = '5m' AND start_time > '2022-01-01' ORDER BY shadow_ratio DESC LIMIT 20;
    - lowerShadowTakeProfit:
        interval: 30m
        window: 99
        ratio: 3%

    # (5) cumulatedVolumeTakeProfit 用于当 K 线的累积计价货币成交量超过阈值时获利
    - cumulatedVolumeTakeProfit:
        interval: 5m
        window: 2
        minQuoteVolume: 200_000_000


```

