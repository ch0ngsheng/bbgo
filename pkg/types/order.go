package types

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/slack-go/slack"

	"github.com/c9s/bbgo/pkg/fixedpoint"
	"github.com/c9s/bbgo/pkg/types/currency"
	"github.com/c9s/bbgo/pkg/util/templateutil"
)

func init() {
	// make sure we can cast Order to PlainText
	// 确保可以将 Order 转换为 PlainText 接口
	_ = PlainText(Order{})
	_ = PlainText(&Order{})
}

// CancelReplaceModeType 定义取消替换订单的模式类型
// 用于控制取消替换订单操作的行为
type CancelReplaceModeType string

var (
	// StopOnFailure 表示如果取消订单失败，则停止替换操作
	StopOnFailure CancelReplaceModeType = "STOP_ON_FAILURE"
	// AllowFailure 表示即使取消订单失败，也允许继续执行替换操作
	AllowFailure CancelReplaceModeType = "ALLOW_FAILURE"
)

// TimeInForce 定义订单的有效期类型
// 用于指定订单在订单簿中的有效时间
type TimeInForce string

var (
	// TimeInForceGTC Good Till Cancel，订单一直有效直到被取消
	TimeInForceGTC TimeInForce = "GTC"
	// TimeInForceIOC Immediate Or Cancel，订单必须立即全部成交，否则取消未成交部分
	TimeInForceIOC TimeInForce = "IOC"
	// TimeInForceFOK Fill Or Kill，订单必须立即全部成交，否则整个订单被取消
	TimeInForceFOK TimeInForce = "FOK"
	// TimeInForceGTT Good Till Time，订单在指定时间之前有效（主要用于 Coinbase 交易所 API）
	TimeInForceGTT TimeInForce = "GTT" // for coinbase exchange api
)

// MarginOrderSideEffectType 定义保证金订单的副作用类型
// 用于指定保证金订单执行时的额外操作（如自动借贷、自动还款等）
type MarginOrderSideEffectType string

var (
	// SideEffectTypeNoSideEffect 无副作用，正常订单
	SideEffectTypeNoSideEffect MarginOrderSideEffectType = "NO_SIDE_EFFECT"
	// SideEffectTypeMarginBuy 保证金买入，自动借入计价货币
	SideEffectTypeMarginBuy MarginOrderSideEffectType = "MARGIN_BUY"
	// SideEffectTypeAutoRepay 自动还款，使用订单收益自动偿还债务
	SideEffectTypeAutoRepay MarginOrderSideEffectType = "AUTO_REPAY"
	// SideEffectTypeAutoBorrowRepay 自动借贷还款，先借入所需资金，然后使用收益自动还款
	SideEffectTypeAutoBorrowRepay MarginOrderSideEffectType = "AUTO_BORROW_REPAY"
)

// UnmarshalJSON 从 JSON 数据解析保证金订单副作用类型
// 支持多种字符串格式的兼容性解析（如 "BORROW"、"REPAY" 等）
func (t *MarginOrderSideEffectType) UnmarshalJSON(data []byte) error {
	var s string
	var err = json.Unmarshal(data, &s)
	if err != nil {
		return errors.Wrapf(err, "unable to unmarshal side effect type: %s", data)
	}

	switch strings.ToUpper(s) {

	case string(SideEffectTypeNoSideEffect), "":
		*t = SideEffectTypeNoSideEffect
		return nil

	case string(SideEffectTypeMarginBuy), "BORROW", "MARGINBUY":
		*t = SideEffectTypeMarginBuy
		return nil

	case string(SideEffectTypeAutoRepay), "REPAY", "AUTOREPAY":
		*t = SideEffectTypeAutoRepay
		return nil

	case string(SideEffectTypeAutoBorrowRepay), "BORROWREPAY", "AUTOBORROWREPAY":
		*t = SideEffectTypeAutoBorrowRepay
		return nil

	}

	return fmt.Errorf("invalid side effect type: %s", data)
}

