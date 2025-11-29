package types

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/slack-go/slack"

	"github.com/c9s/bbgo/pkg/fixedpoint"
	"github.com/c9s/bbgo/pkg/util/templateutil"
)

func init() {
	// make sure we can cast Trade to PlainText
	// 确保可以将 Trade 转换为 PlainText 接口
	_ = PlainText(Trade{})
	_ = PlainText(&Trade{})
}

// TradeSlice 线程安全的交易记录切片
// 用于存储和管理多个交易记录，支持并发访问
type TradeSlice struct {
	// mu 互斥锁，用于保护 Trades 切片的并发访问
	mu sync.Mutex
	// Trades 交易记录列表
	Trades []Trade
}

// NewTradeSlice 创建新的交易记录切片
// cap 参数指定切片的初始容量
func NewTradeSlice(cap int) *TradeSlice {
	return &TradeSlice{
		Trades: make([]Trade, 0, cap),
	}
}

// Copy 复制交易记录切片并返回副本
// 返回一个新的切片，包含所有交易记录的副本，线程安全
func (s *TradeSlice) Copy() []Trade {
	s.mu.Lock()
	slice := make([]Trade, len(s.Trades))
	copy(slice, s.Trades)
	s.mu.Unlock()

	return slice
}

// Reverse 反转交易记录切片的顺序
// 将切片中的交易记录从后往前排列
func (s *TradeSlice) Reverse() {
	slice := s.Trades
	for i, j := 0, len(slice)-1; i < j; i, j = i+1, j-1 {
		slice[i], slice[j] = slice[j], slice[i]
	}
}

// Append 向交易记录切片追加新的交易记录
// 线程安全，使用互斥锁保护
func (s *TradeSlice) Append(t Trade) {
	s.mu.Lock()
	s.Trades = append(s.Trades, t)
	s.mu.Unlock()
}

// Truncate 截断交易记录切片，只保留最近的 size 条记录
// 如果当前记录数大于 size，则只保留最后 size 条记录
func (s *TradeSlice) Truncate(size int) {
	s.mu.Lock()

	if len(s.Trades) > size {
		s.Trades = s.Trades[len(s.Trades)-1-size:]
	}

	s.mu.Unlock()
}

// Trade 表示一笔已成交的交易记录
// 包含交易的完整信息，如价格、数量、手续费、订单信息等
type Trade struct {
	// GID 全局 ID，用于数据库存储的自增唯一标识符
	GID int64 `json:"gid" db:"gid"`

	// ID 交易所交易 ID，由交易所分配的唯一标识符
	ID uint64 `json:"id" db:"id"`
	// OrderID 关联的订单 ID，该交易所属的订单
	OrderID uint64 `json:"orderID" db:"order_id"`
	// OrderUUID 订单 UUID，某些交易所使用的订单唯一标识符
	OrderUUID string `json:"orderUUID,omitempty" db:"order_uuid"`
	// Exchange 交易所名称
	Exchange ExchangeName `json:"exchange" db:"exchange"`
	// Price 成交价格
	Price fixedpoint.Value `json:"price" db:"price"`
	// Quantity 成交数量，基础货币的数量
	Quantity fixedpoint.Value `json:"quantity" db:"quantity"`
	// QuoteQuantity 成交金额，计价货币的数量（价格 × 数量）
	QuoteQuantity fixedpoint.Value `json:"quoteQuantity" db:"quote_quantity"`
	// Symbol 交易对符号，例如 "BTCUSDT"、"ETHUSDC" 等
	Symbol string `json:"symbol" db:"symbol"`

	// Side 交易方向，买入（BUY）或卖出（SELL）
	Side SideType `json:"side" db:"side"`
	// IsBuyer 是否为买方，true 表示主动买入，false 表示主动卖出
	IsBuyer bool `json:"isBuyer" db:"is_buyer"`
	// IsMaker 是否为挂单方（Maker），true 表示挂单，false 表示吃单（Taker）
	IsMaker bool `json:"isMaker" db:"is_maker"`
	// Time 成交时间
	Time Time `json:"tradedAt" db:"traded_at"`
	// Fee 手续费金额
	Fee fixedpoint.Value `json:"fee" db:"fee"`
	// FeeCurrency 手续费币种，支付手续费使用的货币
	FeeCurrency string `json:"feeCurrency" db:"fee_currency"`
	// FeeProcessing 手续费处理中标志，表示手续费是否正在处理（不存储到数据库）
	FeeProcessing bool `json:"feeProcessing" db:"-"`

	// FeeDiscounted 手续费是否已折扣
	// 当 FeeDiscounted = true 时，表示该交易使用了平台手续费代币进行折扣，手续费在交易外扣除
	// 默认为 false
	// 此字段仅用于 MAX 交易所（不存储到数据库）
	FeeDiscounted bool `json:"feeDiscounted" db:"-"`

	// IsMargin 是否为保证金交易
	IsMargin bool `json:"isMargin" db:"is_margin"`
	// IsFutures 是否为合约交易
	IsFutures bool `json:"isFutures" db:"is_futures"`
	// IsIsolated 是否为逐仓保证金模式
	IsIsolated bool `json:"isIsolated" db:"is_isolated"`

	// 以下字段为可空字段

	// StrategyID 执行该交易的策略 ID，用于标识是哪个策略产生的交易
	StrategyID sql.NullString `json:"strategyID" db:"strategy"`

	// PnL 盈亏值，该笔交易产生的盈亏金额
	PnL sql.NullFloat64 `json:"pnl" db:"pnl"`

	// InsertedAt 插入数据库的时间
	InsertedAt *Time `json:"insertedAt" db:"inserted_at"`

	// Tag 交易标签，用于标记和分类交易（不存储到数据库）
	Tag string `json:"tags" db:"-"`
}

