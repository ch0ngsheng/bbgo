如何使用内置指标和添加新指标（V2）
=========================================================

## 使用内置指标

在 bbgo 会话中，我们已经定义了几个内置指标。

我们可以引用实时数据，而无需担心处理市场数据订阅。
要使用内置指标，调用 `Indicators(symbol)` 方法获取交易对的指标集，

```go
session.Indicators(symbol string) *IndicatorSet
```

IndicatorSet 是一个帮助您构造指标实例的辅助工具。
每个指标都是一个通过回调订阅上游的流。

我们将在以下部分从头开始解释指标的工作原理。

以下代码将创建一个 kLines 流，该流从 websocket 流实例订阅特定的 k 线：

```go
kLines := indicatorv2.KLines(stream, "BTCUSDT", types.Interval1m)
```

kLines 流是一个特殊的指标流，它订阅来自 websocket 流的 K 线事件。它在 `OnKLineClosed` 上注册回调，当触发 K 线事件时，它将 K 线推送到其系列中，然后触发所有订阅它的订阅者。

要从 kLines 流获取收盘价，只需将 kLines 流实例传递给 ClosedPrice 指标：

```go
closePrices := indicatorv2.ClosePrices(kLines)
```

当 K 线指标推送新的 K 线时，ClosePrices 流接收 K 线对象，然后从 K 线对象获取收盘价。

要获取指标（closePrices）的最新值，使用 Last(n) 方法，其中 n 从 0 开始：

```go
lastClosedPrice := closePrices.Last(0)
secondClosedPrice := closePrices.Last(1)
```

要创建 EMA 指标实例，再次，只需将 closePrice 指标传递给 SMA 流构造函数：

```go
ema := indicatorv2.EMA(closePrices, 17)
```

如果您想监听 EMA 值事件，在指标实例上添加回调：

```go
ema.OnUpdate(func(v float64) { .... })
```


将这些技术结合起来：

```go

// 使用点导入将构造函数用作辅助工具
import . "github.com/c9s/bbgo/pkg/indicator/v2"

func main() {
    // 您应该从 *bbgo.ExchangeSession 实例获取正确的流实例
    stream := &types.Stream{}
    
    ema := EMA(
        ClosePrices(
            KLines(stream, types.Interval1m)), 14)
    _ = ema
}
```


## 添加新指标

添加新指标非常简单。只需创建一个新结构体并将必要的参数作为结构体字段插入。

指标算法将在 `Calculate(v float64) float64` 方法中实现。

您可以将其视为一个简单的输入-输出模型：它接受一个 float64 数字作为输入，计算值，并返回一个 float64 数字作为输出。

```
[input float64] -> [Calculate] -> [output float64]
```

由于它将是一个 float64 值指标，我们将使用 `*types.Float64Series` 来存储我们的值，
`types.Float64Series` 是一个包含切片以存储 float64 值的结构体，其实现如下：

```go
type Float64Series struct {
	SeriesBase
	Float64Updater
	Slice floats.Slice
}
```

`Slice` 字段是一个 []float64 切片，
它提供了一些辅助方法，帮助您对 float64 切片进行一些计算。

Float64Updater 提供了一种让指标订阅更新值的方法：

```go
u := Float64Updater{}
u.OnUpdate(func(v float64) { ... })
u.OnUpdate(func(v float64) { ... })

// 触发回调
u.EmitUpdate(10.0)
```

现在您对 Float64Series 有了基本概念， 
我们可以开始实现我们的第一个指标结构：

```go
package indicatorv2

type EWMAStream struct {
    // 嵌入结构体以继承 Float64Series 方法
	*types.Float64Series

    // 我们需要的参数
	window     int
	multiplier float64
}
```

同样，由于它是一个 float64 值指标，我们使用 `*types.Float64Series` 来存储我们的值。

然后，添加指标流的构造函数：

```go
// 这里的 "source" 是您的值源
func EWMA(source types.Float64Source, window int) *EWMAStream {
	s := &EWMAStream{
		Float64Series: types.NewFloat64Series(),
		window:        window,
		multiplier:    2.0 / float64(1+window),
	}
	s.Bind(source, s)
	return s
}
```

其中 source 指的是您的上游值，例如 closePrices、openedPrices 或任何类型的 float64 系列。例如，Volume 也可以作为源。

Bind 方法调用 `Calculate()` 方法从上游源的回调中获取更新值。随后，它调用 EmitUpdate 来激活其订阅者的回调，
从而将更新值传递给所有订阅者。

接下来，在 Calculate 方法中编写您的算法：

```go
func (s *EWMAStream) Calculate(v float64) float64 {
    // 如果您需要最后一个数字来计算下一个值
    // 调用 s.Slice.Last(0)
    //
	last := s.Slice.Last(0)
	if last == 0.0 {
		return v
	}

	m := s.multiplier
	return (1.0-m)*last + m*v
}
```

有时您可能需要在指标内部存储中间值，您可以像这样添加类型为 Float64Series 的额外字段：

```go
type EWMAStream struct {
    // 嵌入结构体以继承 Float64Series 方法
	*types.Float64Series
	
	A *types.Float64Series
	B *types.Float64Series

    // 我们需要的参数
	window     int
	multiplier float64
}
```

在您的 `Calculate()` 方法中，您可以将值推送到这些 float64 系列中，例如：

```go
func (s *EWMAStream) Calculate(v float64) float64 {
    // 如果您需要最后一个数字来计算下一个值
    // 调用 s.Slice.Last(0)
	last := s.Slice.Last(0)
	if last == 0.0 {
		return v
	}
	
	// 如果您需要触发回调，使用 PushAndEmit
	s.A.Push(last / 2)
	s.B.Push(last / 3)

	m := s.multiplier
	return (1.0-m)*last + m*v
}
```