// OrderType 定义订单类型
// 用于指定订单的执行方式和触发条件
//
//go:generate mapgen -type OrderType
type OrderType string

const (
	// OrderTypeLimit 限价订单，以指定价格或更优价格成交
	OrderTypeLimit OrderType = "LIMIT"
	// OrderTypeLimitMaker 限价做市订单，只作为挂单（maker），不会立即成交
	OrderTypeLimitMaker OrderType = "LIMIT_MAKER"
	// OrderTypeMarket 市价订单，以当前市场价格立即成交
	OrderTypeMarket OrderType = "MARKET"
	// OrderTypeStopLimit 止损限价订单，当价格达到止损价时，以限价方式下单
	OrderTypeStopLimit OrderType = "STOP_LIMIT"
	// OrderTypeStopMarket 止损市价订单，当价格达到止损价时，以市价方式下单
	OrderTypeStopMarket OrderType = "STOP_MARKET"

	// OrderTypeTakeProfitMarket 止盈市价订单，当价格达到止盈价时，以市价方式下单
	OrderTypeTakeProfitMarket OrderType = "TAKE_PROFIT_MARKET"
)

/*
func (t *OrderType) Scan(v interface{}) error {
	switch d := v.(type) {
	case string:
		*t = OrderType(d)

	default:
		return errors.New("order type scan error, type unsupported")

	}
	return nil
}
*/

// NoClientOrderID 表示没有客户端订单 ID 的常量值
const NoClientOrderID = "0"

// OrderStatus 定义订单状态类型
// 用于表示订单在生命周期中的不同状态
//
//go:generate mapgen -type OrderStatus
type OrderStatus string

const (
	// OrderStatusNew 新订单，订单已提交到订单簿但尚未成交
	OrderStatusNew OrderStatus = "NEW"

	// OrderStatusFilled 完全成交，订单已全部成交，这是终态
	OrderStatusFilled OrderStatus = "FILLED"

	// OrderStatusPartiallyFilled 部分成交，订单已部分成交，这是终态，订单可能最终被取消
	OrderStatusPartiallyFilled OrderStatus = "PARTIALLY_FILLED"

	// OrderStatusCanceled 已取消，订单被取消且未部分成交或完全成交
	OrderStatusCanceled OrderStatus = "CANCELED"

	// OrderStatusRejected 已拒绝，订单提交失败，被 API 拒绝
	OrderStatusRejected OrderStatus = "REJECTED"

	// OrderStatusExpired 已过期，订单已过期，这是终态
	OrderStatusExpired OrderStatus = "EXPIRED"
)

// Closed 检查订单状态是否为终态（已关闭）
// 返回 true 表示订单处于终态（已成交、已取消、已拒绝或已过期）
func (o OrderStatus) Closed() bool {
	return o == OrderStatusFilled ||
		o == OrderStatusCanceled ||
		o == OrderStatusRejected ||
		o == OrderStatusExpired
}

