package types

import (
	"fmt"
	"math"
	"strconv"

	"github.com/leekchan/accounting"

	"github.com/c9s/bbgo/pkg/fixedpoint"
	"github.com/c9s/bbgo/pkg/types/currency"
)

// Market 表示一个交易市场的配置信息
// 用于存储和管理交易市场的基本信息、规则和限制
// 主要功能包括：
//   - 存储交易市场的元数据（交易所、交易对、货币信息等）
//   - 定义价格和数量的精度规则
//   - 定义订单限制规则（最小数量、最小名义价值等）
//   - 提供价格和数量的格式化、截断、验证等工具方法
//   - 用于确保订单符合交易所的交易规则
//
// 在 pkg/exchange 包中，根据交易所的信息实例化
type Market struct {
	// 交易所名称
	// Exchange 指定该交易市场所属的交易所
	Exchange ExchangeName `json:"exchange,omitempty"`

	// 交易对符号
	// Symbol 是交易对的标识符，例如 "BTCUSDT"、"ETHUSDC" 等
	Symbol string `json:"symbol"`

	// LocalSymbol is used for exchange's API (exchange package internal)
	// LocalSymbol 用于交易所 API 的内部标识符（交易所包内部使用）
	LocalSymbol string `json:"localSymbol,omitempty"`

	// PricePrecision is the precision used for formatting price, 8 = 8 decimals
	// can be converted from price tick step size, e.g.
	//    int(math.Log10(price step size))
	// PricePrecision 是价格格式化时使用的精度，8 表示 8 位小数
	// 可以从价格最小变动单位（tick size）转换得到，例如：int(math.Log10(price step size))
	PricePrecision int `json:"pricePrecision"`

	// VolumePrecision is the precision used for formatting quantity and volume, 8 = 8 decimals
	// can be converted from step size, e.g.
	//    int(math.Log10(quantity step size))
	// VolumePrecision 是数量和成交量格式化时使用的精度，8 表示 8 位小数
	// 可以从数量步长（step size）转换得到，例如：int(math.Log10(quantity step size))
	VolumePrecision int `json:"volumePrecision"`

	// QuoteCurrency is the currency name for quote, e.g. USDT in BTC/USDT, USDC in BTC/USDC
	// QuoteCurrency 是计价货币的名称，例如 BTC/USDT 中的 USDT，BTC/USDC 中的 USDC
	QuoteCurrency string `json:"quoteCurrency"`

	// BaseCurrency is the current name for base, e.g. BTC in BTC/USDT, ETH in ETH/USDC
	// BaseCurrency 是基础货币的名称，例如 BTC/USDT 中的 BTC，ETH/USDC 中的 ETH
	BaseCurrency string `json:"baseCurrency"`

	// The MIN_NOTIONAL filter defines the minimum notional value allowed for an order on a symbol.
	// An order's notional value is the price * quantity
	// MinNotional 定义了订单的最小名义价值（价格 × 数量），订单的名义价值必须大于等于此值
	MinNotional fixedpoint.Value `json:"minNotional,omitempty"`
	// MinAmount 是最小订单金额限制
	MinAmount fixedpoint.Value `json:"minAmount,omitempty"`

	// The LOT_SIZE filter defines the quantity
	// MinQuantity 是最小订单数量限制（LOT_SIZE 过滤器定义的数量限制）
	MinQuantity fixedpoint.Value `json:"minQuantity,omitempty"`

	// MaxQuantity is currently not used in the code
	// MaxQuantity 是最大订单数量限制（当前代码中未使用）
	MaxQuantity fixedpoint.Value `json:"maxQuantity,omitempty"`

	// StepSize is the step size of quantity
	// can be converted from precision, e.g.
	//    1.0 / math.Pow10(m.BaseUnitPrecision)
	// StepSize 是数量的最小变动单位（步长）
	// 可以从精度转换得到，例如：1.0 / math.Pow10(m.BaseUnitPrecision)
	StepSize fixedpoint.Value `json:"stepSize,omitempty"`

	// TickSize is the step size of price
	// TickSize 是价格的最小变动单位（步长）
	TickSize fixedpoint.Value `json:"tickSize,omitempty"`

	// MinPrice 是价格的最小值限制
	MinPrice fixedpoint.Value `json:"minPrice,omitempty"`
	// MaxPrice 是价格的最大值限制
	MaxPrice fixedpoint.Value `json:"maxPrice,omitempty"`

	// ContractValue 是合约价值，用于合约交易（1 合约 = ContractValue 基础货币）
	ContractValue fixedpoint.Value `json:"contractValue,omitempty"`
}

