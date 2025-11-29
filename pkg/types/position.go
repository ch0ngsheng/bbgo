package types

import (
	"fmt"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/slack-go/slack"

	"github.com/c9s/bbgo/pkg/fixedpoint"
	"github.com/c9s/bbgo/pkg/util/templateutil"
)

// PositionType 持仓类型
// 用于表示持仓的方向和状态
type PositionType string

const (
	// PositionShort 空头持仓
	PositionShort = PositionType("Short")
	// PositionLong 多头持仓
	PositionLong = PositionType("Long")
	// PositionClosed 已平仓
	PositionClosed = PositionType("Closed")
)

// ExchangeFee 交易所手续费率
// 存储交易所的挂单和吃单手续费率
type ExchangeFee struct {
	// MakerFeeRate 挂单手续费率
	MakerFeeRate fixedpoint.Value
	// TakerFeeRate 吃单手续费率
	TakerFeeRate fixedpoint.Value
}

// PositionRisk 持仓风险数据
// 存储持仓的风险相关信息，如杠杆、清算价格等
type PositionRisk struct {
	// Leverage 杠杆倍数
	Leverage fixedpoint.Value `json:"leverage,omitempty"`
	// LiquidationPrice 清算价格
	LiquidationPrice fixedpoint.Value `json:"liquidationPrice,omitempty"`

	// Symbol 交易对符号
	Symbol string `json:"symbol,omitempty"`
	// PositionSide 持仓方向（多头或空头）
	PositionSide PositionType `json:"positionSide,omitempty"`
	// EntryPrice 入场价格
	EntryPrice fixedpoint.Value `json:"entryPrice,omitempty"`
	// MarkPrice 标记价格
	MarkPrice fixedpoint.Value `json:"markPrice,omitempty"`
	// BreakEvenPrice 盈亏平衡价格
	BreakEvenPrice fixedpoint.Value `json:"breakEvenPrice,omitempty"`
	// PositionAmount 持仓数量
	PositionAmount fixedpoint.Value `json:"positionAmount,omitempty"`
	// UnrealizedPnL 未实现盈亏
	UnrealizedPnL fixedpoint.Value `json:"unrealizedPnL,omitempty"`
	// Notional 持仓名义价值
	Notional fixedpoint.Value `json:"notional,omitempty"`
	// InitialMargin 初始保证金
	InitialMargin fixedpoint.Value `json:"initialMargin,omitempty"`
	// MaintMargin 维持保证金
	MaintMargin fixedpoint.Value `json:"maintMargin,omitempty"`
	// PositionInitialMargin 持仓初始保证金
	PositionInitialMargin fixedpoint.Value `json:"positionInitialMargin,omitempty"`
	// OpenOrderInitialMargin 开仓订单初始保证金
	OpenOrderInitialMargin fixedpoint.Value `json:"openOrderInitialMargin,omitempty"`
	// Adl 自动减仓等级
	Adl fixedpoint.Value `json:"adl,omitempty"`
	// MarginAsset 保证金资产
	MarginAsset string `json:"marginAsset,omitempty"`
	// UpdateTime 更新时间
	UpdateTime MillisecondTimestamp `json:"updateTime,omitempty"`
}