// SubmitOrder 表示待提交的订单信息
// 包含提交订单所需的所有参数，用于创建新订单
type SubmitOrder struct {
	// ClientOrderID 客户端订单 ID，由客户端生成的唯一标识符，用于跟踪订单
	ClientOrderID string `json:"clientOrderID,omitempty" db:"client_order_id"`

	// Symbol 交易对符号，例如 "BTCUSDT"、"ETHUSDC" 等
	Symbol string `json:"symbol" db:"symbol"`
	// Side 订单方向，买入（BUY）或卖出（SELL）
	Side SideType `json:"side" db:"side"`
	// Type 订单类型，如限价、市价、止损等
	Type OrderType `json:"orderType" db:"order_type"`

	// Price 订单价格，限价订单的指定价格
	Price fixedpoint.Value `json:"price" db:"price"`
	// Quantity 订单数量，要交易的基础货币数量
	Quantity fixedpoint.Value `json:"quantity" db:"quantity"`

	// AveragePrice 平均价格，目前仅用于回测场景
	AveragePrice fixedpoint.Value `json:"averagePrice,omitempty"`

	// StopPrice 止损价格，用于止损订单和止盈订单
	StopPrice fixedpoint.Value `json:"stopPrice,omitempty" db:"stop_price"`

	// Market 交易市场信息，包含交易对的详细配置（不序列化到 JSON）
	Market Market `json:"-" db:"-"`

	// TimeInForce 订单有效期，GTC（一直有效）、IOC（立即成交或取消）、FOK（全部成交或取消）
	TimeInForce TimeInForce `json:"timeInForce,omitempty" db:"time_in_force"`

	// GroupID 订单组 ID，用于将多个订单分组管理
	GroupID uint32 `json:"groupID,omitempty"`

	// QuoteID 报价 ID，用于场外交易（OTC）交易所
	QuoteID string `json:"quoteID,omitempty" db:"quote_id"`

	// MarginSideEffect 保证金订单副作用，用于保证金订单的额外操作
	// 可选值：NO_SIDE_EFFECT（无副作用）、AUTO_BORROW_REPAY（自动借贷还款）、
	// AUTO_REPAY（自动还款）、MARGIN_BUY（保证金买入）
	// 默认为 NO_SIDE_EFFECT
	MarginSideEffect MarginOrderSideEffectType `json:"marginSideEffect,omitempty"`

	// ReduceOnly 仅减仓，用于合约订单，表示该订单仅用于减少持仓规模
	ReduceOnly bool `json:"reduceOnly,omitempty" db:"reduce_only"`

	// ClosePosition 平仓，主要用于币安交易所，表示平掉所有持仓
	// 通常与 STOP_MARKET 或 TAKE_PROFIT_MARKET 订单类型一起使用
	ClosePosition bool `json:"closePosition,omitempty" db:"close_position"`

	// Tag 订单标签，用于标记和分类订单（不存储到数据库）
	Tag string `json:"tag,omitempty" db:"-"`
}

// AsOrder 将 SubmitOrder 转换为 Order 对象
// 用于将待提交订单转换为完整的订单对象，包含交易所信息
func (o SubmitOrder) AsOrder() *Order {
	return &Order{
		SubmitOrder: o,
		Exchange:    o.Market.Exchange,
	}
}

// LogFields 返回用于日志记录的字段映射
// 包含订单的关键信息，用于结构化日志记录
func (o *SubmitOrder) LogFields() logrus.Fields {
	fields := logrus.Fields{
		"symbol": o.Symbol,
	}

	if len(o.ClientOrderID) > 0 {
		fields["client_order_id"] = o.ClientOrderID
	}

	return fields
}

// AsQuery 将 SubmitOrder 转换为 OrderQuery 查询对象
// 用于根据订单信息查询订单状态
func (o *SubmitOrder) AsQuery() OrderQuery {
	return OrderQuery{
		Symbol:        o.Symbol,
		ClientOrderID: o.ClientOrderID,
	}
}

// In 返回订单的输入金额和货币类型
// 买入订单返回计价货币金额，卖出订单返回基础货币数量
func (o *SubmitOrder) In() (fixedpoint.Value, string) {
	switch o.Side {
	case SideTypeBuy:
		if o.AveragePrice.IsZero() {
			return o.Quantity.Mul(o.Price), o.Market.QuoteCurrency
		} else {
			return o.Quantity.Mul(o.AveragePrice), o.Market.QuoteCurrency
		}

	case SideTypeSell:
		return o.Quantity, o.Market.BaseCurrency

	}

	return fixedpoint.Zero, ""
}

// Out 返回订单的输出金额和货币类型
// 买入订单返回基础货币数量，卖出订单返回计价货币金额
func (o *SubmitOrder) Out() (fixedpoint.Value, string) {
	switch o.Side {
	case SideTypeBuy:
		return o.Quantity, o.Market.BaseCurrency

	case SideTypeSell:
		if o.AveragePrice.IsZero() {
			return o.Quantity.Mul(o.Price), o.Market.QuoteCurrency
		} else {
			return o.Quantity.Mul(o.AveragePrice), o.Market.QuoteCurrency
		}
	}

	return fixedpoint.Zero, ""
}

