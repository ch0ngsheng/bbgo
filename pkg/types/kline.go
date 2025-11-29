package types

import (
	"fmt"
	"time"

	"github.com/slack-go/slack"

	"github.com/c9s/bbgo/pkg/fixedpoint"
	"github.com/c9s/bbgo/pkg/style"
)

// Two 常量值 2，用于计算中间价等
var Two = fixedpoint.NewFromInt(2)

// Three 常量值 3，用于计算典型价等
var Three = fixedpoint.NewFromInt(3)

// Direction 定义 K 线的方向类型
// 用于表示价格走势的方向
type Direction int

const (
	// DirectionUp 上涨方向
	DirectionUp = 1
	// DirectionNone 无方向（横盘）
	DirectionNone = 0
	// DirectionDown 下跌方向
	DirectionDown = -1
)

// KLineOrWindow K 线或 K 线窗口的接口
// 定义了 K 线数据的通用操作方法
type KLineOrWindow interface {
	GetInterval() string
	Direction() Direction
	GetChange() fixedpoint.Value
	GetMaxChange() fixedpoint.Value
	GetThickness() fixedpoint.Value

	Mid() fixedpoint.Value
	GetOpen() fixedpoint.Value
	GetClose() fixedpoint.Value
	GetHigh() fixedpoint.Value
	GetLow() fixedpoint.Value

	BounceUp() bool
	BounceDown() bool
	GetUpperShadowRatio() fixedpoint.Value
	GetLowerShadowRatio() fixedpoint.Value

	SlackAttachment() slack.Attachment
}

// KLineQueryOptions K 线查询选项
// 用于指定查询 K 线数据的参数
type KLineQueryOptions struct {
	// Limit 返回的 K 线数量限制
	Limit int
	// StartTime 查询开始时间
	StartTime *time.Time
	// EndTime 查询结束时间
	EndTime *time.Time
}

// KLine K 线数据结构，使用币安（Binance）的 K 线作为标准结构
// 表示一个时间周期内的价格和成交量数据
type KLine struct {
	// GID 全局 ID，用于数据库存储的自增唯一标识符
	GID uint64 `json:"gid" db:"gid"`
	// Exchange 交易所名称
	Exchange ExchangeName `json:"exchange" db:"exchange"`

	// Symbol 交易对符号，例如 "BTCUSDT"、"ETHUSDC" 等
	Symbol string `json:"symbol" db:"symbol"`

	// StartTime K 线开始时间
	StartTime Time `json:"startTime" db:"start_time"`
	// EndTime K 线结束时间
	// 遵循币安规则，为避免结束时间与下一个开始时间重叠，如果结束时间（如 2023-01-01 01:00:00）
	// 与下一个开始时间间隔重叠，应在 EndTime 上减去 1 毫秒
	EndTime Time `json:"endTime" db:"end_time"`

	// Interval K 线时间间隔，如 1m、5m、1h、1d 等
	Interval Interval `json:"interval" db:"interval"`

	// Open 开盘价，该时间周期开始时的价格
	Open fixedpoint.Value `json:"open" db:"open"`
	// Close 收盘价，该时间周期结束时的价格
	Close fixedpoint.Value `json:"close" db:"close"`
	// High 最高价，该时间周期内的最高价格
	High fixedpoint.Value `json:"high" db:"high"`
	// Low 最低价，该时间周期内的最低价格
	Low fixedpoint.Value `json:"low" db:"low"`
	// Volume 成交量，基础货币的交易量
	Volume fixedpoint.Value `json:"volume" db:"volume"`
	// QuoteVolume 成交额，计价货币的交易量（价格 × 数量）
	QuoteVolume fixedpoint.Value `json:"quoteVolume" db:"quote_volume"`
	// TakerBuyBaseAssetVolume 主动买入基础货币数量（吃单买入量）
	TakerBuyBaseAssetVolume fixedpoint.Value `json:"takerBuyBaseAssetVolume" db:"taker_buy_base_volume"`
	// TakerBuyQuoteAssetVolume 主动买入计价货币数量（吃单买入金额）
	TakerBuyQuoteAssetVolume fixedpoint.Value `json:"takerBuyQuoteAssetVolume" db:"taker_buy_quote_volume"`

	// LastTradeID 最后成交的交易 ID
	LastTradeID uint64 `json:"lastTradeID" db:"last_trade_id"`
	// NumberOfTrades 该 K 线周期内的交易笔数
	NumberOfTrades uint64 `json:"numberOfTrades" db:"num_trades"`
	// Closed 是否已关闭，表示该 K 线周期是否已结束
	Closed bool `json:"closed" db:"closed"`
}

