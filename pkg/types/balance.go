package types

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/slack-go/slack"

	"github.com/c9s/bbgo/pkg/fixedpoint"
	"github.com/c9s/bbgo/pkg/types/asset"
	currency2 "github.com/c9s/bbgo/pkg/types/currency"
)

// PriceMap 价格映射表，以交易对符号为键
type PriceMap map[string]fixedpoint.Value

// Balance 余额结构体
// 表示某个货币的余额信息，包括可用余额、锁定余额、借贷等
type Balance struct {
	// Currency 货币名称，如 BTC、ETH、USDT 等
	Currency string `json:"currency"`
	// Available 可用余额，可以用于交易的金额
	Available fixedpoint.Value `json:"available"`
	// Locked 锁定余额，已用于订单但尚未成交的金额
	Locked fixedpoint.Value `json:"locked,omitempty"`

	// 保证金相关字段
	// Borrowed 已借贷金额
	Borrowed fixedpoint.Value `json:"borrowed,omitempty"`
	// Interest 应计利息
	Interest fixedpoint.Value `json:"interest,omitempty"`

	// 信用账户相关字段
	// LongAvailableCredit 信用账户的多头可用额度（基础货币数量）
	LongAvailableCredit fixedpoint.Value `json:"longAvailableCredit,omitempty"`
	// ShortAvailableCredit 信用账户的空头可用额度（基础货币数量）
	ShortAvailableCredit fixedpoint.Value `json:"shortAvailableCredit,omitempty"`

	// NetAsset 净资产
	// 净资产 = (可用余额 + 锁定余额) - 借贷 - 利息
	NetAsset fixedpoint.Value `json:"net,omitempty"`

	// MaxWithdrawAmount 最大可提现金额
	MaxWithdrawAmount fixedpoint.Value `json:"maxWithdrawAmount,omitempty"`
}

// NewBalance 创建新的余额对象
// 指定货币和可用余额
func NewBalance(currency string, aval fixedpoint.Value) Balance {
	b := NewZeroBalance(currency)
	b.Available = aval
	return b
}

// NewZeroBalance 创建零余额对象
// 所有字段都初始化为零
func NewZeroBalance(currency string) Balance {
	return Balance{
		Currency:             currency,
		Available:            fixedpoint.Zero,
		Locked:               fixedpoint.Zero,
		Borrowed:             fixedpoint.Zero,
		Interest:             fixedpoint.Zero,
		LongAvailableCredit:  fixedpoint.Zero,
		ShortAvailableCredit: fixedpoint.Zero,
		NetAsset:             fixedpoint.Zero,
		MaxWithdrawAmount:    fixedpoint.Zero,
	}
}

// Add 将两个余额相加
// 累加可用余额、锁定余额、借贷、利息等字段
func (b Balance) Add(b2 Balance) Balance {
	var newB = b
	newB.Available = b.Available.Add(b2.Available)
	newB.Locked = b.Locked.Add(b2.Locked)
	newB.Borrowed = b.Borrowed.Add(b2.Borrowed)
	newB.Interest = b.Interest.Add(b2.Interest)

	if !b.NetAsset.IsZero() && !b2.NetAsset.IsZero() {
		newB.NetAsset = b.NetAsset.Add(b2.NetAsset)
	} else {
		// do not use this field, reset it when any of the balance is zero
		newB.NetAsset = fixedpoint.Zero
	}

	return newB
}

// Total 返回总余额（可用余额 + 锁定余额）
func (b Balance) Total() fixedpoint.Value {
	return b.Available.Add(b.Locked)
}

// Net 返回净资产值（总余额 - 债务）
// 如果 NetAsset 字段已设置，则直接返回；否则计算总余额减去债务
func (b Balance) Net() fixedpoint.Value {
	if !b.NetAsset.IsZero() {
		return b.NetAsset
	}

	return b.Total().Sub(b.Debt())
}

// Debt 返回债务总额（借贷 + 利息）
func (b Balance) Debt() fixedpoint.Value {
	return b.Borrowed.Add(b.Interest)
}

// ValueString 返回余额的字符串表示
// 包含净资产、锁定余额、借贷等信息
func (b Balance) ValueString() (o string) {
	o = b.Net().String()

	if b.Locked.Sign() > 0 {
		o += fmt.Sprintf(" (locked %v)", b.Locked)
	}

	if b.Borrowed.Sign() > 0 {
		o += fmt.Sprintf(" (borrowed: %v)", b.Borrowed)
	}

	return o
}

