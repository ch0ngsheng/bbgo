package types

import (
	"fmt"
	"strings"
	"time"

	"github.com/slack-go/slack"

	"github.com/c9s/bbgo/pkg/fixedpoint"
	"github.com/c9s/bbgo/pkg/style"
	"github.com/c9s/bbgo/pkg/util/templateutil"
)

// Profit 盈亏结构体，存储盈亏（PnL）信息
// 包含单笔交易产生的盈亏、手续费、利润率等详细信息
type Profit struct {
	// 持仓相关字段
	// -------------------------------------------
	// Symbol 交易对符号，持仓所属的交易对
	Symbol string `json:"symbol"`
	// QuoteCurrency 计价货币
	QuoteCurrency string `json:"quoteCurrency" db:"quote_currency"`
	// BaseCurrency 基础货币
	BaseCurrency string `json:"baseCurrency" db:"base_currency"`
	// AverageCost 平均成本价格
	AverageCost fixedpoint.Value `json:"averageCost" db:"average_cost"`

	// 盈亏相关字段
	// -------------------------------------------
	// Profit 该笔交易产生的盈亏，负数表示亏损
	Profit fixedpoint.Value `json:"profit" db:"profit"`

	// NetProfit 净盈亏（盈亏 - 交易手续费）
	NetProfit fixedpoint.Value `json:"netProfit" db:"net_profit"`

	// ProfitMargin 利润率，盈亏与资本金额的百分比
	ProfitMargin fixedpoint.Value `json:"profitMargin" db:"profit_margin"`

	// NetProfitMargin 净利润率，净盈亏与资本金额的百分比
	NetProfitMargin fixedpoint.Value `json:"netProfitMargin" db:"net_profit_margin"`

	// 交易相关字段
	// --------------------------------------------
	// Trade 交易记录对象（不存储到数据库）
	Trade *Trade `json:"trade,omitempty" db:"-"`
	// TradeID 交易所交易 ID
	TradeID uint64 `json:"tradeID" db:"trade_id"`
	// OrderID 订单 ID
	OrderID uint64 `json:"orderID,omitempty"`
	// Side 交易方向（买入或卖出）
	Side SideType `json:"side" db:"side"`
	// IsBuyer 是否为买方
	IsBuyer bool `json:"isBuyer" db:"is_buyer"`
	// IsMaker 是否为挂单方（Maker）
	IsMaker bool `json:"isMaker" db:"is_maker"`
	// Price 成交价格
	Price fixedpoint.Value `json:"price" db:"price"`
	// Quantity 成交数量（基础货币）
	Quantity fixedpoint.Value `json:"quantity" db:"quantity"`
	// QuoteQuantity 成交金额（计价货币）
	QuoteQuantity fixedpoint.Value `json:"quoteQuantity" db:"quote_quantity"`

	// FeeInUSD 手续费（以 USD 计价）
	// 由于手续费币种可能不同，需要将交易手续费转换为 USD
	FeeInUSD fixedpoint.Value `json:"feeInUSD" db:"fee_in_usd"`
	// Fee 手续费金额
	Fee fixedpoint.Value `json:"fee" db:"fee"`
	// FeeCurrency 手续费币种
	FeeCurrency string `json:"feeCurrency" db:"fee_currency"`
	// Exchange 交易所名称
	Exchange ExchangeName `json:"exchange" db:"exchange"`
	// IsMargin 是否为保证金交易
	IsMargin bool `json:"isMargin" db:"is_margin"`
	// IsFutures 是否为合约交易
	IsFutures bool `json:"isFutures" db:"is_futures"`
	// IsIsolated 是否为逐仓保证金模式
	IsIsolated bool `json:"isIsolated" db:"is_isolated"`
	// TradedAt 交易时间
	TradedAt time.Time `json:"tradedAt" db:"traded_at"`

	// PositionOpenedAt 持仓开启时间（不存储到数据库）
	PositionOpenedAt time.Time `json:"positionOpenedAt" db:"-"`

	// 策略相关字段
	// Strategy 策略名称
	Strategy string `json:"strategy" db:"strategy"`
	// StrategyInstanceID 策略实例 ID
	StrategyInstanceID string `json:"strategyInstanceID" db:"strategy_instance_id"`
}