// String 返回订单的字符串表示
// 用于日志输出和调试
func (o *SubmitOrder) String() string {
	switch o.Type {
	case OrderTypeMarket:
		return fmt.Sprintf("SubmitOrder %s %s %s %s", o.Symbol, o.Type, o.Side, o.Quantity.String())
	}

	return fmt.Sprintf("SubmitOrder %s %s %s %s @ %s", o.Symbol, o.Type, o.Side, o.Quantity.String(), o.Price.String())
}

// PlainText 返回订单的纯文本表示
// 用于 Telegram 等消息平台的消息格式
func (o *SubmitOrder) PlainText() string {
	switch o.Type {
	case OrderTypeMarket:
		return fmt.Sprintf("SubmitOrder %s %s %s %s", o.Symbol, o.Type, o.Side, o.Quantity.String())
	}

	return fmt.Sprintf("SubmitOrder %s %s %s %s @ %s", o.Symbol, o.Type, o.Side, o.Quantity.String(), o.Price.String())
}

// SlackAttachment 返回订单的 Slack 消息附件格式
// 用于在 Slack 中展示订单信息，包含订单的详细字段
func (o *SubmitOrder) SlackAttachment() slack.Attachment {
	var fields = []slack.AttachmentField{
		{Title: "Symbol", Value: o.Symbol, Short: true},
		{Title: "Side", Value: string(o.Side), Short: true},
		{Title: "Price", Value: o.Price.String(), Short: true},
		{Title: "Quantity", Value: o.Quantity.String(), Short: true},
	}

	if o.Price.Sign() > 0 && o.Quantity.Sign() > 0 && len(o.Market.QuoteCurrency) > 0 {
		if currency.IsFiatCurrency(o.Market.QuoteCurrency) {
			fields = append(fields, slack.AttachmentField{
				Title: "Amount",
				Value: currency.USD.FormatMoney(o.Price.Mul(o.Quantity)),
				Short: true,
			})
		} else {
			fields = append(fields, slack.AttachmentField{
				Title: "Amount",
				Value: fmt.Sprintf("%s %s", o.Price.Mul(o.Quantity).String(), o.Market.QuoteCurrency),
				Short: true,
			})
		}
	}

	if len(o.ClientOrderID) > 0 {
		fields = append(fields, slack.AttachmentField{Title: "ClientOrderID", Value: o.ClientOrderID, Short: true})
	}

	if len(o.MarginSideEffect) > 0 {
		fields = append(fields, slack.AttachmentField{Title: "MarginSideEffect", Value: string(o.MarginSideEffect), Short: true})
	}

	return slack.Attachment{
		Color: SideToColorName(o.Side),
		Title: string(o.Type) + " Order " + string(o.Side),
		// Text:   "",
		Fields: fields,
	}
}

// OrderQuery 订单查询结构体
// 用于根据不同的标识符查询订单信息
type OrderQuery struct {
	// Symbol 交易对符号
	Symbol string
	// OrderID 交易所订单 ID（字符串格式）
	OrderID string
	// ClientOrderID 客户端订单 ID
	ClientOrderID string
	// OrderUUID 订单 UUID，某些交易所使用的唯一标识符
	OrderUUID string
}