// ObjectID 返回 K 线的唯一对象标识符
// 格式：kline-{交易对}{时间间隔}{开始时间}
func (k *KLine) ObjectID() string {
	return "kline-" + k.Symbol + k.Interval.String() + k.StartTime.Time().Format(time.RFC3339)
}

// Set 设置 K 线的所有字段值
// 从另一个 K 线对象复制所有数据
func (k *KLine) Set(o *KLine) {
	k.GID = o.GID
	k.Exchange = o.Exchange
	k.Symbol = o.Symbol
	k.StartTime = o.StartTime
	k.EndTime = o.EndTime
	k.Interval = o.Interval
	k.Open = o.Open
	k.Close = o.Close
	k.High = o.High
	k.Low = o.Low
	k.Volume = o.Volume
	k.QuoteVolume = o.QuoteVolume
	k.TakerBuyBaseAssetVolume = o.TakerBuyBaseAssetVolume
	k.TakerBuyQuoteAssetVolume = o.TakerBuyQuoteAssetVolume
	k.LastTradeID = o.LastTradeID
	k.NumberOfTrades = o.NumberOfTrades
	k.Closed = o.Closed
}

// Merge 合并另一个 K 线数据到当前 K 线
// 更新结束时间、收盘价，取最高价和最低价，累加成交量等
func (k *KLine) Merge(o *KLine) {
	k.EndTime = o.EndTime
	k.Close = o.Close
	k.High = fixedpoint.Max(k.High, o.High)
	k.Low = fixedpoint.Min(k.Low, o.Low)
	k.Volume = k.Volume.Add(o.Volume)
	k.QuoteVolume = k.QuoteVolume.Add(o.QuoteVolume)
	k.TakerBuyBaseAssetVolume = k.TakerBuyBaseAssetVolume.Add(o.TakerBuyBaseAssetVolume)
	k.TakerBuyQuoteAssetVolume = k.TakerBuyQuoteAssetVolume.Add(o.TakerBuyQuoteAssetVolume)
	k.LastTradeID = o.LastTradeID
	k.NumberOfTrades += o.NumberOfTrades
	k.Closed = o.Closed
}

// GetStartTime 返回 K 线开始时间
func (k *KLine) GetStartTime() Time {
	return k.StartTime
}

// GetEndTime 返回 K 线结束时间
func (k *KLine) GetEndTime() Time {
	return k.EndTime
}

// GetInterval 返回 K 线时间间隔
func (k *KLine) GetInterval() Interval {
	return k.Interval
}

// Mid 返回 K 线的中间价（最高价和最低价的平均值）
func (k *KLine) Mid() fixedpoint.Value {
	return k.High.Add(k.Low).Div(Two)
}

// BounceUp 检查是否为向上反弹的 K 线
// 绿色蜡烛，开盘价和收盘价都接近最高价
func (k *KLine) BounceUp() bool {
	mid := k.Mid()
	trend := k.Direction()
	return trend > 0 && k.Open.Compare(mid) > 0 && k.Close.Compare(mid) > 0
}