// SlackAttachment 返回盈亏的 Slack 消息附件格式
// 用于在 Slack 中展示盈亏信息，包含盈亏金额、利润率、交易金额等
func (p *Profit) SlackAttachment() slack.Attachment {
	var color = style.PnLColor(p.Profit)
	var title = fmt.Sprintf("%s PnL ", p.Symbol)
	title += style.PnLEmojiMargin(p.Profit, p.ProfitMargin, style.DefaultPnLLevelResolution) + " "
	title += style.PnLSignString(p.Profit) + " " + p.QuoteCurrency

	var fields []slack.AttachmentField

	if !p.NetProfit.IsZero() {
		val := fmt.Sprintf("%s %s (%s %s)", style.PnLSignString(p.Profit), p.QuoteCurrency, style.PnLSignString(p.NetProfit), p.QuoteCurrency)
		fields = append(fields, slack.AttachmentField{
			Title: "Profit",
			Value: val,
			Short: true,
		})
	}

	if !p.ProfitMargin.IsZero() {
		val := p.ProfitMargin.Percentage()

		if !p.NetProfitMargin.IsZero() {
			val += " (" + p.NetProfitMargin.Percentage() + ")"
		}

		fields = append(fields, slack.AttachmentField{
			Title: "Profit Margin",
			Value: val,
			Short: true,
		})
	}

	if !p.QuoteQuantity.IsZero() {
		fields = append(fields, slack.AttachmentField{
			Title: "Trade Amount",
			Value: p.QuoteQuantity.String() + " " + p.QuoteCurrency + " @ " + p.Price.String(),
			Short: true,
		})
	}

	if !p.FeeInUSD.IsZero() {
		fields = append(fields, slack.AttachmentField{
			Title: "Fee In USD",
			Value: p.FeeInUSD.String() + " USD",
			Short: true,
		})
	}

	if len(p.Strategy) != 0 {
		fields = append(fields, slack.AttachmentField{
			Title: "Strategy",
			Value: p.Strategy,
			Short: true,
		})
	}

	return slack.Attachment{
		Color:  color,
		Title:  title,
		Fields: fields,

		FooterIcon: ExchangeFooterIcon(p.Exchange),
		Footer:     strings.ToLower(p.Exchange.String()) + templateutil.Render(" traded at {{ . }}", p.TradedAt.Format(time.StampMilli)),
		// Footer:        "",
	}
}

// PlainText 返回盈亏的纯文本表示
// 用于 Telegram 等消息平台的消息格式
func (p *Profit) PlainText() string {
	var emoji string
	if !p.ProfitMargin.IsZero() {
		emoji = style.PnLEmojiMargin(p.Profit, p.ProfitMargin, style.DefaultPnLLevelResolution)
	} else {
		emoji = style.PnLEmojiSimple(p.Profit)
	}

	return fmt.Sprintf("%s trade profit %s %s %s (%s), net profit =~ %s %s (%s)",
		p.Symbol,
		emoji,
		p.Profit.String(), p.QuoteCurrency,
		p.ProfitMargin.Percentage(),
		p.NetProfit.String(), p.QuoteCurrency,
		p.NetProfitMargin.Percentage(),
	)
}