// Position 持仓数据
// 存储持仓的完整信息，包括数量、成本、盈亏等
type Position struct {
	// Symbol 交易对符号
	Symbol string `json:"symbol" db:"symbol"`
	// BaseCurrency 基础货币
	BaseCurrency string `json:"baseCurrency" db:"base"`
	// QuoteCurrency 计价货币
	QuoteCurrency string `json:"quoteCurrency" db:"quote"`

	// Market 交易市场信息
	Market Market `json:"market,omitempty"`

	// Base 基础货币数量（正数表示多头，负数表示空头）
	Base fixedpoint.Value `json:"base" db:"base"`
	// Quote 计价货币数量
	Quote fixedpoint.Value `json:"quote" db:"quote"`
	// AverageCost 平均成本价格
	AverageCost fixedpoint.Value `json:"averageCost" db:"average_cost"`

	// FeeRate 手续费率（当前使用的）
	FeeRate *ExchangeFee `json:"feeRate,omitempty"`
	// ExchangeFeeRates 各交易所的手续费率映射表
	ExchangeFeeRates map[ExchangeName]ExchangeFee `json:"exchangeFeeRates"`

	// TotalFee 总手续费，以手续费币种为键存储总手续费数量
	TotalFee map[string]fixedpoint.Value `json:"totalFee" db:"-"`

	// FeeAverageCosts 手续费平均成本，以手续费币种为键存储平均成本
	// 例如：BNB -> 341.0
	FeeAverageCosts map[string]fixedpoint.Value `json:"feeAverageCosts" db:"-"`

	// OpenedAt 持仓开启时间（不存储到数据库）
	OpenedAt time.Time `json:"openedAt,omitempty" db:"-"`
	// ChangedAt 持仓变更时间
	ChangedAt time.Time `json:"changedAt,omitempty" db:"changed_at"`

	// Strategy 策略名称
	Strategy string `json:"strategy,omitempty" db:"strategy"`
	// StrategyInstanceID 策略实例 ID
	StrategyInstanceID string `json:"strategyInstanceID,omitempty" db:"strategy_instance_id"`

	// AccumulatedProfit 累计盈亏
	AccumulatedProfit fixedpoint.Value `json:"accumulatedProfit,omitempty" db:"accumulated_profit"`

	// closing 平仓标志，标记该持仓是否正在平仓
	closing bool

	sync.Mutex

	// modifyCallbacks 持仓修改回调函数列表
	// 当持仓被修改时，会调用这些回调函数
	modifyCallbacks []func(baseQty fixedpoint.Value, quoteQty fixedpoint.Value, price fixedpoint.Value)

	// ttl 持久化保存的生存时间
	ttl time.Duration
}

// PositionKey 持仓键
// 用于唯一标识一个持仓（交易对 + 方向）
type PositionKey struct {
	// Symbol 交易对符号
	Symbol string
	// Side 持仓方向
	Side PositionType
}

// NewPositionKey 创建新的持仓键
func NewPositionKey(symbol string, side PositionType) PositionKey {
	return PositionKey{
		Symbol: symbol,
		Side:   side,
	}
}

// SetTTL 设置持仓的生存时间
// 用于控制持仓在持久化存储中的保存时间
func (s *Position) SetTTL(ttl time.Duration) {
	if ttl.Nanoseconds() <= 0 {
		return
	}
	s.ttl = ttl
}

// Expiration 返回持仓的过期时间
func (s *Position) Expiration() time.Duration {
	return s.ttl
}

// CsvHeader 返回 CSV 文件的表头
// 用于导出持仓数据到 CSV 文件
func (p *Position) CsvHeader() []string {
	return []string{
		"symbol",
		"time",
		"average_cost",
		"base",
		"quote",
		"accumulated_profit",
	}
}

// CsvRecords 返回持仓的 CSV 记录行
// 将持仓数据转换为 CSV 格式的字符串数组
func (p *Position) CsvRecords() [][]string {
	if p.AverageCost.IsZero() && p.Base.IsZero() {
		return nil
	}

	return [][]string{
		{
			p.Symbol,
			p.ChangedAt.UTC().Format(time.RFC1123),
			p.AverageCost.String(),
			p.Base.String(),
			p.Quote.String(),
			p.AccumulatedProfit.String(),
		},
	}
}