// BounceDown 检查是否为向下反弹的 K 线
// 红色蜡烛，开盘价和收盘价都接近最低价
func (k *KLine) BounceDown() bool {
	mid := k.Mid()
	trend := k.Direction()
	return trend > 0 && k.Open.Compare(mid) < 0 && k.Close.Compare(mid) < 0
}

// Direction 返回 K 线的方向
// 比较收盘价和开盘价，返回上涨、下跌或横盘
func (k *KLine) Direction() Direction {
	o := k.GetOpen()
	c := k.GetClose()

	if c.Compare(o) > 0 {
		return DirectionUp
	} else if c.Compare(o) < 0 {
		return DirectionDown
	}
	return DirectionNone
}

// GetHigh 返回最高价
func (k *KLine) GetHigh() fixedpoint.Value {
	return k.High
}

// GetLow 返回最低价
func (k *KLine) GetLow() fixedpoint.Value {
	return k.Low
}

// GetOpen 返回开盘价
func (k *KLine) GetOpen() fixedpoint.Value {
	return k.Open
}

// GetClose 返回收盘价
func (k *KLine) GetClose() fixedpoint.Value {
	return k.Close
}

// GetMaxChange 返回最大价格变动（最高价 - 最低价）
func (k *KLine) GetMaxChange() fixedpoint.Value {
	return k.GetHigh().Sub(k.GetLow())
}

// GetAmplification 返回价格振幅（最大变动 / 最低价）
func (k *KLine) GetAmplification() fixedpoint.Value {
	return k.GetMaxChange().Div(k.GetLow())
}

// GetThickness 返回 K 线的厚度（实体占比）
// 1 表示厚实，0.1 表示细长，计算方式为：价格变动 / 最大变动
func (k *KLine) GetThickness() fixedpoint.Value {
	out := k.GetChange().Div(k.GetMaxChange())
	if out.Sign() < 0 {
		return out.Neg()
	}
	return out
}

// GetUpperShadowRatio 返回上影线比例
// 上影线高度与最大价格变动的比值
func (k *KLine) GetUpperShadowRatio() fixedpoint.Value {
	out := k.GetUpperShadowHeight().Div(k.GetMaxChange())
	if out.Sign() < 0 {
		return out.Neg()
	}
	return out
}

// GetUpperShadowHeight 返回上影线高度
// 最高价与开盘价或收盘价（取较大者）的差值
func (k *KLine) GetUpperShadowHeight() fixedpoint.Value {
	high := k.GetHigh()
	open := k.GetOpen()
	clos := k.GetClose()
	if open.Compare(clos) > 0 {
		return high.Sub(open)
	}
	return high.Sub(clos)
}

// GetLowerShadowRatio 返回下影线比例
// 下影线高度与最大价格变动的比值
func (k *KLine) GetLowerShadowRatio() fixedpoint.Value {
	out := k.GetLowerShadowHeight().Div(k.GetMaxChange())
	if out.Sign() < 0 {
		return out.Neg()
	}
	return out
}

// GetLowerShadowHeight 返回下影线高度
// 开盘价或收盘价（取较小者）与最低价的差值
func (k *KLine) GetLowerShadowHeight() fixedpoint.Value {
	low := k.Low
	if k.Open.Compare(k.Close) < 0 { // uptrend
		return k.Open.Sub(low)
	}

	// downtrend
	return k.Close.Sub(low)
}

// GetBody 返回 K 线实体高度（收盘价 - 开盘价）
func (k *KLine) GetBody() fixedpoint.Value {
	return k.GetChange()
}

// GetChange 返回价格变动（收盘价 - 开盘价）
func (k *KLine) GetChange() fixedpoint.Value {
	return k.Close.Sub(k.Open)
}

// Color 返回 K 线的颜色
// 上涨为绿色，下跌为红色，横盘为灰色
func (k *KLine) Color() string {
	if k.Direction() > 0 {
		return style.GreenColor
	} else if k.Direction() < 0 {
		return style.RedColor
	}
	return style.GrayColor
}