// PeriodProfitStats 定义某个时间段的盈亏统计
// TODO: 用于替换 ProfitStats 结构体中的 AccumulatedPnL 和 TodayPnL 字段
type PeriodProfitStats struct {
	// PnL 盈亏金额
	PnL fixedpoint.Value `json:"pnl,omitempty"`
	// NetProfit 净盈亏
	NetProfit fixedpoint.Value `json:"netProfit,omitempty"`
	// GrossProfit 总盈利（所有盈利交易的盈亏总和）
	GrossProfit fixedpoint.Value `json:"grossProfit,omitempty"`
	// GrossLoss 总亏损（所有亏损交易的盈亏总和）
	GrossLoss fixedpoint.Value `json:"grossLoss,omitempty"`
	// Volume 成交量（基础货币）
	Volume fixedpoint.Value `json:"volume,omitempty"`
	// VolumeInQuote 成交额（计价货币）
	VolumeInQuote fixedpoint.Value `json:"volumeInQuote,omitempty"`
	// MakerVolume 挂单成交量
	MakerVolume fixedpoint.Value `json:"makerVolume,omitempty"`
	// TakerVolume 吃单成交量
	TakerVolume fixedpoint.Value `json:"takerVolume,omitempty"`

	// 时间字段
	// LastTradeTime 最后交易时间
	LastTradeTime time.Time `json:"lastTradeTime,omitempty"`
	// StartTime 统计开始时间
	StartTime time.Time `json:"startTime,omitempty"`
	// EndTime 统计结束时间
	EndTime time.Time `json:"endTime,omitempty"`
}

// ProfitStats 盈亏统计结构体
// 存储累计和今日的盈亏统计数据
type ProfitStats struct {
	// Symbol 交易对符号
	Symbol string `json:"symbol"`
	// QuoteCurrency 计价货币
	QuoteCurrency string `json:"quoteCurrency"`
	// BaseCurrency 基础货币
	BaseCurrency string `json:"baseCurrency"`

	// AccumulatedPnL 累计盈亏
	AccumulatedPnL fixedpoint.Value `json:"accumulatedPnL,omitempty"`
	// AccumulatedNetProfit 累计净盈亏
	AccumulatedNetProfit fixedpoint.Value `json:"accumulatedNetProfit,omitempty"`
	// AccumulatedGrossProfit 累计总盈利
	AccumulatedGrossProfit fixedpoint.Value `json:"accumulatedGrossProfit,omitempty"`
	// AccumulatedGrossLoss 累计总亏损
	AccumulatedGrossLoss fixedpoint.Value `json:"accumulatedGrossLoss,omitempty"`
	// AccumulatedVolume 累计成交量
	AccumulatedVolume fixedpoint.Value `json:"accumulatedVolume,omitempty"`
	// AccumulatedSince 累计统计开始时间（Unix 时间戳）
	AccumulatedSince int64 `json:"accumulatedSince,omitempty"`

	// TodayPnL 今日盈亏
	TodayPnL fixedpoint.Value `json:"todayPnL,omitempty"`
	// TodayNetProfit 今日净盈亏
	TodayNetProfit fixedpoint.Value `json:"todayNetProfit,omitempty"`
	// TodayGrossProfit 今日总盈利
	TodayGrossProfit fixedpoint.Value `json:"todayGrossProfit,omitempty"`
	// TodayGrossLoss 今日总亏损
	TodayGrossLoss fixedpoint.Value `json:"todayGrossLoss,omitempty"`
	// TodaySince 今日统计开始时间（Unix 时间戳）
	TodaySince int64 `json:"todaySince,omitempty"`
}

// NewProfitStats 创建新的盈亏统计对象
// 根据市场信息初始化盈亏统计，所有字段初始化为零
func NewProfitStats(market Market) *ProfitStats {
	return &ProfitStats{
		Symbol:                 market.Symbol,
		QuoteCurrency:          market.QuoteCurrency,
		BaseCurrency:           market.BaseCurrency,
		AccumulatedPnL:         fixedpoint.Zero,
		AccumulatedNetProfit:   fixedpoint.Zero,
		AccumulatedGrossProfit: fixedpoint.Zero,
		AccumulatedGrossLoss:   fixedpoint.Zero,
		AccumulatedVolume:      fixedpoint.Zero,
		AccumulatedSince:       0,
		TodayPnL:               fixedpoint.Zero,
		TodayNetProfit:         fixedpoint.Zero,
		TodayGrossProfit:       fixedpoint.Zero,
		TodayGrossLoss:         fixedpoint.Zero,
		TodaySince:             0,
		// StartTime:              time.Now().UTC(),
		// EndTime:                time.Now().UTC(),
	}
}