// NewProfit 从当前持仓生成盈亏对象
// 根据交易记录和盈亏金额创建盈亏对象
func (p *Position) NewProfit(trade Trade, profit, netProfit fixedpoint.Value) Profit {
	return Profit{
		Symbol:        p.Symbol,
		QuoteCurrency: p.QuoteCurrency,
		BaseCurrency:  p.BaseCurrency,
		AverageCost:   p.AverageCost,
		// profit related fields
		Profit:          profit,
		NetProfit:       netProfit,
		ProfitMargin:    profit.Div(trade.QuoteQuantity),
		NetProfitMargin: netProfit.Div(trade.QuoteQuantity),

		// trade related fields
		Trade:         &trade,
		TradeID:       trade.ID,
		OrderID:       trade.OrderID,
		Side:          trade.Side,
		IsBuyer:       trade.IsBuyer,
		IsMaker:       trade.IsMaker,
		Price:         trade.Price,
		Quantity:      trade.Quantity,
		QuoteQuantity: trade.QuoteQuantity,
		// FeeInUSD:           0,
		Fee:         trade.Fee,
		FeeCurrency: trade.FeeCurrency,

		Exchange:           trade.Exchange,
		IsMargin:           trade.IsMargin,
		IsFutures:          trade.IsFutures,
		IsIsolated:         trade.IsIsolated,
		TradedAt:           trade.Time.Time(),
		Strategy:           p.Strategy,
		StrategyInstanceID: p.StrategyInstanceID,

		PositionOpenedAt: p.OpenedAt,
	}
}

// ROI 返回投资回报率（Return on Investment）
// ROI 是用于评估投资效率或盈利能力的绩效指标，或比较不同投资的效率
// ROI 试图直接衡量特定投资的回报金额相对于投资成本的比例
func (p *Position) ROI(price fixedpoint.Value) fixedpoint.Value {
	unrealizedProfit := p.UnrealizedProfit(price)
	cost := p.AverageCost.Mul(p.Base.Abs())
	return unrealizedProfit.Div(cost)
}

// NewMarketCloseOrder 创建市价平仓订单
// 根据指定的百分比创建市价平仓订单，用于部分或全部平仓
func (p *Position) NewMarketCloseOrder(percentage fixedpoint.Value) *SubmitOrder {
	base := p.GetBase()

	quantity := base.Abs()
	if percentage.Compare(fixedpoint.One) < 0 {
		quantity = quantity.Mul(percentage)
	}

	if quantity.Compare(p.Market.MinQuantity) < 0 {
		return nil
	}

	side := SideTypeSell
	sign := base.Sign()
	if sign == 0 {
		return nil
	} else if sign < 0 {
		side = SideTypeBuy
	}

	return &SubmitOrder{
		Symbol:           p.Symbol,
		Market:           p.Market,
		Type:             OrderTypeMarket,
		Side:             side,
		Quantity:         quantity,
		MarginSideEffect: SideEffectTypeAutoRepay,
	}
}

// IsDust 检查持仓是否为"灰尘持仓"（价值过小的持仓）
// 第一个参数是用于计算灰尘数量的价格，如果不提供则使用平均成本
func (p *Position) IsDust(a ...fixedpoint.Value) bool {
	price := p.AverageCost
	if len(a) > 0 {
		price = a[0]
	}

	base := p.Base.Abs()
	return p.Market.IsDustQuantity(base, price)
}

// GetAverageCost 获取平均成本价格
// 线程安全，使用互斥锁保护
func (p *Position) GetAverageCost() (averageCost fixedpoint.Value) {
	p.Lock()
	averageCost = p.AverageCost
	p.Unlock()
	return averageCost
}

// GetBase 获取基础货币数量
// 线程安全，使用互斥锁保护
// 基础货币数量可以为负数（负数表示空头持仓）
func (p *Position) GetBase() (base fixedpoint.Value) {
	p.Lock()
	base = p.Base
	p.Unlock()
	return base
}

// GetBaseAndAverageCost 获取基础货币数量和平均成本
// 线程安全，使用互斥锁保护，一次性获取两个值
func (p *Position) GetBaseAndAverageCost() (base fixedpoint.Value, averageCost fixedpoint.Value) {
	p.Lock()
	defer p.Unlock()

	base = p.Base
	averageCost = p.AverageCost
	return
}