// Order 表示完整的订单信息
// 包含订单的提交信息和执行状态，用于跟踪和管理订单的生命周期
type Order struct {
	SubmitOrder

	// Exchange 交易所名称
	Exchange ExchangeName `json:"exchange" db:"exchange"`

	// GID 全局 ID，用于关系型数据库存储，是自增的唯一标识符
	GID uint64 `json:"gid,omitempty" db:"gid"`
	// OrderID 交易所订单 ID，由交易所分配的唯一标识符
	OrderID uint64 `json:"orderID" db:"order_id"`
	// UUID 订单 UUID，某些交易所使用的通用唯一标识符
	UUID string `json:"uuid,omitempty" db:"uuid"`

	// Status 订单状态，表示订单当前的生命周期状态
	Status OrderStatus `json:"status" db:"status"`

	// OriginalStatus 原始状态，存储来自特定交易所的原始订单状态字符串（不存储到数据库）
	OriginalStatus string `json:"originalStatus,omitempty" db:"-"`

	// ExecutedQuantity 已成交数量，表示订单已经成交的基础货币数量
	ExecutedQuantity fixedpoint.Value `json:"executedQuantity" db:"executed_quantity"`

	// IsWorking 是否在订单簿中，表示订单是否仍在订单簿中（活跃订单）
	IsWorking bool `json:"isWorking" db:"is_working"`

	// CreationTime 创建时间，订单被创建的时间戳
	CreationTime Time `json:"creationTime" db:"created_at"`

	// UpdateTime 更新时间，订单最后一次更新的时间戳
	UpdateTime Time `json:"updateTime" db:"updated_at"`

	// IsFutures 是否为合约订单
	IsFutures bool `json:"isFutures,omitempty" db:"is_futures"`
	// IsMargin 是否为保证金订单
	IsMargin bool `json:"isMargin,omitempty" db:"is_margin"`
	// IsIsolated 是否为逐仓保证金模式
	IsIsolated bool `json:"isIsolated,omitempty" db:"is_isolated"`
}

// LogFields 返回用于日志记录的字段映射
// 包含订单的关键信息，用于结构化日志记录
func (o *Order) LogFields() logrus.Fields {
	fields := o.SubmitOrder.LogFields()
	fields["exchange"] = o.Exchange.String()
	fields["order_id"] = o.OrderID
	fields["status"] = o.Status

	if len(o.UUID) > 0 {
		fields["uuid"] = o.UUID
	}

	if len(o.ClientOrderID) > 0 {
		fields["client_order_id"] = o.ClientOrderID
	}

	return fields
}

// Update 使用新的订单信息更新当前订单
// 只接受时间戳更新的订单信息，确保订单状态不会回退
func (o *Order) Update(update Order) {
	// 如果更新的时间早于当前订单时间，则忽略此次更新
	if update.UpdateTime.Before(o.UpdateTime.Time()) {
		return
	}
	o.UpdateTime = update.UpdateTime
	if len(update.Status) > 0 {
		o.Status = update.Status
	}
	if len(update.OriginalStatus) > 0 {
		o.OriginalStatus = update.OriginalStatus
	}
	// 已成交数量应该只增不减
	if update.ExecutedQuantity.Compare(o.ExecutedQuantity) > 0 {
		o.ExecutedQuantity = update.ExecutedQuantity
	}
	// 只有当更新值大于 0 时才更新数量和价格
	if update.Quantity.Sign() > 0 {
		o.Quantity = update.Quantity
	}
	if update.Price.Sign() > 0 {
		o.Price = update.Price
	}
	o.IsWorking = update.IsWorking
}

// Validate 验证订单字段是否有效
// 检查订单的必填字段、订单状态一致性等，如果验证失败则返回错误
func (o *Order) Validate() error {
	if o.Symbol == "" {
		return fmt.Errorf("order validation failed: symbol is required")
	}
	if o.Side != SideTypeBuy && o.Side != SideTypeSell {
		return fmt.Errorf("order validation failed: invalid side: %v", o.Side)
	}
	if o.Type == "" {
		return fmt.Errorf("order validation failed: order type is required")
	}

	if o.Quantity.Sign() <= 0 {
		return fmt.Errorf("order validation failed: quantity must be positive")
	}

	if o.Type != OrderTypeMarket && o.Price.Sign() <= 0 {
		return fmt.Errorf("order validation failed: price must be positive for non-market orders")
	}

	if !ValidateOrderStatus(o.Status) {
		return fmt.Errorf("order validation failed: invalid order status: %v", o.Status)
	}

	switch o.Status {
	case OrderStatusNew:
		if o.ExecutedQuantity.Sign() != 0 {
			return fmt.Errorf("order validation failed: executed quantity must be zero for new orders")
		}

	case OrderStatusPartiallyFilled:
		if o.ExecutedQuantity.Sign() <= 0 {
			return fmt.Errorf("order validation failed: executed quantity must be positive for partially filled orders")
		}

	case OrderStatusFilled:
		if o.ExecutedQuantity.Compare(o.Quantity) != 0 {
			return fmt.Errorf("order validation failed: executed quantity must be equal to quantity for filled orders")
		}

	}

	if !ValidateOrderType(o.Type) {
		return fmt.Errorf("order validation failed: invalid order type: %v", o.Type)
	}

	return nil
}