// Init 初始化盈亏统计
// 已废弃：请使用 NewProfitStats 代替
// Deprecated: use NewProfitStats instead
func (s *ProfitStats) Init(market Market) {
	s.Symbol = market.Symbol
	s.BaseCurrency = market.BaseCurrency
	s.QuoteCurrency = market.QuoteCurrency
	if s.AccumulatedSince == 0 {
		s.AccumulatedSince = time.Now().Unix()
	}
}

// AddProfit 添加盈亏记录到统计中
// 自动更新累计和今日的盈亏统计，如果超过 24 小时则重置今日统计
func (s *ProfitStats) AddProfit(profit Profit) {
	if s.IsOver24Hours() {
		s.ResetToday(profit.TradedAt)
	}

	// since field guard
	if s.AccumulatedSince == 0 {
		s.AccumulatedSince = profit.TradedAt.Unix()
	}

	if s.TodaySince == 0 {
		var beginningOfTheDay = BeginningOfTheDay(profit.TradedAt.Local())
		s.TodaySince = beginningOfTheDay.Unix()
	}

	s.AccumulatedPnL = s.AccumulatedPnL.Add(profit.Profit)
	s.AccumulatedNetProfit = s.AccumulatedNetProfit.Add(profit.NetProfit)
	s.TodayPnL = s.TodayPnL.Add(profit.Profit)
	s.TodayNetProfit = s.TodayNetProfit.Add(profit.NetProfit)

	if profit.Profit.Sign() > 0 {
		s.AccumulatedGrossProfit = s.AccumulatedGrossProfit.Add(profit.Profit)
		s.TodayGrossProfit = s.TodayGrossProfit.Add(profit.Profit)
	} else if profit.Profit.Sign() < 0 {
		s.AccumulatedGrossLoss = s.AccumulatedGrossLoss.Add(profit.Profit)
		s.TodayGrossLoss = s.TodayGrossLoss.Add(profit.Profit)
	}

	// s.EndTime = profit.TradedAt.UTC()
}

// AddTrade 添加交易记录到统计中
// 更新累计成交量，如果超过 24 小时则重置今日统计
func (s *ProfitStats) AddTrade(trade Trade) {
	if s.IsOver24Hours() {
		s.ResetToday(trade.Time.Time())
	}

	s.AccumulatedVolume = s.AccumulatedVolume.Add(trade.Quantity)
}

// IsOver24Hours 检查自开始时间是否已超过 24 小时
// 用于判断是否需要重置今日统计
func (s *ProfitStats) IsOver24Hours() bool {
	if s.TodaySince == 0 {
		return false
	}

	return time.Since(time.Unix(s.TodaySince, 0)) >= 24*time.Hour
}

// ResetToday 重置今日统计
// 清空今日的所有盈亏数据，并将开始时间设置为指定日期的开始时间
func (s *ProfitStats) ResetToday(t time.Time) {
	s.TodayPnL = fixedpoint.Zero
	s.TodayNetProfit = fixedpoint.Zero
	s.TodayGrossProfit = fixedpoint.Zero
	s.TodayGrossLoss = fixedpoint.Zero

	var beginningOfTheDay = BeginningOfTheDay(t.Local())
	s.TodaySince = beginningOfTheDay.Unix()
}