// GetQuantity 获取持仓数量（绝对值）
// 调用 GetBase() 然后将数值转换为正数，作为数量处理
func (p *Position) GetQuantity() fixedpoint.Value {
	base := p.GetBase()
	return base.Abs()
}

// UnrealizedProfit 计算未实现盈亏
// 根据当前价格计算持仓的未实现盈亏
func (p *Position) UnrealizedProfit(price fixedpoint.Value) fixedpoint.Value {
	quantity := p.GetBase().Abs()

	if p.IsLong() {
		return price.Sub(p.AverageCost).Mul(quantity)
	} else if p.IsShort() {
		return p.AverageCost.Sub(price).Mul(quantity)
	}

	return fixedpoint.Zero
}

// OnModify 注册持仓修改回调函数
// 当持仓被修改时，会调用注册的回调函数
func (p *Position) OnModify(cb func(baseQty fixedpoint.Value, quoteQty fixedpoint.Value, price fixedpoint.Value)) {
	p.modifyCallbacks = append(p.modifyCallbacks, cb)
}

// EmitModify 触发持仓修改事件
// 调用所有注册的修改回调函数
func (p *Position) EmitModify(baseQty fixedpoint.Value, quoteQty fixedpoint.Value, price fixedpoint.Value) {
	for _, cb := range p.modifyCallbacks {
		cb(baseQty, quoteQty, price)
	}
}

// ModifyBase 修改持仓的基础货币数量
// 更新基础货币数量并触发修改事件
func (p *Position) ModifyBase(qty fixedpoint.Value) error {
	p.Base = qty

	p.EmitModify(p.Base, p.Quote, p.AverageCost)

	return nil
}

// ModifyQuote 修改持仓的计价货币数量
// 更新计价货币数量并触发修改事件
func (p *Position) ModifyQuote(qty fixedpoint.Value) error {
	p.Quote = qty

	p.EmitModify(p.Base, p.Quote, p.AverageCost)

	return nil
}

// ModifyAverageCost 修改持仓的平均成本
// 更新平均成本价格并触发修改事件
func (p *Position) ModifyAverageCost(price fixedpoint.Value) error {
	p.AverageCost = price

	p.EmitModify(p.Base, p.Quote, p.AverageCost)

	return nil
}

// FuturesPosition 合约持仓数据
// 用于合约交易的持仓信息
type FuturesPosition struct {
	// Symbol 交易对符号
	Symbol string `json:"symbol"`
	// BaseCurrency 基础货币
	BaseCurrency string `json:"baseCurrency"`
	// QuoteCurrency 计价货币
	QuoteCurrency string `json:"quoteCurrency"`

	// Market 交易市场信息
	Market Market `json:"market"`

	// Base 基础货币数量
	Base fixedpoint.Value `json:"base"`
	// Quote 计价货币数量
	Quote fixedpoint.Value `json:"quote"`
	// AverageCost 平均成本价格
	AverageCost fixedpoint.Value `json:"averageCost"`

	// FeeRate 手续费率（当前使用的）
	FeeRate *ExchangeFee `json:"feeRate,omitempty"`
	// ExchangeFeeRates 各交易所的手续费率映射表
	ExchangeFeeRates map[ExchangeName]ExchangeFee `json:"exchangeFeeRates"`

	// 合约数据字段
	// -------------------
	// Isolated 是否为逐仓保证金模式
	Isolated bool `json:"isolated"`

	// UpdateTime 持仓更新时间（Unix 时间戳）
	UpdateTime int64 `json:"updateTime"`

	// PositionSide 持仓方向（多头或空头）
	PositionSide PositionType `json:"positionSide"`

	// PositionRisk 持仓风险数据
	PositionRisk *PositionRisk
}