// HasTag 检查交易是否具有指定的标签
// 返回 true 表示交易具有该标签
func (trade Trade) HasTag(tag string) bool {
	return trade.Tag == tag
}

// CsvHeader 返回 CSV 文件的表头
// 用于导出交易数据到 CSV 文件
func (trade Trade) CsvHeader() []string {
	return []string{"id", "order_id", "exchange", "symbol", "price", "quantity", "quote_quantity", "side", "is_buyer", "is_maker", "fee", "fee_currency", "time"}
}

// CsvRecords 返回交易的 CSV 记录行
// 将交易数据转换为 CSV 格式的字符串数组
func (trade Trade) CsvRecords() [][]string {
	return [][]string{
		{
			strconv.FormatUint(trade.ID, 10),
			strconv.FormatUint(trade.OrderID, 10),
			trade.Exchange.String(),
			trade.Symbol,
			trade.Price.String(),
			trade.Quantity.String(),
			trade.QuoteQuantity.String(),
			trade.Side.String(),
			strconv.FormatBool(trade.IsBuyer),
			strconv.FormatBool(trade.IsMaker),
			trade.Fee.String(),
			trade.FeeCurrency,
			trade.Time.Time().Format(time.RFC1123),
		},
	}
}

// PositionDelta 返回该交易对持仓的影响（持仓变化量）
// 买入交易返回正数数量，卖出交易返回负数数量
// 用于计算持仓变化
func (trade Trade) PositionDelta() fixedpoint.Value {
	q := trade.Quantity
	switch trade.Side {
	case SideTypeSell:
		return q.Neg()

	case SideTypeBuy:
		return q

	case SideTypeSelf:
		return fixedpoint.Zero
	}
	return fixedpoint.Zero
}

/*func trimTrailingZero(a string) string {
	index := strings.Index(a, ".")
	if index == -1 {
		return a
	}

	var c byte
	var i int
	for i = len(a) - 1; i >= 0; i-- {
		c = a[i]
		if c == '0' {
			continue
		} else if c == '.' {
			return a[0:i]
		} else {
			return a[0 : i+1]
		}
	}
	return a
}

func trimTrailingZero(a float64) string {
	return trimTrailingZero(fmt.Sprintf("%f", a))
}*/

// String 返回交易的详细字符串表示
// 用于控制台输出和日志记录，包含交易的所有关键信息
func (trade Trade) String() string {
	orderID := trade.OrderUUID
	if orderID == "" {
		orderID = strconv.FormatUint(trade.OrderID, 10)
	}
	return fmt.Sprintf("TRADE %s %s %4s %-4s @ %-6s | AMOUNT %s | FEE %s %s | OrderID %s | TID %d | %s | %s",
		trade.Exchange.String(),
		trade.Symbol,
		trade.Side,
		trade.Quantity.String(),
		trade.Price.String(),
		trade.QuoteQuantity.String(),
		trade.Fee.String(),
		trade.FeeCurrency,
		orderID,
		trade.ID,
		trade.Time.Time().Format(time.StampMilli),
		trade.Liquidity(),
	)
}

