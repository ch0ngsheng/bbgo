系列接口
-----------------------------------

Series 定义了指标数据的数据结构。

指标使用此系列接口来管理这些时间序列数据。

该接口允许策略开发者在切换类似指标时无需检查代码。  
信号贡献者或指标开发者也能够从现有接口函数中受益，例如 `Add`、`Mul`、`Minus` 和 `Div`，而无需重新造轮子。

bbgo 中的系列接口借鉴了 pinescript 中 `series` 类型的概念，允许我们按基于时间的反向顺序查询数据（创建较晚的数据将是系列中较早的对象）。目前，基于返回类型，我们在 [pkg/types/indicator.go](../../pkg/types/indicator.go) 中定义了两个接口：

```go
type Series interface {
	Last() float64       // 最新元素
	Index(i int) float64 // i >= 0，使用 i 作为索引以反向顺序查询 float64 数据
	Length() int         // 传入数组的数据长度
}
```

和 

```go
type BoolSeries interface {
	Last() bool       // 最新元素
	Index(i int) bool // i >= 0，使用 i 作为索引以反向顺序查询 bool 数据
	Length() int      // 传入数组的数据长度
}
```

Series 几乎在指标中到处使用以返回计算的数值结果，但 BoolSeries 的使用相当有限。目前，我们只使用 BoolSeries 来检查某个时间点是否满足某些条件。例如，在 `CrossOver` 和 `CrossUnder` 函数中，如果 `Last()` 返回 true，那么此时曲线可能发生了交叉事件。

#### 预期实现

计算可以在调用时完成（例如延迟初始化），或者在每次事件发生时预先计算（例如 K 线收盘）。如果是在调用时完成且计算是 CPU 密集型的，最好在结构体内部的某个地方缓存结果。还要记住始终在指标的结构体指针上实现 Series 接口，以便对指标的访问始终指向相同的内存空间。

#### 编译时检查

我们建议开发者在指标源文件中添加以下行：

```go
var _ types.Series = &INDICATOR_TYPENAME{}
// 将 INDICATOR_TYPENAME 更改为实现 types.Series 的结构体名称
```

如果接口中的任何方法未实现，这将生成编译时错误消息。

#### 扩展系列

除了简单的 Series 接口，我们还有 `types.SeriesExtend` 接口，它丰富了 `types.Series` 的功能。指标结构体可以通过嵌入匿名结构体 `types.SeriesBase` 并实例化为 `types.NewSeries()` 函数来简单地扩展到 `types.SeriesExtend` 类型。`types.SeriesExtend` 接口将常用函数（如 `Add`、`Reverse`、`Shift`、`Covariance` 和 `Entropy`）绑定到原始 `types.Series` 对象。请查看 [pkg/types/seriesbase_imp.go](../../pkg/types/seriesbase_imp.go) 了解可扩展的函数。

示例：

```go
a := types.NewQueue(3) // types.Queue 是一个 SeriesExtend 容器类型，它保存有限数量的浮点数
a.Update(100.)
a.Update(200.)
a.Update(300.)
assert.Equal(t, a.Sum(3), 600.)
```

#### 注意事项

避免使用 `floats.Slice` 保存无限数量的浮点数，除非您定期清理内存。操作大量数字数组会由于长的 malloc/dealloc 时间而对计算速度产生巨大影响。