// NewPositionFromMarket 从市场信息创建新的持仓对象
// 使用市场信息初始化持仓的基本字段
func NewPositionFromMarket(market Market) *Position {
	if len(market.BaseCurrency) == 0 || len(market.QuoteCurrency) == 0 {
		panic("logical exception: missing market information, base currency or quote currency is empty")
	}

	return &Position{
		Symbol:        market.Symbol,
		BaseCurrency:  market.BaseCurrency,
		QuoteCurrency: market.QuoteCurrency,
		Market:        market,

		FeeAverageCosts:  make(map[string]fixedpoint.Value),
		TotalFee:         make(map[string]fixedpoint.Value),
		ExchangeFeeRates: make(map[ExchangeName]ExchangeFee),
	}
}

// NewPosition 创建新的持仓对象
// 指定交易对符号、基础货币和计价货币
func NewPosition(symbol, base, quote string) *Position {
	return &Position{
		Symbol:        symbol,
		BaseCurrency:  base,
		QuoteCurrency: quote,

		TotalFee:         make(map[string]fixedpoint.Value),
		FeeAverageCosts:  make(map[string]fixedpoint.Value),
		ExchangeFeeRates: make(map[ExchangeName]ExchangeFee),
	}
}

// addTradeFee 添加交易手续费
// 累加指定币种的手续费
func (p *Position) addTradeFee(trade Trade) {
	if p.TotalFee == nil {
		p.TotalFee = make(map[string]fixedpoint.Value)
	}
	p.TotalFee[trade.FeeCurrency] = p.TotalFee[trade.FeeCurrency].Add(trade.Fee)
}

// Reset 重置持仓
// 清空所有持仓数据，包括数量、成本、手续费等
func (p *Position) Reset() {
	p.Lock()
	defer p.Unlock()

	p.Base = fixedpoint.Zero
	p.Quote = fixedpoint.Zero
	p.AverageCost = fixedpoint.Zero
	p.TotalFee = make(map[string]fixedpoint.Value)
}

// SetFeeRate 设置手续费率
// 设置当前使用的手续费率
func (p *Position) SetFeeRate(exchangeFee ExchangeFee) {
	p.FeeRate = &exchangeFee
}

// SetExchangeFeeRate 设置指定交易所的手续费率
// 为特定交易所设置手续费率
func (p *Position) SetExchangeFeeRate(ex ExchangeName, exchangeFee ExchangeFee) {
	if p.ExchangeFeeRates == nil {
		p.ExchangeFeeRates = make(map[ExchangeName]ExchangeFee)
	}

	p.ExchangeFeeRates[ex] = exchangeFee
}

// SetFeeAverageCost 设置手续费的平均成本
// 为指定币种设置手续费的平均成本价格
func (p *Position) SetFeeAverageCost(currency string, cost fixedpoint.Value) {
	p.FeeAverageCosts[currency] = cost
}

// IsShort 检查是否为空头持仓
// 基础货币数量为负数表示空头
func (p *Position) IsShort() bool {
	return p.Base.Sign() < 0
}

// IsLong 检查是否为多头持仓
// 基础货币数量为正数表示多头
func (p *Position) IsLong() bool {
	return p.Base.Sign() > 0
}

// IsClosed 检查持仓是否已平仓
// 基础货币数量为零表示已平仓
func (p *Position) IsClosed() bool {
	return p.Base.Sign() == 0
}

// IsOpened 检查持仓是否已开启
// 持仓未平仓且不是灰尘持仓时返回 true
func (p *Position) IsOpened(currentPrice fixedpoint.Value) bool {
	return !p.IsClosed() && !p.IsDust(currentPrice)
}

// Type 返回持仓类型
// 根据基础货币数量的符号返回多头、空头或已平仓
func (p *Position) Type() PositionType {
	if p.Base.Sign() > 0 {
		return PositionLong
	} else if p.Base.Sign() < 0 {
		return PositionShort
	}
	return PositionClosed
}