// GetRemainingQuantity 获取订单的剩余未成交数量
// 返回订单总数量减去已成交数量的差值
func (o *Order) GetRemainingQuantity() fixedpoint.Value {
	return o.Quantity.Sub(o.ExecutedQuantity)
}

// AsQuery 将 Order 转换为 OrderQuery 查询对象
// 用于根据订单信息查询订单状态
func (o Order) AsQuery() OrderQuery {
	return OrderQuery{
		Symbol:    o.Symbol,
		OrderID:   strconv.FormatUint(o.OrderID, 10),
		OrderUUID: o.UUID,
	}
}

// CsvHeader 返回 CSV 文件的表头
// 用于导出订单数据到 CSV 文件
func (o Order) CsvHeader() []string {
	return []string{
		"order_id",
		"symbol",
		"side",
		"order_type",
		"status",
		"price",
		"quantity",
		"creation_time",
		"update_time",
		"tag",
	}
}

// CsvRecords 返回订单的 CSV 记录行
// 将订单数据转换为 CSV 格式的字符串数组
func (o Order) CsvRecords() [][]string {
	return [][]string{
		{
			strconv.FormatUint(o.OrderID, 10),
			o.Symbol,
			string(o.Side),
			string(o.Type),
			string(o.Status),
			o.Price.String(),
			o.Quantity.String(),
			o.CreationTime.Time().Local().Format(time.RFC1123),
			o.UpdateTime.Time().Local().Format(time.RFC1123),
			o.Tag,
		},
	}
}

// ObjectID 返回订单的唯一对象标识符
// 格式：order-{交易所}-{交易对}-{订单ID}
func (o *Order) ObjectID() string {
	return "order-" + o.Exchange.String() + "-" + o.Symbol + "-" + strconv.FormatUint(o.OrderID, 10)
}

// Backup 备份当前订单的剩余数量到 SubmitOrder 对象
// 用于在需要恢复订单时重新提交订单，数量为总数量减去已成交数量
// 注意：ClientOrderID 会被清空，因为不能重复使用
func (o Order) Backup() SubmitOrder {
	so := o.SubmitOrder
	so.Quantity = o.Quantity.Sub(o.ExecutedQuantity)

	// ClientOrderID 不能重复使用
	so.ClientOrderID = ""
	return so
}

// String 返回订单的详细字符串表示
// 包含订单的所有关键信息，用于日志输出和调试
func (o Order) String() string {
	var orderID string
	if o.UUID != "" {
		orderID = fmt.Sprintf("UUID %s (%d)", o.UUID, o.OrderID)
	} else {
		orderID = strconv.FormatUint(o.OrderID, 10)
	}

	desc := fmt.Sprintf("ORDER %s | %s | %s | %s %-4s |",
		o.Exchange.String(),
		orderID,
		o.Symbol,
		o.Type,
		o.Side,
	)

	switch o.Type {
	case OrderTypeStopLimit, OrderTypeStopMarket, OrderTypeTakeProfitMarket:
		desc += " stop@ " + o.StopPrice.String() + " ->"
	}

	desc += fmt.Sprintf(" %s/%s @ %s", o.ExecutedQuantity.String(),
		o.Quantity.String(),
		o.Price.String())

	desc += " | " + string(o.Status) + " | "

	desc += time.Time(o.CreationTime).UTC().Format(time.StampMilli)

	if time.Time(o.UpdateTime).IsZero() {
		desc += " -> 0"
	} else {
		desc += " -> " + time.Time(o.UpdateTime).UTC().Format(time.StampMilli)
	}

	return desc
}