// String 返回 K 线的字符串表示
// 用于控制台输出和日志记录
func (k *KLine) String() string {
	return fmt.Sprintf("%s %s %s %s O: %.4f H: %.4f L: %.4f C: %.4f CHG: %.4f MAXCHG: %.4f V: %.4f QV: %.2f TBBV: %.2f",
		k.Exchange.String(),
		k.StartTime.Time().Format("2006-01-02 15:04"),
		k.Symbol, k.Interval, k.Open.Float64(), k.High.Float64(), k.Low.Float64(), k.Close.Float64(), k.GetChange().Float64(), k.GetMaxChange().Float64(), k.Volume.Float64(), k.QuoteVolume.Float64(), k.TakerBuyBaseAssetVolume.Float64())
}

// PlainText 返回 K 线的纯文本表示
// 用于 Telegram 等消息平台的消息格式
func (k *KLine) PlainText() string {
	return k.String()
}

// SlackAttachment 返回 K 线的 Slack 消息附件格式
// 用于在 Slack 中展示 K 线信息，包含所有关键指标
func (k *KLine) SlackAttachment() slack.Attachment {
	return slack.Attachment{
		Text:  fmt.Sprintf("*%s* KLine %s", k.Symbol, k.Interval),
		Color: k.Color(),
		Fields: []slack.AttachmentField{
			{Title: "Open", Value: k.Open.FormatString(2), Short: true},
			{Title: "High", Value: k.High.FormatString(2), Short: true},
			{Title: "Low", Value: k.Low.FormatString(2), Short: true},
			{Title: "Close", Value: k.Close.FormatString(2), Short: true},
			{Title: "Mid", Value: k.Mid().FormatString(2), Short: true},
			{Title: "Change", Value: k.GetChange().FormatString(2), Short: true},
			{Title: "Volume", Value: k.Volume.FormatString(2), Short: true},
			{Title: "Taker Buy Base Volume", Value: k.TakerBuyBaseAssetVolume.FormatString(2), Short: true},
			{Title: "Taker Buy Quote Volume", Value: k.TakerBuyQuoteAssetVolume.FormatString(2), Short: true},
			{Title: "Max Change", Value: k.GetMaxChange().FormatString(2), Short: true},
			{
				Title: "Thickness",
				Value: k.GetThickness().FormatString(4),
				Short: true,
			},
			{
				Title: "UpperShadowRatio",
				Value: k.GetUpperShadowRatio().FormatString(4),
				Short: true,
			},
			{
				Title: "LowerShadowRatio",
				Value: k.GetLowerShadowRatio().FormatString(4),
				Short: true,
			},
		},

		FooterIcon: ExchangeFooterIcon(k.Exchange),
		Footer:     k.StartTime.String() + " ~ " + k.EndTime.String(),
	}
}

// KLineWindow K 线窗口，表示一组连续的 K 线数据
// 用于技术分析和指标计算
type KLineWindow []KLine

// ReduceClose 累加所有 K 线的收盘价
// 返回所有收盘价的总和
func (k KLineWindow) ReduceClose() fixedpoint.Value {
	s := fixedpoint.Zero

	for _, kline := range k {
		s = s.Add(kline.GetClose())
	}

	return s
}

// Len 返回 K 线窗口的长度（K 线数量）
func (k KLineWindow) Len() int {
	return len(k)
}

// First 返回窗口中的第一条 K 线
func (k KLineWindow) First() KLine {
	return k[0]
}

// Last 返回窗口中的最后一条 K 线
func (k KLineWindow) Last() KLine {
	return k[len(k)-1]
}

// GetInterval 返回 K 线窗口的时间间隔
func (k KLineWindow) GetInterval() Interval {
	return k.First().Interval
}

// GetOpen 返回窗口第一条 K 线的开盘价
func (k KLineWindow) GetOpen() fixedpoint.Value {
	first := k.First()
	return first.GetOpen()
}