// Side 返回持仓方向（交易方向）
// 多头返回买入，空头返回卖出，已平仓返回无方向
func (p *Position) Side() SideType {
	b := p.GetBase()
	if b.Sign() > 0 {
		return SideTypeBuy
	} else if b.Sign() < 0 {
		return SideTypeSell
	}

	return SideTypeNone
}

// SlackAttachment 返回持仓的 Slack 消息附件格式
// 用于在 Slack 中展示持仓信息
func (p *Position) SlackAttachment() slack.Attachment {
	p.Lock()
	defer p.Unlock()

	averageCost := p.AverageCost
	base := p.Base
	quote := p.Quote

	var posType = p.Type()
	var color = ""

	sign := p.Base.Sign()
	if sign == 0 {
		color = "#cccccc"
	} else if sign > 0 {
		color = "#228B22"
	} else if sign < 0 {
		color = "#DC143C"
	}

	title := templateutil.Render(string(posType)+` Position {{ .Symbol }} `, p) + " @ " + p.Market.FormatPrice(averageCost) + " " + p.QuoteCurrency

	desc := p.Market.FormatQuantity(base) + " @ " + p.Market.FormatPrice(averageCost) + " " + p.QuoteCurrency
	desc += " (" + quote.String() + " " + p.QuoteCurrency + ")"

	fields := []slack.AttachmentField{
		{Title: p.BaseCurrency + " / Average Cost", Value: desc, Short: false},
	}

	if p.TotalFee != nil {
		for feeCurrency, fee := range p.TotalFee {
			if fee.Sign() > 0 {
				fields = append(fields, slack.AttachmentField{
					Title: fmt.Sprintf("Fee (%s)", feeCurrency),
					Value: fee.String(),
					Short: true,
				})
			}
		}
	}

	footer := templateutil.Render("Last updated time: {{ . }}",
		time.Now().Format(time.RFC822))

	if !p.OpenedAt.IsZero() {
		footer += " opened at: " + p.OpenedAt.String()
	}

	if len(p.Strategy) > 0 {
		footer += " strategy: " + p.Strategy
	}

	if len(p.StrategyInstanceID) > 0 {
		footer += " instance: " + p.StrategyInstanceID
	}

	return slack.Attachment{
		// Pretext:       "",
		// Text:  text,
		Title:  title,
		Color:  color,
		Fields: fields,
		Footer: footer,
		// FooterIcon: "",
	}
}

// PlainText 返回持仓的纯文本表示
// 用于 Telegram 等消息平台的消息格式
func (p *Position) PlainText() (msg string) {
	posType := p.Type()
	msg = fmt.Sprintf("%s Position %s: average cost = %v, base = %v, quote = %v, opened at %s",
		posType,
		p.Symbol,
		p.AverageCost,
		p.Base,
		p.Quote,
		p.OpenedAt,
	)

	if p.TotalFee != nil {
		for feeCurrency, fee := range p.TotalFee {
			msg += fmt.Sprintf("\nfee (%s) = %v", feeCurrency, fee)
		}
	}

	return msg
}

// String 返回持仓的字符串表示
// 用于控制台输出和日志记录
func (p *Position) String() string {
	return fmt.Sprintf("POSITION %s: average cost = %v, base = %v, quote = %v, opened at %s",
		p.Symbol,
		p.AverageCost,
		p.Base,
		p.Quote,
		p.OpenedAt,
	)
}

// BindStream 绑定交易流更新回调并更新持仓
// 当收到交易更新时，自动更新持仓信息
func (p *Position) BindStream(stream Stream) {
	stream.OnTradeUpdate(func(trade Trade) {
		if p.Symbol == trade.Symbol {
			p.AddTrade(trade)
		}
	})
}

// SetClosing 设置平仓标志
// 返回是否成功设置（如果已经是平仓状态且再次设置为平仓，则返回 false）
func (p *Position) SetClosing(c bool) bool {
	p.Lock()
	defer p.Unlock()

	if p.closing && c {
		return false
	}

	p.closing = c
	return true
}