// PlainText 返回交易的纯文本表示
// 用于 Telegram 等消息平台的消息格式
func (trade Trade) PlainText() string {
	return fmt.Sprintf("Trade %s %s %s %s @ %s, amount %s, fee %s %s",
		trade.Exchange.String(),
		trade.Symbol,
		trade.Side,
		trade.Quantity.String(),
		trade.Price.String(),
		trade.QuoteQuantity.String(),
		trade.Fee.String(),
		trade.FeeCurrency)
}

// slackTradeTextTemplate Slack 交易消息模板
var slackTradeTextTemplate = ":handshake: Trade {{ .Symbol }} {{ .Side }} {{ .Quantity }} @ {{ .Price  }}"

// SlackAttachment 返回交易的 Slack 消息附件格式
// 用于在 Slack 中展示交易信息，包含交易的详细字段和颜色标识
func (trade Trade) SlackAttachment() slack.Attachment {
	var color = "#DC143C"

	if trade.IsBuyer {
		color = "#228B22"
	}

	liquidity := trade.Liquidity()
	text := templateutil.Render(slackTradeTextTemplate, trade)

	return slack.Attachment{
		Text: text,
		// Title: ...
		// Pretext: pretext,
		Color: color,
		Fields: []slack.AttachmentField{
			{Title: "Exchange", Value: trade.Exchange.String(), Short: true},
			{Title: "QuoteQuantity", Value: trade.QuoteQuantity.String(), Short: true},
			{Title: "Fee", Value: trade.Fee.String() + " " + trade.FeeCurrency, Short: true},
			{Title: "Liquidity", Value: liquidity, Short: true},
			{Title: "Order ID", Value: strconv.FormatUint(trade.OrderID, 10), Short: true},
		},
		FooterIcon: ExchangeFooterIcon(trade.Exchange),
		Footer:     strings.ToLower(trade.Exchange.String()) + templateutil.Render(" traded at {{ . }}", trade.Time.Time().Format(time.StampMilli)),
	}
}

// Liquidity 返回交易的流动性类型
// 返回 "MAKER"（挂单方）或 "TAKER"（吃单方）
func (trade Trade) Liquidity() (o string) {
	if trade.IsMaker {
		o = "MAKER"
	} else {
		o = "TAKER"
	}

	return o
}

// Key 返回交易的唯一键
// 用于标识和去重交易记录
func (trade Trade) Key() TradeKey {
	return TradeKey{
		Exchange: trade.Exchange,
		ID:       trade.ID,
		Side:     trade.Side,
	}
}

// TradeKey 交易的唯一键
// 由交易所、交易 ID 和交易方向组成，用于唯一标识一笔交易
type TradeKey struct {
	// Exchange 交易所名称
	Exchange ExchangeName
	// ID 交易 ID
	ID uint64
	// Side 交易方向
	Side SideType
}

// String 返回交易键的字符串表示
// 格式：交易所名称 + 交易 ID + 交易方向
func (k TradeKey) String() string {
	return k.Exchange.String() + strconv.FormatUint(k.ID, 10) + k.Side.String()
}

// Validate 验证交易的必填字段是否有效
// 检查交易的必填字段：Symbol（交易对）、Price（价格）、Quantity（数量）、Side（方向）、Time（时间）
// 如果验证失败则返回错误
func (trade Trade) Validate() error {
	if trade.Symbol == "" {
		return fmt.Errorf("trade symbol is empty")
	}
	if trade.Price.Sign() <= 0 {
		return fmt.Errorf("trade price must be positive, got %s", trade.Price.String())
	}
	if trade.Quantity.Sign() <= 0 {
		return fmt.Errorf("trade quantity must be positive, got %s", trade.Quantity.String())
	}
	if trade.Side != SideTypeBuy && trade.Side != SideTypeSell {
		return fmt.Errorf("trade side must be buy or sell, got %s", trade.Side.String())
	}
	if trade.Time.Time().IsZero() {
		return fmt.Errorf("trade time is zero")
	}

	return nil
}

// LogFields 返回用于结构化日志记录的字段映射
// 包含交易的关键信息，用于日志记录和调试
func (trade Trade) LogFields() logrus.Fields {
	orderID := trade.OrderUUID
	if orderID == "" {
		orderID = strconv.FormatUint(trade.OrderID, 10)
	}

	return logrus.Fields{
		"exchange":  trade.Exchange.String(),
		"symbol":    trade.Symbol,
		"side":      trade.Side,
		"order_id":  orderID,
		"trade_id":  trade.ID,
		"time":      trade.Time.Time().Format(time.RFC3339Nano),
		"liquidity": trade.Liquidity(),
	}
}