// GetClose 返回窗口最后一条 K 线的收盘价
func (k KLineWindow) GetClose() fixedpoint.Value {
	end := len(k) - 1
	return k[end].GetClose()
}

// GetHigh 返回窗口内所有 K 线的最高价
func (k KLineWindow) GetHigh() fixedpoint.Value {
	first := k.First()
	high := first.GetHigh()
	for _, line := range k {
		high = fixedpoint.Max(high, line.GetHigh())
	}

	return high
}

// GetLow 返回窗口内所有 K 线的最低价
func (k KLineWindow) GetLow() fixedpoint.Value {
	first := k.First()
	low := first.GetLow()
	for _, line := range k {
		low = fixedpoint.Min(low, line.GetLow())
	}

	return low
}

// GetChange 返回窗口的价格变动（最后收盘价 - 最初开盘价）
func (k KLineWindow) GetChange() fixedpoint.Value {
	return k.GetClose().Sub(k.GetOpen())
}

// GetMaxChange 返回窗口的最大价格变动（最高价 - 最低价）
func (k KLineWindow) GetMaxChange() fixedpoint.Value {
	return k.GetHigh().Sub(k.GetLow())
}

// GetAmplification 返回窗口的价格振幅（最大变动 / 最低价）
func (k KLineWindow) GetAmplification() fixedpoint.Value {
	return k.GetMaxChange().Div(k.GetLow())
}

// AllDrop 检查窗口内所有 K 线是否都是下跌
// 如果所有 K 线都是下跌方向，返回 true
func (k KLineWindow) AllDrop() bool {
	for _, n := range k {
		if n.Direction() >= 0 {
			return false
		}
	}
	return true
}

// AllRise 检查窗口内所有 K 线是否都是上涨
// 如果所有 K 线都是上涨方向，返回 true
func (k KLineWindow) AllRise() bool {
	for _, n := range k {
		if n.Direction() <= 0 {
			return false
		}
	}
	return true
}

// GetTrend 返回窗口的整体趋势
// 1 表示上涨，-1 表示下跌，0 表示横盘
func (k KLineWindow) GetTrend() int {
	o := k.GetOpen()
	c := k.GetClose()

	if c.Compare(o) > 0 {
		return 1
	} else if c.Compare(o) < 0 {
		return -1
	}
	return 0
}

// Color 返回窗口的颜色
// 上涨为绿色，下跌为红色，横盘为灰色
func (k KLineWindow) Color() string {
	if k.GetTrend() > 0 {
		return style.GreenColor
	} else if k.GetTrend() < 0 {
		return style.RedColor
	}
	return style.GrayColor
}

// Mid 返回窗口的中间价（最高价和最低价的平均值）
func (k KLineWindow) Mid() fixedpoint.Value {
	return k.GetHigh().Add(k.GetLow()).Div(Two)
}

// BounceUp 检查窗口是否为向上反弹
// 绿色蜡烛，开盘价和收盘价都接近最高价
func (k KLineWindow) BounceUp() bool {
	mid := k.Mid()
	trend := k.GetTrend()
	return trend > 0 && k.GetOpen().Compare(mid) > 0 && k.GetClose().Compare(mid) > 0
}

// BounceDown 检查窗口是否为向下反弹
// 红色蜡烛，开盘价和收盘价都接近最低价
func (k KLineWindow) BounceDown() bool {
	mid := k.Mid()
	trend := k.GetTrend()
	return trend > 0 && k.GetOpen().Compare(mid) < 0 && k.GetClose().Compare(mid) < 0
}

// Add 向窗口添加一条新的 K 线
func (k *KLineWindow) Add(line KLine) {
	*k = append(*k, line)
}

// Take 返回窗口的前 size 条 K 线
func (k KLineWindow) Take(size int) KLineWindow {
	return k[:size]
}