// IsClosing 检查持仓是否正在平仓
// 线程安全
func (p *Position) IsClosing() (c bool) {
	p.Lock()
	c = p.closing
	p.Unlock()
	return c
}

// AddTrades 批量添加交易记录到持仓
// 返回总盈亏金额、总净盈亏和是否产生盈亏
func (p *Position) AddTrades(trades []Trade) (fixedpoint.Value, fixedpoint.Value, bool) {
	var totalProfitAmount, totalNetProfit fixedpoint.Value
	for _, trade := range trades {
		if profit, netProfit, madeProfit := p.AddTrade(trade); madeProfit {
			totalProfitAmount = totalProfitAmount.Add(profit)
			totalNetProfit = totalNetProfit.Add(netProfit)
		}
	}

	return totalProfitAmount, totalNetProfit, !totalProfitAmount.IsZero()
}

// calculateFeeInQuote 计算手续费在计价货币中的价值
// 根据手续费币种和手续费率计算手续费的价值
func (p *Position) calculateFeeInQuote(td Trade) fixedpoint.Value {
	var quoteQuantity = td.QuoteQuantity

	if cost, ok := p.FeeAverageCosts[td.FeeCurrency]; ok {
		return td.Fee.Mul(cost)
	}

	if p.ExchangeFeeRates != nil {
		if exchangeFee, ok := p.ExchangeFeeRates[td.Exchange]; ok {
			if td.IsMaker {
				return exchangeFee.MakerFeeRate.Mul(quoteQuantity)
			} else {
				return exchangeFee.TakerFeeRate.Mul(quoteQuantity)
			}
		}
	}

	if p.FeeRate != nil {
		if td.IsMaker {
			return p.FeeRate.MakerFeeRate.Mul(quoteQuantity)
		} else {
			return p.FeeRate.TakerFeeRate.Mul(quoteQuantity)
		}
	}

	return fixedpoint.Zero
}