// IsDustQuantity 检查给定的数量和价格组合是否为"灰尘订单"（dust order）
// 灰尘订单是指订单价值太小，不满足最小数量或最小名义价值要求的订单
// 返回 true 表示该订单是灰尘订单（数量 <= MinQuantity 或 名义价值 <= MinNotional）
func (m Market) IsDustQuantity(quantity, price fixedpoint.Value) bool {
	if quantity.Sign() < 0 {
		quantity = quantity.Abs()
	}

	return quantity.Compare(m.MinQuantity) <= 0 || quantity.Mul(price).Compare(m.MinNotional) <= 0
}

// TruncateQuantity uses the step size to truncate floating number, in order to avoid the rounding issue
// TruncateQuantity 使用数量步长（StepSize）截断浮点数，以避免舍入误差问题
// 保证数量是步长的整数倍，如步长=0.01，数量=1.2345，则截断后为1.23
// 这是交易系统中确保订单数量符合交易所规则的重要方法
func (m Market) TruncateQuantity(quantity fixedpoint.Value) fixedpoint.Value {
	if m.StepSize.IsZero() {
		return quantity
	}

	var ts = m.StepSize.Float64()
	var prec = int(math.Round(math.Log10(ts) * -1.0))
	var pow10 = math.Pow10(prec)

	qf := math.Trunc(quantity.Float64() * pow10)
	qf = qf / pow10

	qs := strconv.FormatFloat(qf, 'f', prec, 64)
	return fixedpoint.MustNewFromString(qs)
}

// TruncateQuoteQuantity uses the tick size to truncate floating number, in order to avoid the rounding issue
// this is usually used for calculating the order size from the quote quantity.
// TruncateQuoteQuantity 使用价格步长（TickSize）截断计价货币的数量，以避免舍入误差
// 通常用于从计价货币金额计算订单数量时使用
func (m Market) TruncateQuoteQuantity(quantity fixedpoint.Value) fixedpoint.Value {
	if m.TickSize.IsZero() {
		return quantity
	}

	ts := m.TickSize.Float64()
	prec := int(math.Round(math.Log10(ts) * -1.0))
	pow10 := math.Pow10(prec)

	qf := math.Trunc(quantity.Float64() * pow10)
	qf = qf / pow10

	qs := strconv.FormatFloat(qf, 'f', prec, 64)
	return fixedpoint.MustNewFromString(qs)
}