// Tail 返回窗口的最后 size 条 K 线
// 如果窗口长度小于等于 size，返回整个窗口的副本
func (k KLineWindow) Tail(size int) KLineWindow {
	length := len(k)
	if length <= size {
		win := make(KLineWindow, length)
		copy(win, k)
		return win
	}

	win := make(KLineWindow, size)
	copy(win, k[length-size:])
	return win
}

// Truncate 截断窗口，只保留最近的 size 条 K 线
// 移除旧的 K 线数据，如果窗口长度小于等于 size，则不进行截断
func (k *KLineWindow) Truncate(size int) {
	if len(*k) <= size {
		return
	}

	end := len(*k)
	start := max(end-size, 0)
	kn := (*k)[start:]
	*k = kn
}

// GetBody 返回窗口的实体高度（价格变动）
func (k KLineWindow) GetBody() fixedpoint.Value {
	return k.GetChange()
}

// GetThickness 返回窗口的厚度（实体占比）
// 价格变动与最大价格变动的比值
func (k KLineWindow) GetThickness() fixedpoint.Value {
	out := k.GetChange().Div(k.GetMaxChange())
	if out.Sign() < 0 {
		return out.Neg()
	}
	return out
}

// GetUpperShadowRatio 返回窗口的上影线比例
func (k KLineWindow) GetUpperShadowRatio() fixedpoint.Value {
	out := k.GetUpperShadowHeight().Div(k.GetMaxChange())
	if out.Sign() < 0 {
		return out.Neg()
	}
	return out
}

// GetUpperShadowHeight 返回窗口的上影线高度
func (k KLineWindow) GetUpperShadowHeight() fixedpoint.Value {
	high := k.GetHigh()
	open := k.GetOpen()
	clos := k.GetClose()
	if open.Compare(clos) > 0 {
		return high.Sub(open)
	}
	return high.Sub(clos)
}

// GetLowerShadowRatio 返回窗口的下影线比例
func (k KLineWindow) GetLowerShadowRatio() fixedpoint.Value {
	out := k.GetLowerShadowHeight().Div(k.GetMaxChange())
	if out.Sign() < 0 {
		return out.Neg()
	}
	return out
}

// GetLowerShadowHeight 返回窗口的下影线高度
func (k KLineWindow) GetLowerShadowHeight() fixedpoint.Value {
	low := k.GetLow()
	open := k.GetOpen()
	clos := k.GetClose()
	if open.Compare(clos) < 0 {
		return open.Sub(low)
	}
	return clos.Sub(low)
}

// SlackAttachment 返回 K 线窗口的 Slack 消息附件格式
// 用于在 Slack 中展示窗口信息
func (k KLineWindow) SlackAttachment() slack.Attachment {
	var first KLine
	var end KLine
	var windowSize = len(k)
	if windowSize > 0 {
		first = k[0]
		end = k[windowSize-1]
	}

	return slack.Attachment{
		Text:  fmt.Sprintf("*%s* KLineWindow %s x %d", first.Symbol, first.Interval, windowSize),
		Color: k.Color(),
		Fields: []slack.AttachmentField{
			{Title: "Open", Value: k.GetOpen().FormatString(2), Short: true},
			{Title: "High", Value: k.GetHigh().FormatString(2), Short: true},
			{Title: "Low", Value: k.GetLow().FormatString(2), Short: true},
			{Title: "Close", Value: k.GetClose().FormatString(2), Short: true},
			{Title: "Mid", Value: k.Mid().FormatPercentage(2), Short: true},
			{
				Title: "Change",
				Value: k.GetChange().FormatString(2),
				Short: true,
			},
			{
				Title: "Max Change",
				Value: k.GetMaxChange().FormatString(2),
				Short: true,
			},
			{
				Title: "Thickness",
				Value: k.GetThickness().FormatString(4),
				Short: true,
			},
			{
				Title: "UpperShadowRatio",
				Value: k.GetUpperShadowRatio().FormatString(4),
				Short: true,
			},
			{
				Title: "LowerShadowRatio",
				Value: k.GetLowerShadowRatio().FormatString(4),
				Short: true,
			},
		},
		Footer:     fmt.Sprintf("Since %s til %s", first.StartTime, end.EndTime),
		FooterIcon: "",
	}
}