// AddTrade 添加交易记录到持仓
// 根据交易方向更新持仓数量、成本和盈亏
// 返回盈亏金额、净盈亏和是否产生盈亏
func (p *Position) AddTrade(td Trade) (profit fixedpoint.Value, netProfit fixedpoint.Value, madeProfit bool) {
	price := td.Price
	quantity := td.Quantity
	quoteQuantity := td.QuoteQuantity
	fee := td.Fee

	if quantity.IsZero() {
		return fixedpoint.Zero, fixedpoint.Zero, false
	}

	// calculated fee in quote (some exchange accounts may enable platform currency fee discount, like BNB)
	// convert platform fee token into USD values
	var feeInQuote = fixedpoint.Zero

	switch td.FeeCurrency {

	case p.BaseCurrency:
		// USD-M futures use the quote currency as the fee currency.
		if !td.IsFutures {
			quantity = quantity.Sub(fee)
		}

	case p.QuoteCurrency:
		if !td.IsFutures {
			quoteQuantity = quoteQuantity.Sub(fee)
		}

	default:
		if !td.Fee.IsZero() {
			feeInQuote = p.calculateFeeInQuote(td)
		}
	}

	p.Lock()
	defer p.Unlock()

	defer p.updateMetrics()

	// update changedAt field before we unlock in the defer func
	defer func() {
		p.ChangedAt = td.Time.Time()
	}()

	p.addTradeFee(td)

	// Base > 0 means we're in long position
	// Base < 0 means we're in short position
	switch td.Side {

	case SideTypeBuy:
		// was short position, now trade buy should cover the position
		if p.Base.Sign() < 0 {
			// convert short position to long position
			if p.Base.Add(quantity).Sign() > 0 {
				profit = p.AverageCost.Sub(price).Mul(p.Base.Neg())
				netProfit = p.AverageCost.Sub(price).Mul(p.Base.Neg()).Sub(feeInQuote)
				p.Base = p.Base.Add(quantity)
				p.Quote = p.Quote.Sub(quoteQuantity)
				p.AverageCost = price
				p.AccumulatedProfit = p.AccumulatedProfit.Add(profit)
				p.OpenedAt = td.Time.Time()
				return profit, netProfit, true
			} else {
				// after adding quantity it's still short position
				p.Base = p.Base.Add(quantity)
				p.Quote = p.Quote.Sub(quoteQuantity)
				profit = p.AverageCost.Sub(price).Mul(quantity)
				netProfit = p.AverageCost.Sub(price).Mul(quantity).Sub(feeInQuote)
				p.AccumulatedProfit = p.AccumulatedProfit.Add(profit)
				return profit, netProfit, true
			}
		}

		// before adding the quantity, it's already a dust position
		// then we should set the openedAt time
		if p.IsDust(td.Price) {
			p.OpenedAt = td.Time.Time()
		}

		// here the case is: base == 0 or base > 0
		divisor := p.Base.Add(quantity)

		p.AverageCost = p.AverageCost.Mul(p.Base).
			Add(quoteQuantity).
			Add(feeInQuote).
			Div(divisor)

		p.Base = p.Base.Add(quantity)
		p.Quote = p.Quote.Sub(quoteQuantity)
		return fixedpoint.Zero, fixedpoint.Zero, false

	case SideTypeSell:
		// was long position, the sell trade should reduce the base amount
		if p.Base.Sign() > 0 {
			// convert long position to short position
			if p.Base.Compare(quantity) < 0 {
				profit = price.Sub(p.AverageCost).Mul(p.Base)
				netProfit = price.Sub(p.AverageCost).Mul(p.Base).Sub(feeInQuote)
				p.Base = p.Base.Sub(quantity)
				p.Quote = p.Quote.Add(quoteQuantity)
				p.AverageCost = price
				p.AccumulatedProfit = p.AccumulatedProfit.Add(profit)
				p.OpenedAt = td.Time.Time()
				return profit, netProfit, true
			} else {
				p.Base = p.Base.Sub(quantity)
				p.Quote = p.Quote.Add(quoteQuantity)
				profit = price.Sub(p.AverageCost).Mul(quantity)
				netProfit = price.Sub(p.AverageCost).Mul(quantity).Sub(feeInQuote)
				p.AccumulatedProfit = p.AccumulatedProfit.Add(profit)
				return profit, netProfit, true
			}
		}

		// before subtracting the quantity, it's already a dust position
		// then we should set the openedAt time
		if p.IsDust(td.Price) {
			p.OpenedAt = td.Time.Time()
		}

		// handling short position, since Base here is negative we need to reverse the sign
		divisor := quantity.Sub(p.Base)

		p.AverageCost = p.AverageCost.Mul(p.Base.Neg()).
			Add(quoteQuantity).
			Sub(feeInQuote).
			Div(divisor)
		p.Base = p.Base.Sub(quantity)
		p.Quote = p.Quote.Add(quoteQuantity)

		return fixedpoint.Zero, fixedpoint.Zero, false
	}

	return fixedpoint.Zero, fixedpoint.Zero, false
}

// UpdateMetrics 更新持仓指标
// 线程安全，更新 Prometheus 指标
func (p *Position) UpdateMetrics() {
	p.Lock()
	p.updateMetrics()
	p.Unlock()
}

// updateMetrics 内部方法，更新持仓指标
// 只有当持仓定义了策略 ID 时才更新指标
func (p *Position) updateMetrics() {
	// update the position metrics only if the position defines the strategy ID
	if p.StrategyInstanceID == "" || p.Strategy == "" {
		return
	}

	labels := prometheus.Labels{
		"strategy_id":   p.StrategyInstanceID,
		"strategy_type": p.Strategy,
		"symbol":        p.Symbol,
	}
	positionAverageCostMetrics.With(labels).Set(p.AverageCost.Float64())
	positionBaseQuantityMetrics.With(labels).Set(p.Base.Float64())
	positionQuoteQuantityMetrics.With(labels).Set(p.Quote.Float64())
}