// PlainText 返回订单的纯文本表示
// 用于 Telegram 等消息平台的消息格式
func (o Order) PlainText() string {
	return fmt.Sprintf("Order %s %s %s %s @ %s %s/%s -> %s",
		o.Exchange.String(),
		o.Symbol,
		o.Type,
		o.Side,
		o.Price.String(),
		o.ExecutedQuantity.String(),
		o.Quantity.String(),
		o.Status)
}

// SlackAttachment 返回订单的 Slack 消息附件格式
// 用于在 Slack 中展示订单信息，包含订单的详细字段和状态图标
func (o Order) SlackAttachment() slack.Attachment {
	var fields = []slack.AttachmentField{
		{Title: "Symbol", Value: o.Symbol, Short: true},
		{Title: "Side", Value: string(o.Side), Short: true},
		{Title: "Price", Value: o.Price.String(), Short: true},
		{
			Title: "Executed Quantity",
			Value: o.ExecutedQuantity.String() + "/" + o.Quantity.String(),
			Short: true,
		},
	}

	fields = append(fields, slack.AttachmentField{
		Title: "ID",
		Value: strconv.FormatUint(o.OrderID, 10),
		Short: true,
	})

	orderStatusIcon := ""

	switch o.Status {
	case OrderStatusNew:
		orderStatusIcon = ":new:"
	case OrderStatusCanceled:
		orderStatusIcon = ":eject:"
	case OrderStatusPartiallyFilled:
		orderStatusIcon = ":arrow_forward:"
	case OrderStatusFilled:
		orderStatusIcon = ":white_check_mark:"

	}

	fields = append(fields, slack.AttachmentField{
		Title: "Status",
		Value: string(o.Status) + " " + orderStatusIcon,
		Short: true,
	})

	footerIcon := ExchangeFooterIcon(o.Exchange)

	return slack.Attachment{
		Color: SideToColorName(o.Side),
		Title: string(o.Type) + " Order " + string(o.Side),
		// Text:   "",
		Fields:     fields,
		FooterIcon: footerIcon,
		Footer:     strings.ToLower(o.Exchange.String()) + templateutil.Render(" creation time {{ . }}", o.CreationTime.Time().Format(time.StampMilli)),
	}
}

// OrdersFilter 根据过滤函数筛选订单列表
// 返回满足条件的所有订单
func OrdersFilter(in []Order, f func(o Order) bool) (out []Order) {
	for _, o := range in {
		if f(o) {
			out = append(out, o)
		}
	}
	return out
}

// OrdersActive 返回所有活跃订单（新订单或部分成交订单）
// 活跃订单是指仍在订单簿中等待成交的订单
func OrdersActive(in []Order) []Order {
	return OrdersFilter(in, IsActiveOrder)
}

// OrdersFilled 返回所有已完全成交的订单
func OrdersFilled(in []Order) (out []Order) {
	return OrdersFilter(in, func(o Order) bool {
		return o.Status == OrderStatusFilled
	})
}

// OrdersAll 检查是否所有订单都满足条件
// 如果所有订单都满足条件函数 f，返回 true；否则返回 false
func OrdersAll(orders []Order, f func(o Order) bool) bool {
	for _, o := range orders {
		if !f(o) {
			return false
		}
	}
	return true
}

// OrdersAny 检查是否存在至少一个订单满足条件
// 如果至少有一个订单满足条件函数 f，返回 true；否则返回 false
func OrdersAny(orders []Order, f func(o Order) bool) bool {
	return slices.ContainsFunc(orders, f)
}

// IsActiveOrder 检查订单是否为活跃订单
// 活跃订单是指状态为 NEW（新订单）或 PARTIALLY_FILLED（部分成交）的订单
func IsActiveOrder(o Order) bool {
	return o.Status == OrderStatusNew || o.Status == OrderStatusPartiallyFilled
}