// KLineCallback K 线回调函数类型
// 用于处理 K 线数据的回调函数
type KLineCallback func(k KLine)

// KValueType K 线数值类型
// 用于指定从 K 线中提取的数值类型
type KValueType int

const (
	// kOpUnknown 未知类型
	kOpUnknown KValueType = iota
	// kOpenValue 开盘价
	kOpenValue
	// kCloseValue 收盘价
	kCloseValue
	// kHighValue 最高价
	kHighValue
	// kLowValue 最低价
	kLowValue
	// kVolumeValue 成交量
	kVolumeValue
)

// High 返回最高价序列
// 用于技术指标计算
func (k *KLineWindow) High() Series {
	return &KLineSeries{
		lines: k,
		kv:    kHighValue,
	}
}

// Low 返回最低价序列
// 用于技术指标计算
func (k *KLineWindow) Low() Series {
	return &KLineSeries{
		lines: k,
		kv:    kLowValue,
	}
}

// Open 返回开盘价序列
// 用于技术指标计算
func (k *KLineWindow) Open() Series {
	return &KLineSeries{
		lines: k,
		kv:    kOpenValue,
	}
}

// Close 返回收盘价序列
// 用于技术指标计算
func (k *KLineWindow) Close() Series {
	return &KLineSeries{
		lines: k,
		kv:    kCloseValue,
	}
}

// Volume 返回成交量序列
// 用于技术指标计算
func (k *KLineWindow) Volume() Series {
	return &KLineSeries{
		lines: k,
		kv:    kVolumeValue,
	}
}

// KLineSeries K 线序列，实现 Series 接口
// 用于从 K 线窗口中提取特定类型的数值序列
type KLineSeries struct {
	// lines K 线窗口
	lines *KLineWindow
	// kv 数值类型（开盘价、收盘价、最高价、最低价或成交量）
	kv KValueType
}

// Index 返回序列中指定索引的值
func (k *KLineSeries) Index(i int) float64 {
	return k.Last(i)
}

// Last 返回序列中倒数第 i 个值（从后往前）
// i=0 表示最后一个值，i=1 表示倒数第二个值
func (k *KLineSeries) Last(i int) float64 {
	length := len(*k.lines)
	if length == 0 || length-i-1 < 0 {
		return 0
	}
	switch k.kv {
	case kOpenValue:
		return (*k.lines)[length-i-1].GetOpen().Float64()
	case kCloseValue:
		return (*k.lines)[length-i-1].GetClose().Float64()
	case kLowValue:
		return (*k.lines)[length-i-1].GetLow().Float64()
	case kHighValue:
		return (*k.lines)[length-i-1].GetHigh().Float64()
	case kVolumeValue:
		return (*k.lines)[length-i-1].Volume.Float64()
	}
	return 0
}

// Length 返回序列的长度（K 线数量）
func (k *KLineSeries) Length() int {
	return len(*k.lines)
}

var _ Series = &KLineSeries{}

// TradeWith 创建一个带交易对过滤的交易回调函数
// 只有当交易对匹配时才会执行回调函数
func TradeWith(symbol string, f func(trade Trade)) func(trade Trade) {
	return func(trade Trade) {
		if symbol != "" && trade.Symbol != symbol {
			return
		}

		f(trade)
	}
}

// KLineWith 创建一个带交易对和时间间隔过滤的 K 线回调函数
// 只有当交易对和时间间隔都匹配时才会执行回调函数
func KLineWith(symbol string, interval Interval, callback KLineCallback) KLineCallback {
	return func(k KLine) {
		if k.Symbol != symbol || (k.Interval != "" && k.Interval != interval) {
			return
		}
		callback(k)
	}
}