// GreaterThanMinimalOrderQuantity ensures that your given balance could fit the minimal order quantity
// when side = sell, then available = base balance
// when side = buy, then available = quote balance
// The balance will be truncated first in order to calculate the minimal notional and minimal quantity
// The adjusted (truncated) order quantity will be returned
// GreaterThanMinimalOrderQuantity 确保给定的余额能够满足最小订单数量要求
// 当订单方向为卖出（sell）时，available 是基础货币余额
// 当订单方向为买入（buy）时，available 是计价货币余额
// 余额会先被截断，然后检查是否满足最小名义价值和最小数量要求
// 返回调整后的（已截断的）订单数量和是否满足条件的布尔值
func (m Market) GreaterThanMinimalOrderQuantity(
	side SideType, price, available fixedpoint.Value,
) (fixedpoint.Value, bool) {
	switch side {
	case SideTypeSell:
		available = m.TruncateQuantity(available)

		if available.Compare(m.MinQuantity) < 0 {
			return fixedpoint.Zero, false
		}

		quoteAmount := price.Mul(available)
		if quoteAmount.Compare(m.MinNotional) < 0 {
			return fixedpoint.Zero, false
		}

		return available, true

	case SideTypeBuy:
		available = m.TruncateQuoteQuantity(available)

		if available.Compare(m.MinNotional) < 0 {
			return fixedpoint.Zero, false
		}

		quantity := available.Div(price)
		quantity = m.TruncateQuantity(quantity)
		if quantity.Compare(m.MinQuantity) < 0 {
			return fixedpoint.Zero, false
		}

		notional := quantity.Mul(price)
		if notional.Compare(m.MinNotional) < 0 {
			return fixedpoint.Zero, false
		}

		return quantity, true
	}

	return available, true
}

// RoundDownQuantityByPrecision uses the volume precision to round down the quantity
// This is different from the TruncateQuantity, which uses StepSize (it uses fewer fractions to truncate)
// RoundDownQuantityByPrecision 使用成交量精度向下舍入数量
// 这与 TruncateQuantity 不同，后者使用 StepSize（使用更少的分数位进行截断）
func (m Market) RoundDownQuantityByPrecision(quantity fixedpoint.Value) fixedpoint.Value {
	return quantity.Round(m.VolumePrecision, fixedpoint.Down)
}

// RoundUpQuantityByPrecision uses the volume precision to round up the quantity
// RoundUpQuantityByPrecision 使用成交量精度向上舍入数量
func (m Market) RoundUpQuantityByPrecision(quantity fixedpoint.Value) fixedpoint.Value {
	return quantity.Round(m.VolumePrecision, fixedpoint.Up)
}

// TruncatePrice 根据价格步长（TickSize）截断价格，确保价格符合交易所规则
func (m Market) TruncatePrice(price fixedpoint.Value) fixedpoint.Value {
	return fixedpoint.MustNewFromString(m.FormatPrice(price))
}

// BaseCurrencyFormatter 返回基础货币的格式化器，用于格式化基础货币数量的显示
func (m Market) BaseCurrencyFormatter() *accounting.Accounting {
	a := accounting.DefaultAccounting(m.BaseCurrency, m.VolumePrecision)
	a.Format = "%v %s"
	return a
}

// QuoteCurrencyFormatter 返回计价货币的格式化器，用于格式化计价货币金额的显示
// 对于美元类货币（USD、USDT、USDC），会使用 $ 符号
func (m Market) QuoteCurrencyFormatter() *accounting.Accounting {
	var format, symbol string

	switch m.QuoteCurrency {
	case "USDT", "USDC", "USD":
		symbol = "$"
		format = "%s %v"

	default:
		symbol = m.QuoteCurrency
		format = "%v %s"
	}

	a := accounting.DefaultAccounting(symbol, m.PricePrecision)
	a.Format = format
	return a
}

// FormatPriceCurrency 格式化价格金额，根据计价货币类型使用特定的货币格式
// 支持 USD、USDT、BTC、BNB 等货币的特殊格式化
func (m Market) FormatPriceCurrency(val fixedpoint.Value) string {
	switch m.QuoteCurrency {

	case "USD", "USDT":
		return currency.USD.FormatMoney(val)

	case "BTC":
		return currency.BTC.FormatMoney(val)

	case "BNB":
		return currency.BNB.FormatMoney(val)

	}

	return m.FormatPrice(val)
}

// FormatPrice 根据价格精度格式化价格显示
func (m Market) FormatPrice(val fixedpoint.Value) string {
	// p := math.Pow10(m.PricePrecision)
	if m.TickSize.IsZero() {
		return val.String()
	}

	return FormatPrice(val, m.TickSize)
}