// String 返回余额的详细字符串表示
// 用于日志输出和调试
func (b Balance) String() (o string) {
	o = fmt.Sprintf("%s: %s", b.Currency, b.Available.String())

	if b.Locked.Sign() > 0 {
		o += fmt.Sprintf(" (locked %f)", b.Locked.Float64())
	}

	if b.Borrowed.Sign() > 0 {
		o += fmt.Sprintf(" (borrowed: %f)", b.Borrowed.Float64())
	}

	if b.Interest.Sign() > 0 {
		o += fmt.Sprintf(" (interest: %f)", b.Interest.Float64())
	}

	o += fmt.Sprintf(" (net: %f)", b.Net().Float64())
	return o
}

// BalanceSnapshot 余额快照
// 用于记录某个时间点的账户余额状态
type BalanceSnapshot struct {
	// Balances 余额映射表
	Balances BalanceMap `json:"balances"`
	// Session 会话标识
	Session string `json:"session"`
	// Time 快照时间
	Time time.Time `json:"time"`
}

// CsvHeader 返回 CSV 文件的表头
func (m BalanceSnapshot) CsvHeader() []string {
	return []string{"time", "session", "currency", "available", "locked", "borrowed"}
}

// CsvRecords 返回余额快照的 CSV 记录行
func (m BalanceSnapshot) CsvRecords() [][]string {
	var records [][]string

	for cur, b := range m.Balances {
		records = append(records, []string{
			strconv.FormatInt(m.Time.Unix(), 10),
			m.Session,
			cur,
			b.Available.String(),
			b.Locked.String(),
			b.Borrowed.String(),
		})
	}

	return records
}

// BalanceMap 余额映射表，以货币名称为键
type BalanceMap map[string]Balance

// NotZero 返回所有非零余额的映射表
// 过滤掉总余额、债务和净资产都为零的余额
func (m BalanceMap) NotZero() BalanceMap {
	bm := make(BalanceMap)
	for c, b := range m {
		if b.Total().IsZero() && b.Debt().IsZero() && b.Net().IsZero() {
			continue
		}

		bm[c] = b
	}
	return bm
}

// Debts 返回所有有债务的余额映射表
// 包含借贷或利息大于零的余额
func (m BalanceMap) Debts() BalanceMap {
	bm := make(BalanceMap)
	for c, b := range m {
		if b.Borrowed.Sign() > 0 || b.Interest.Sign() > 0 {
			bm[c] = b
		}
	}
	return bm
}

// Currencies 返回余额映射表中所有的货币名称列表
func (m BalanceMap) Currencies() (currencies []string) {
	for _, b := range m {
		currencies = append(currencies, b.Currency)
	}
	return currencies
}

// Add 将两个余额映射表相加
// 相同货币的余额会累加，返回新的余额映射表
func (m BalanceMap) Add(bm BalanceMap) BalanceMap {
	var total = m.Copy()
	for _, b := range bm {
		tb, ok := total[b.Currency]
		if ok {
			tb = tb.Add(b)
		} else {
			tb = b
		}
		total[b.Currency] = tb
	}
	return total
}

// String 返回余额映射表的字符串表示
func (m BalanceMap) String() string {
	var ss []string
	for _, b := range m {
		ss = append(ss, b.String())
	}

	return "BalanceMap[" + strings.Join(ss, ", ") + "]"
}

// Copy 复制余额映射表
// 返回余额映射表的深拷贝
func (m BalanceMap) Copy() (d BalanceMap) {
	d = make(BalanceMap)
	for c, b := range m {
		d[c] = b
	}
	return d
}