// KLineValueMapper K 线数值映射函数类型
// 用于从 K 线中提取特定数值
type KLineValueMapper func(k KLine) float64

// KLineOpenPriceMapper 返回 K 线的开盘价
func KLineOpenPriceMapper(k KLine) float64 {
	return k.Open.Float64()
}

// KLineClosePriceMapper 返回 K 线的收盘价
func KLineClosePriceMapper(k KLine) float64 {
	return k.Close.Float64()
}

// KLineTypicalPriceMapper 返回 K 线的典型价（最高价 + 最低价 + 收盘价）/ 3
func KLineTypicalPriceMapper(k KLine) float64 {
	return (k.High.Float64() + k.Low.Float64() + k.Close.Float64()) / 3.
}

// KLinePriceVolumeMapper 返回 K 线的价格成交量（收盘价 × 成交量）
func KLinePriceVolumeMapper(k KLine) float64 {
	return k.Close.Mul(k.Volume).Float64()
}

// KLineVolumeMapper 返回 K 线的成交量
func KLineVolumeMapper(k KLine) float64 {
	return k.Volume.Float64()
}

// KLineHLC3Mapper 返回 K 线的 HLC3 价格（最高价 + 最低价 + 收盘价）/ 3
func KLineHLC3Mapper(k KLine) float64 {
	return k.High.Add(k.Low).Add(k.Close).Div(Three).Float64()
}

// MapKLinePrice 将 K 线数组映射为价格数组
// 使用指定的映射函数从每条 K 线中提取数值
func MapKLinePrice(kLines []KLine, f KLineValueMapper) (prices []float64) {
	for _, k := range kLines {
		prices = append(prices, f(k))
	}

	return prices
}

// KLineLowPriceMapper 返回 K 线的最低价
func KLineLowPriceMapper(k KLine) float64 {
	return k.Low.Float64()
}

// KLineHighPriceMapper 返回 K 线的最高价
func KLineHighPriceMapper(k KLine) float64 {
	return k.High.Float64()
}

// ShrinkSlice 收缩切片到新大小，移除旧的 K 线数据
// 当切片长度超过阈值时，只保留最近的新大小数量的元素
func ShrinkSlice[S ~[]E, E comparable](slice S, thresholdLen, newSize int) S {
	curLen := len(slice)
	curCap := cap(slice)

	// newSize can't be larger than half of the current capacity
	if newSize > curCap/2 {
		newSize = curCap / 2
	}

	if curLen < thresholdLen || curLen <= newSize {
		return slice
	}

	start := curLen - newSize
	newSlice := make(S, newSize)
	copy(newSlice, slice[start:])
	return newSlice
}

// Validate 验证 K 线的必填字段是否有效
// 检查必填字段：Symbol（交易对）、Interval（时间间隔）、Open（开盘价）、
// Close（收盘价）、High（最高价）、Low（最低价）、StartTime（开始时间）、EndTime（结束时间）
// 如果验证失败则返回错误
func (k *KLine) Validate() error {
	if k.Symbol == "" {
		return fmt.Errorf("kline symbol is empty")
	}
	if k.Interval == "" {
		return fmt.Errorf("kline interval is empty")
	}
	if k.Open.Sign() <= 0 {
		return fmt.Errorf("kline open price must be positive, got %s", k.Open.String())
	}
	if k.Close.Sign() <= 0 {
		return fmt.Errorf("kline close price must be positive, got %s", k.Close.String())
	}
	if k.High.Sign() <= 0 {
		return fmt.Errorf("kline high price must be positive, got %s", k.High.String())
	}
	if k.Low.Sign() <= 0 {
		return fmt.Errorf("kline low price must be positive, got %s", k.Low.String())
	}

	if time.Time(k.StartTime).IsZero() {
		return fmt.Errorf("kline start time is zero")
	}
	if time.Time(k.EndTime).IsZero() {
		return fmt.Errorf("kline end time is zero")
	}
	return nil
}