// FormatPrice 根据给定的价格步长格式化价格显示（包级函数）
func FormatPrice(price fixedpoint.Value, tickSize fixedpoint.Value) string {
	prec := int(math.Round(math.Log10(tickSize.Float64()) * -1.0))
	return price.FormatString(prec)
}

// FormatQuantity 根据数量步长格式化数量显示
func (m Market) FormatQuantity(val fixedpoint.Value) string {
	return formatQuantity(val, m.StepSize)
}

// formatQuantity 根据给定的数量步长格式化数量显示（包级私有函数）
func formatQuantity(quantity fixedpoint.Value, lot fixedpoint.Value) string {
	prec := int(math.Round(math.Abs(math.Log10(lot.Float64()))))
	return quantity.FormatString(prec)
}

// FormatVolume 根据成交量精度格式化成交量显示
func (m Market) FormatVolume(val fixedpoint.Value) string {
	return val.FormatString(m.VolumePrecision)
}

// CanonicalizeVolume 将成交量规范化为标准格式（根据成交量精度截断）
func (m Market) CanonicalizeVolume(val fixedpoint.Value) float64 {
	// TODO Round
	p := math.Pow10(m.VolumePrecision)
	return math.Trunc(p*val.Float64()) / p
}

// AdjustQuantityByMinQuantity 调整数量以确保不小于最小数量限制
func (m Market) AdjustQuantityByMinQuantity(quantity fixedpoint.Value) fixedpoint.Value {
	return fixedpoint.Max(quantity, m.MinQuantity)
}

// RoundUpByStepSize 按数量步长向上舍入数量
func (m Market) RoundUpByStepSize(quantity fixedpoint.Value) fixedpoint.Value {
	return m.RoundByStepSize(quantity, fixedpoint.Up)
}

// RoundByStepSize 按数量步长以指定模式舍入数量（向上或向下）
func (m Market) RoundByStepSize(quantity fixedpoint.Value, mode fixedpoint.RoundingMode) fixedpoint.Value {
	// if m.StepSize is not defined, return the quantity as is
	if m.StepSize.IsZero() {
		return quantity
	}

	ts := m.StepSize.Float64()
	prec := int(math.Round(math.Log10(ts) * -1.0))
	return quantity.Round(prec, mode)
}

// AdjustQuantityByMinNotional adjusts the quantity to make the amount greater than the given minAmount
// AdjustQuantityByMinNotional 调整数量以确保订单的名义价值（价格 × 数量）不小于最小名义价值
// 如果数量为零且设置了最小名义价值，会根据最小名义价值和当前价格计算最小数量
func (m Market) AdjustQuantityByMinNotional(quantity, currentPrice fixedpoint.Value) fixedpoint.Value {
	// modify quantity for the min amount
	if quantity.IsZero() && m.MinNotional.Sign() > 0 {
		return m.RoundUpByStepSize(m.MinNotional.Div(currentPrice))
	}

	amount := currentPrice.Mul(quantity)
	if amount.Compare(m.MinNotional) < 0 {
		ratio := m.MinNotional.Div(amount)
		quantity = quantity.Mul(ratio)

		return m.RoundUpByStepSize(quantity)
	}

	return quantity
}

// AdjustQuantityByMaxAmount adjusts the quantity to make the amount less than the given maxAmount
// AdjustQuantityByMaxAmount 调整数量以确保订单的名义价值不超过给定的最大金额
func (m Market) AdjustQuantityByMaxAmount(quantity, currentPrice, maxAmount fixedpoint.Value) fixedpoint.Value {
	// modify quantity for the min amount
	amount := currentPrice.Mul(quantity)
	if amount.Compare(maxAmount) < 0 {
		return quantity
	}

	ratio := maxAmount.Div(amount)
	quantity = quantity.Mul(ratio)
	return m.TruncateQuantity(quantity)
}