// Assets 将余额转换为资产
// 使用给定的价格将余额转换为资产对象，包含 USD 和 BTC 计价
func (m BalanceMap) Assets(prices PriceMap, priceTime time.Time) asset.Map {
	assets := make(asset.Map)

	_, btcInUSD, hasBtcPrice := findUSDMarketPrice("BTC", prices)

	for cu, b := range m {
		total := b.Total()
		netAsset := b.Net()
		debt := b.Debt()

		if total.IsZero() && netAsset.IsZero() && debt.IsZero() {
			continue
		}

		as := asset.Asset{
			Currency:  cu,
			Total:     total,
			Time:      priceTime,
			Locked:    b.Locked,
			Available: b.Available,
			Borrowed:  b.Borrowed,
			Interest:  b.Interest,
			NetAsset:  netAsset,
		}

		if currency2.IsUSDFiatCurrency(cu) { // for usd
			as.NetAssetInUSD = netAsset
			as.PriceInUSD = fixedpoint.One
			if hasBtcPrice && !as.NetAssetInUSD.IsZero() {
				as.NetAssetInBTC = as.NetAssetInUSD.Div(btcInUSD)
			}
		} else { // for crypto
			if market, usdPrice, ok := findUSDMarketPrice(cu, prices); ok {
				// this includes USDT, USD, USDC and so on
				if strings.HasPrefix(market, "USD") || strings.HasPrefix(market, "BUSD") { // for prices like USDT/TWD, BUSD/USDT
					if !as.NetAsset.IsZero() {
						as.NetAssetInUSD = as.NetAsset.Div(usdPrice)
					}
					as.PriceInUSD = fixedpoint.One.Div(usdPrice)
				} else { // for prices like BTC/USDT
					if !as.NetAsset.IsZero() {
						as.NetAssetInUSD = as.NetAsset.Mul(usdPrice)
					}
					as.PriceInUSD = usdPrice
				}

				if hasBtcPrice && !as.NetAssetInUSD.IsZero() {
					as.NetAssetInBTC = as.NetAssetInUSD.Div(btcInUSD)
				}
			}
		}

		assets[cu] = as
	}

	return assets
}

// Print 打印余额映射表
// 输出所有非零余额的信息
func (m BalanceMap) Print(log LogFunc) {
	for _, balance := range m {
		if balance.Net().IsZero() {
			continue
		}

		o := fmt.Sprintf(" %s: %v", balance.Currency, balance.Available)
		if balance.Locked.Sign() > 0 {
			o += fmt.Sprintf(" (locked %v)", balance.Locked)
		}

		if balance.Borrowed.Sign() > 0 {
			o += fmt.Sprintf(" (borrowed %v)", balance.Borrowed)
		}

		log(o)
	}
}

// SlackAttachment 返回余额映射表的 Slack 消息附件格式
// 用于在 Slack 中展示余额信息
func (m BalanceMap) SlackAttachment() slack.Attachment {
	var fields []slack.AttachmentField

	for _, b := range m {
		fields = append(fields, slack.AttachmentField{
			Title: b.Currency,
			Value: b.ValueString(),
			Short: true,
		})
	}

	return slack.Attachment{
		Color:  "#CCA33F",
		Fields: fields,
	}
}

// findUSDMarketPrice 查找货币的 USD 市场价格
// 尝试多种交易对组合（如 BTCUSDT、BTCUSDC、BTCUSD、USDTBTC）来找到价格
func findUSDMarketPrice(currency string, prices map[string]fixedpoint.Value) (string, fixedpoint.Value, bool) {
	usdMarkets := []string{currency + "USDT", currency + "USDC", currency + "USD", "USDT" + currency}
	for _, market := range usdMarkets {
		if usdPrice, ok := prices[market]; ok {
			return market, usdPrice, ok
		}
	}
	return "", fixedpoint.Zero, false
}

// Validate 验证余额字段是否有效
// 检查货币名称、余额不能为负数等，如果验证失败则返回错误
func (b *Balance) Validate() error {
	if b.Currency == "" {
		return fmt.Errorf("currency is required")
	}
	if b.Available.Sign() < 0 {
		return fmt.Errorf("available balance cannot be negative")
	}
	if b.Locked.Sign() < 0 {
		return fmt.Errorf("locked balance cannot be negative")
	}
	if b.Borrowed.Sign() < 0 {
		return fmt.Errorf("borrowed amount cannot be negative")
	}
	if b.Interest.Sign() < 0 {
		return fmt.Errorf("interest cannot be negative")
	}
	if b.LongAvailableCredit.Sign() < 0 {
		return fmt.Errorf("long available credit cannot be negative")
	}
	if b.ShortAvailableCredit.Sign() < 0 {
		return fmt.Errorf("short available credit cannot be negative")
	}
	if b.NetAsset.Sign() < 0 {
		return fmt.Errorf("net asset cannot be negative")
	}
	if b.MaxWithdrawAmount.Sign() < 0 {
		return fmt.Errorf("max withdraw amount cannot be negative")
	}
	return nil
}