// PlainText 返回盈亏统计的纯文本表示
// 用于 Telegram 等消息平台的消息格式，包含今日和累计的盈亏信息
func (s *ProfitStats) PlainText() string {
	since := time.Unix(s.AccumulatedSince, 0).Local()
	return fmt.Sprintf("%s Profit Today\n"+
		"Profit %s %s\n"+
		"Net profit %s %s\n"+
		"Gross Loss %s %s\n"+
		"Summary:\n"+
		"Accumulated Profit %s %s\n"+
		"Accumulated Net Profit %s %s\n"+
		"Accumulated Gross Loss %s %s\n"+
		"Since %s",
		s.Symbol,
		s.TodayPnL.String(), s.QuoteCurrency,
		s.TodayNetProfit.String(), s.QuoteCurrency,
		s.TodayGrossLoss.String(), s.QuoteCurrency,
		s.AccumulatedPnL.String(), s.QuoteCurrency,
		s.AccumulatedNetProfit.String(), s.QuoteCurrency,
		s.AccumulatedGrossLoss.String(), s.QuoteCurrency,
		since.Format(time.RFC822),
	)
}

// SlackAttachment 返回盈亏统计的 Slack 消息附件格式
// 用于在 Slack 中展示盈亏统计信息，包含今日和累计的盈亏数据
func (s *ProfitStats) SlackAttachment() slack.Attachment {
	var color = style.PnLColor(s.AccumulatedPnL)
	var title = fmt.Sprintf("%s Accumulated PnL %s %s", s.Symbol, style.PnLSignString(s.AccumulatedPnL), s.QuoteCurrency)

	since := time.Unix(s.AccumulatedSince, 0).Local()
	title += " Since " + since.Format(time.RFC822)

	var fields []slack.AttachmentField

	if !s.TodayPnL.IsZero() {
		fields = append(fields, slack.AttachmentField{
			Title: "P&L Today",
			Value: style.PnLSignString(s.TodayPnL) + " " + s.QuoteCurrency,
			Short: true,
		})
	}

	if !s.TodayNetProfit.IsZero() {
		fields = append(fields, slack.AttachmentField{
			Title: "Net Profit Today",
			Value: style.PnLSignString(s.TodayNetProfit) + " " + s.QuoteCurrency,
			Short: true,
		})
	}

	if !s.TodayGrossProfit.IsZero() {
		fields = append(fields, slack.AttachmentField{
			Title: "Gross Profit Today",
			Value: style.PnLSignString(s.TodayGrossProfit) + " " + s.QuoteCurrency,
			Short: true,
		})
	}

	if !s.TodayGrossLoss.IsZero() {
		fields = append(fields, slack.AttachmentField{
			Title: "Gross Loss Today",
			Value: style.PnLSignString(s.TodayGrossLoss) + " " + s.QuoteCurrency,
			Short: true,
		})
	}

	if !s.AccumulatedPnL.IsZero() {
		fields = append(fields, slack.AttachmentField{
			Title: "Accumulated P&L",
			Value: style.PnLSignString(s.AccumulatedPnL) + " " + s.QuoteCurrency,
		})
	}

	if !s.AccumulatedGrossProfit.IsZero() {
		fields = append(fields, slack.AttachmentField{
			Title: "Accumulated Gross Profit",
			Value: style.PnLSignString(s.AccumulatedGrossProfit) + " " + s.QuoteCurrency,
		})
	}

	if !s.AccumulatedGrossLoss.IsZero() {
		fields = append(fields, slack.AttachmentField{
			Title: "Accumulated Gross Loss",
			Value: style.PnLSignString(s.AccumulatedGrossLoss) + " " + s.QuoteCurrency,
		})
	}

	if !s.AccumulatedNetProfit.IsZero() {
		fields = append(fields, slack.AttachmentField{
			Title: "Accumulated Net Profit",
			Value: style.PnLSignString(s.AccumulatedNetProfit) + " " + s.QuoteCurrency,
		})
	}

	return slack.Attachment{
		Color:  color,
		Title:  title,
		Fields: fields,
		// Footer:        "",
	}
}