// AdjustQuantityToContractSize adjusts the quantity to contract size
// AdjustQuantityToContractSize 将数量调整为合约数量（用于合约交易）
// 将基础货币数量除以合约价值得到合约数量，然后按步长向上舍入
func (m Market) AdjustQuantityToContractSize(quantity fixedpoint.Value) fixedpoint.Value {
	if m.ContractValue.Sign() <= 0 || m.StepSize.Sign() <= 0 {
		return quantity
	}

	contractQuantity := quantity.Div(m.ContractValue)
	return m.RoundUpByStepSize(contractQuantity)
}

// MarketMap 是交易市场的映射表，以交易对符号为键存储 Market 对象
// 用于快速查找和管理多个交易市场的信息
type MarketMap map[string]Market

// Add 将一个或多个交易市场添加到映射表中
func (m MarketMap) Add(markets ...Market) {
	for _, market := range markets {
		m[market.Symbol] = market
	}
}

// Merge 合并两个 MarketMap，返回新的合并后的映射表
// 如果存在相同的交易对符号，后面的映射表中的值会覆盖前面的值
func (m MarketMap) Merge(marketMap MarketMap) MarketMap {
	var result = make(MarketMap, len(m))

	for symbol, market := range m {
		result[symbol] = market
	}

	for symbol, market := range marketMap {
		result[symbol] = market
	}

	return result
}

// Has 检查映射表中是否存在指定的交易对
func (m MarketMap) Has(symbol string) bool {
	_, ok := m[symbol]
	return ok
}

// FindPair 查找包含指定基础货币和计价货币的交易对
// 会尝试两种可能的交易对符号组合：asset+quote 和 quote+asset
func (m MarketMap) FindPair(asset, quote string) (Market, bool) {
	symbol := asset + quote
	if market, ok := m[symbol]; ok {
		return market, true
	}

	reversedSymbol := quote + asset
	if market, ok := m[reversedSymbol]; ok {
		return market, true
	}

	return Market{}, false
}

// FindAssetMarkets returns the markets that contains the given asset
// FindAssetMarkets 返回包含指定基础货币的所有交易市场
// 可以传入多个资产名称，返回包含任一指定资产的所有市场
func (m MarketMap) FindAssetMarkets(assets ...string) MarketMap {
	var markets = make(MarketMap)
	for symbol, market := range m {
		for _, asset := range assets {
			if market.BaseCurrency == asset {
				markets[symbol] = market
			}
		}
	}

	return markets
}

// Validate checks if the Market fields are valid.
// Validate 验证 Market 结构体的字段是否有效
// 检查必需字段是否为空，精度是否为负数，以及各种限制值是否为正数等
func (m *Market) Validate() error {
	if m.Symbol == "" {
		return fmt.Errorf("symbol is empty")
	}
	if m.BaseCurrency == "" {
		return fmt.Errorf("baseCurrency is empty")
	}
	if m.QuoteCurrency == "" {
		return fmt.Errorf("quoteCurrency is empty")
	}
	if m.PricePrecision < 0 {
		return fmt.Errorf("pricePrecision is negative")
	}
	if m.VolumePrecision < 0 {
		return fmt.Errorf("volumePrecision is negative")
	}

	if !m.TickSize.IsZero() && m.TickSize.Sign() <= 0 {
		return fmt.Errorf("tickSize must be positive")
	}

	if !m.StepSize.IsZero() && m.StepSize.Sign() <= 0 {
		return fmt.Errorf("stepSize must be positive")
	}

	if !m.MinQuantity.IsZero() && m.MinQuantity.Sign() <= 0 {
		return fmt.Errorf("minQuantity must be positive")
	}
	if !m.MinNotional.IsZero() && m.MinNotional.Sign() <= 0 {
		return fmt.Errorf("minNotional must be positive")
	}

	return nil
}
