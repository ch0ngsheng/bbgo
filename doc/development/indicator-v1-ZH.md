如何使用内置指标和创建新指标
-------------------------------------------------------

**注意：V1 指标将被弃用，请使用 V2 指标代替**

### 内置指标

在 bbgo 会话中，我们已经定义了几个内置指标。
我们可以引用实时数据，而无需担心处理市场数据订阅。
要使用内置指标，我们可以引用 `StandardIndicatorSet` 类型：

```go
// 定义在 pkg/bbgo/session.go
(*StandardIndicatorSet) BOLL(iw types.IntervalWindow, bandwidth float64) *indicator.BOLL
(*StandardIndicatorSet) SMA(iw types.IntervalWindow) *indicator.SMA
(*StandardIndicatorSet) EWMA(iw types.IntervalWindow) *indicator.EWMA
(*StandardIndicatorSet) STOCH(iw types.IntervalWindow) *indicator.STOCH
(*StandardIndicatorSet) VOLATILITY(iw types.IntervalWindow) *indicator.VOLATILITY
```

要从 `ExchangeSession` 获取 `*StandardIndicatorSet`，只需调用：

```go
indicatorSet, ok := session.StandardIndicatorSet("BTCUSDT") // 参数：交易对
```

在策略的 `Run` 函数中。

在策略的 `Subscribe` 函数中，只需订阅您想要查询的指标的时间间隔窗口上的 `KLineChannel`，您应该能够获取指标的最新数值。

但是，如果您想使用未在 `StandardIndicatorSet` 中定义的指标怎么办？例如，在 `pkg/indicators/ad.go` 中定义的 `AD` 指标？

以下是在策略代码中应该编写的简单示例：
```go
import (
	"context"
	"fmt"

	"github.com/c9s/bbgo/pkg/bbgo"
	"github.com/c9s/bbgo/pkg/types"
	"github.com/c9s/bbgo/pkg/indicator"
)

type Strategy struct {}

func (s *Strategy) Subscribe(session *bbgo.ExchangeSession) {
	session.Subscribe(types.KLineChannel, s.Symbol. types.SubscribeOptions{Interval: "1m"})
}

func (s *Strategy) Run(ctx context.Context, oe bbgo.OrderExecutor, session *bbgo.ExchangeSession) error {
	// 首先我们需要从交易所会话获取市场数据存储（缓存的市场数据）
	st, ok := session.MarketDataStore(s.Symbol)
	if !ok {
		...
		return err
	}
	// 设置时间框架大小
	window := types.IntervalWindow{Window: 10, Interval: types.Interval1m}
	// 构造 AD 指标
	AD := &indicator.AD{IntervalWindow: window}
	// 将指标绑定到数据存储，以便我们的回调可以被触发
	AD.Bind(st)
	AD.OnUpdate(func (ad float64) {
		fmt.Printf("现在我们得到了 ad: %f, 总长度: %d\n", ad, AD.Length())
	})
}
```

#### 贡献

尝试在 `pkg/indicator/` 文件夹中创建新指标，并添加 go generator 的编译提示：
```go
// go:generate callbackgen -type StructName
type StructName struct {
	...
	updateCallbacks []func(value float64)
}

```
并实现所需的接口方法：
```go

func (inc *StructName) Update(value float64) {
    // 指标计算在这里...
    // 推送值...
}

func (inc *StructName) PushK(k types.KLine) {
    inc.Update(k.Close.Float64())
}

// 自定义函数
func (inc *StructName) CalculateAndUpdate(kLines []types.KLine) {
    if len(inc.Values) == 0 {
        // 预加载或初始化
       	for _, k := range allKLines {
			inc.PushK(k)
		}

		inc.EmitUpdate(inc.Last())
    } else {
        // 仅更新新值
		k := allKLines[len(allKLines)-1]
		inc.PushK(k)
	    inc.EmitUpdate(calculatedValue) // 产生数据，广播给订阅者
    }
}

// 自定义函数
func (inc *StructName) handleKLineWindowUpdate(interval types.Interval, window types.KLineWindow) {
	// 按时间间隔过滤
	inc.CalculateAndUpdate(window)
}

// 必需
func (inc *StructName) Bind(updator KLineWindowUpdater) {
	updater.OnKLineWindowUpdate(inc.handleKLineWindowUpdate)
}
```

`KLineWindowUpdater` 接口目前定义在 `pkg/indicator/ewma.go` 中，将来可能会移出。

一旦实现完成，运行 `go generate` 来生成指标的回调函数。
您应该能够以与 `AD` 相同的方式实现策略并使用新指标。

#### 通用化

为了为指标用户提供更低的学习曲线，我们设计了 `types.Series` 接口。我们建议指标开发者也实现 `types.Series` 接口，以便在计算结果上提供更丰富的功能。要更深入地了解 `types.Series` 的工作原理，请参考 [doc/development/series.md](./series.md)

