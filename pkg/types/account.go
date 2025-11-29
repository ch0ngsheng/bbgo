package types

import (
	"fmt"
	"maps"
	"sync"

	"github.com/spf13/viper"

	"github.com/c9s/bbgo/pkg/fixedpoint"
)

// debugBalance 调试余额标志，用于控制余额相关的调试输出
var debugBalance = false

func init() {
	debugBalance = viper.GetBool("debug-balance")
}

// PositionMap 持仓映射表，以交易对符号为键
type PositionMap map[string]Position

// IsolatedMarginAssetMap 逐仓保证金资产映射表
type IsolatedMarginAssetMap map[string]IsolatedMarginAsset

// MarginAssetMap 保证金资产映射表
type MarginAssetMap map[string]MarginUserAsset

// FuturesAssetMap 合约资产映射表
type FuturesAssetMap map[string]FuturesUserAsset

// FuturesPositionMap 合约持仓映射表，以持仓键为键
type FuturesPositionMap map[PositionKey]FuturesPosition

// AccountType 账户类型
// 用于区分不同类型的交易账户
type AccountType string

const (
	// AccountTypeFutures 合约账户
	AccountTypeFutures = AccountType("futures")
	// AccountTypeMargin 全仓保证金账户
	AccountTypeMargin = AccountType("margin")
	// AccountTypeIsolatedMargin 逐仓保证金账户
	AccountTypeIsolatedMargin = AccountType("isolated_margin")
	// AccountTypeSpot 现货账户
	AccountTypeSpot = AccountType("spot")
	// AccountTypeCredit 信用账户
	AccountTypeCredit = AccountType("credit")
)

// Account 账户信息结构体
// 包含账户的余额、保证金、持仓等完整信息，支持多种账户类型
type Account struct {
	sync.Mutex `json:"-"`

	// RawAccount 存储来自交易所 API 的原始账户数据
	RawAccount any `json:"rawAccount,omitempty"`

	// AccountType 账户类型（现货、合约、保证金等）
	AccountType AccountType `json:"accountType,omitempty"`
	// FuturesInfo 合约账户信息
	FuturesInfo *FuturesAccount
	// MarginInfo 全仓保证金账户信息
	MarginInfo *MarginAccountInfo
	// IsolatedMarginInfo 逐仓保证金账户信息
	IsolatedMarginInfo *IsolatedMarginAccountInfo

	// MarginLevel 保证金水平
	// 来自币安：保证金水平 = 总资产价值 / (总借贷 + 总应计利息)
	// 当保证金水平降至 1.3 时，会收到追加保证金通知（Margin Call），提醒增加抵押品或减少借贷
	// 当保证金水平降至 1.1 时，资产将被自动清算，币安将以市价出售资金以偿还贷款
	MarginLevel fixedpoint.Value `json:"marginLevel,omitempty"`

	// MarginTolerance 保证金容差
	MarginTolerance fixedpoint.Value `json:"marginTolerance,omitempty"`

	// MarginRatio 保证金比率
	// 保证金比率 = 调整后权益 / (维持保证金 + 清算费用)
	MarginRatio fixedpoint.Value `json:"marginRatio,omitempty"`

	// BorrowEnabled 是否允许借贷
	BorrowEnabled *bool `json:"borrowEnabled,omitempty"`
	// TransferEnabled 是否允许转账
	TransferEnabled *bool `json:"transferEnabled,omitempty"`

	// 逐仓保证金相关字段
	// ------------------------------
	// LiquidationPrice 清算价格，仅在逐仓保证金模式下使用
	LiquidationPrice fixedpoint.Value `json:"liquidationPrice,omitempty"`
	// LiquidationRate 清算率
	LiquidationRate fixedpoint.Value `json:"liquidationRate,omitempty"`

	// HasFeeRate 手续费率是否可用
	// 如果手续费率不可用，MakerFeeRate 和 TakerFeeRate 将为零
	// 在使用手续费率之前请检查此字段
	HasFeeRate bool `json:"hasFeeRate,omitempty"`
	// MakerFeeRate 挂单手续费率
	MakerFeeRate fixedpoint.Value `json:"makerFeeRate,omitempty"`
	// TakerFeeRate 吃单手续费率
	TakerFeeRate fixedpoint.Value `json:"takerFeeRate,omitempty"`

	// TotalAccountValue 账户总价值（以 USD 或 USDT 计价）
	TotalAccountValue fixedpoint.Value `json:"totalAccountValue,omitempty"`

	// CanDeposit 是否可以充值
	CanDeposit bool `json:"canDeposit"`
	// CanTrade 是否可以交易
	CanTrade bool `json:"canTrade"`
	// CanWithdraw 是否可以提现
	CanWithdraw bool `json:"canWithdraw"`

	// balances 余额映射表（私有字段）
	balances BalanceMap
}

// FuturesAccount 合约账户信息
// 主要用于合约交易，大部分字段来自币安 API 响应
//
// @see https://www.binance.com/en/support/faq/detail/b3c689c1f50a44cabb3a84e663b81d93?hl=en
type FuturesAccount struct {
	// Assets 合约资产映射表
	Assets FuturesAssetMap `json:"assets"`
	// Positions 合约持仓映射表
	Positions FuturesPositionMap `json:"positions"`

	// TotalInitialMargin 总初始保证金
	// 使用当前标记价格计算的初始保证金（逐仓持仓时无用），仅用于 USDT 资产
	// 初始保证金 = 数量 × 入场价格 × IMR
	// IMR = 1 / 杠杆
	TotalInitialMargin fixedpoint.Value `json:"totalInitialMargin"`

	// TotalMaintMargin 总维持保证金
	// 仅用于 USDT 资产
	// 维持保证金 = 持仓名义价值 × 持仓名义价值级别的维持保证金率 - 持仓名义价值级别的维持保证金金额
	TotalMaintMargin fixedpoint.Value `json:"totalMaintMargin"`

	// TotalWalletBalance 总钱包余额
	// 仅用于 USDT 资产
	// 钱包余额 = 总净转账 + 总已实现盈亏 + 总净资金费用 - 总手续费
	TotalWalletBalance fixedpoint.Value `json:"totalWalletBalance"`

	// TotalMarginBalance 总保证金余额
	// 仅用于 USDT 资产
	// 保证金余额 = 钱包余额 + 未实现盈亏
	// 当保证金余额 ≤ 维持保证金时，持仓将被清算
	TotalMarginBalance fixedpoint.Value `json:"totalMarginBalance"`

	// TotalOpenOrderInitialMargin 总开仓订单初始保证金
	// 对于 USDⓈ-M 合约：
	// 可用订单余额 = max(0, 全仓钱包余额 + ∑全仓未实现盈亏 - (∑全仓初始保证金 + ∑逐仓开仓订单初始保证金))
	// 逐仓开仓订单初始保证金 = abs(逐仓当前名义价值) × IMR - abs(数量) × IMR × 标记价格
	TotalOpenOrderInitialMargin fixedpoint.Value `json:"totalOpenOrderInitialMargin"`

	// TotalPositionInitialMargin 总持仓初始保证金
	TotalPositionInitialMargin fixedpoint.Value `json:"totalPositionInitialMargin"`
	// TotalUnrealizedProfit 总未实现盈亏
	TotalUnrealizedProfit fixedpoint.Value `json:"totalUnrealizedProfit"`

	// AvailableBalance 可用余额
	AvailableBalance fixedpoint.Value `json:"availableBalance"`
}

// MarginAccountInfo 全仓保证金账户信息
type MarginAccountInfo struct {
	// BorrowEnabled 是否允许借贷
	BorrowEnabled bool `json:"borrowEnabled"`
	// MarginLevel 保证金水平
	MarginLevel fixedpoint.Value `json:"marginLevel"`
	// TotalAssetOfBTC 总资产（以 BTC 计价）
	TotalAssetOfBTC fixedpoint.Value `json:"totalAssetOfBtc"`
	// TotalLiabilityOfBTC 总负债（以 BTC 计价）
	TotalLiabilityOfBTC fixedpoint.Value `json:"totalLiabilityOfBtc"`
	// TotalNetAssetOfBTC 总净资产（以 BTC 计价）
	TotalNetAssetOfBTC fixedpoint.Value `json:"totalNetAssetOfBtc"`
	// TradeEnabled 是否允许交易
	TradeEnabled bool `json:"tradeEnabled"`
	// TransferEnabled 是否允许转账
	TransferEnabled bool `json:"transferEnabled"`
	// Assets 用户资产映射表
	Assets MarginAssetMap `json:"userAssets"`
}

// IsolatedMarginAccountInfo 逐仓保证金账户信息
type IsolatedMarginAccountInfo struct {
	// TotalAssetOfBTC 总资产（以 BTC 计价）
	TotalAssetOfBTC fixedpoint.Value `json:"totalAssetOfBtc"`
	// TotalLiabilityOfBTC 总负债（以 BTC 计价）
	TotalLiabilityOfBTC fixedpoint.Value `json:"totalLiabilityOfBtc"`
	// TotalNetAssetOfBTC 总净资产（以 BTC 计价）
	TotalNetAssetOfBTC fixedpoint.Value `json:"totalNetAssetOfBtc"`
	// Assets 用户资产映射表
	Assets IsolatedMarginAssetMap `json:"userAssets"`
}

// NewAccount 创建新的账户对象
// 初始化默认值，账户类型默认为现货
func NewAccount() *Account {
	futuresAccount := &FuturesAccount{
		Assets:    make(FuturesAssetMap),
		Positions: make(FuturesPositionMap),
	}

	return &Account{
		AccountType:        "spot",
		FuturesInfo:        futuresAccount,
		MarginInfo:         nil,
		IsolatedMarginInfo: nil,
		MarginLevel:        fixedpoint.Zero,
		MarginTolerance:    fixedpoint.Zero,
		BorrowEnabled:      BoolPtr(false),
		TransferEnabled:    BoolPtr(false),
		MarginRatio:        fixedpoint.Zero,
		LiquidationPrice:   fixedpoint.Zero,
		LiquidationRate:    fixedpoint.Zero,
		MakerFeeRate:       fixedpoint.Zero,
		TakerFeeRate:       fixedpoint.Zero,
		TotalAccountValue:  fixedpoint.Zero,
		CanDeposit:         false,
		CanTrade:           false,
		CanWithdraw:        false,
		balances:           make(BalanceMap),
	}

}

// Balances 锁定余额并返回余额的副本
// 线程安全，返回余额映射表的副本
func (a *Account) Balances() (d BalanceMap) {
	a.Lock()
	d = a.balances.Copy()
	a.Unlock()
	return d
}

// Balance 获取指定货币的余额
// 如果余额不存在，返回零余额
func (a *Account) Balance(currency string) (balance Balance, ok bool) {
	a.Lock()
	balance, ok = a.balances[currency]
	a.Unlock()
	if !ok {
		balance = NewZeroBalance(currency)
	}

	return balance, ok
}

// SetBalance 设置指定货币的余额
// 线程安全
func (a *Account) SetBalance(currency string, bal Balance) {
	a.Lock()
	defer a.Unlock()

	bal.Currency = currency
	a.balances[currency] = bal
}

// AddBalance 增加指定货币的可用余额
// 如果余额不存在，则创建新的余额记录
func (a *Account) AddBalance(currency string, fund fixedpoint.Value) {
	a.Lock()
	defer a.Unlock()

	balance, ok := a.balances[currency]
	if ok {
		balance.Available = balance.Available.Add(fund)
		a.balances[currency] = balance
		return
	}

	a.balances[currency] = Balance{
		Currency:  currency,
		Available: fund,
		Locked:    fixedpoint.Zero,
	}
}

// UseLockedBalance 使用锁定余额
// 从锁定余额中扣除指定金额，如果锁定余额不足则返回错误
func (a *Account) UseLockedBalance(currency string, fund fixedpoint.Value) error {
	a.Lock()
	defer a.Unlock()

	balance, ok := a.balances[currency]
	if !ok {
		return fmt.Errorf("account balance %s does not exist", currency)
	}

	// simple case, using fund less than locked
	if balance.Locked.Compare(fund) >= 0 {
		balance.Locked = balance.Locked.Sub(fund)
		a.balances[currency] = balance
		return nil
	}

	return fmt.Errorf("trying to use more than locked: locked %v < want to use %v diff %v", balance.Locked, fund, balance.Locked.Sub(fund))
}

// QuantityDelta 数量容差，用于处理浮点数精度问题
var QuantityDelta = fixedpoint.MustNewFromString("0.00000000001")

// UnlockBalance 解锁余额
// 将锁定余额转换为可用余额，如果解锁金额超过锁定余额但在容差范围内，则允许解锁
func (a *Account) UnlockBalance(currency string, unlocked fixedpoint.Value) error {
	a.Lock()
	defer a.Unlock()

	balance, ok := a.balances[currency]
	if !ok {
		return fmt.Errorf("trying to unlocked inexisted balance: %s", currency)
	}

	// Instead of showing error in UnlockBalance,
	// since this function is only called when cancel orders,
	// there might be inequivalence in the last order quantity
	if unlocked.Compare(balance.Locked) > 0 {
		// check if diff is within delta
		if unlocked.Sub(balance.Locked).Compare(QuantityDelta) <= 0 {
			balance.Available = balance.Available.Add(balance.Locked)
			balance.Locked = fixedpoint.Zero
			a.balances[currency] = balance
			return nil
		}
		return fmt.Errorf("trying to unlocked more than locked %s: locked %v < want to unlock %v", currency, balance.Locked, unlocked)
	}

	balance.Locked = balance.Locked.Sub(unlocked)
	balance.Available = balance.Available.Add(unlocked)
	a.balances[currency] = balance
	return nil
}

// LockBalance 锁定余额
// 将可用余额转换为锁定余额，如果可用余额不足则返回错误
func (a *Account) LockBalance(currency string, locked fixedpoint.Value) error {
	a.Lock()
	defer a.Unlock()

	balance, ok := a.balances[currency]
	if ok && balance.Available.Compare(locked) >= 0 {
		balance.Locked = balance.Locked.Add(locked)
		balance.Available = balance.Available.Sub(locked)
		a.balances[currency] = balance
		return nil
	}

	return fmt.Errorf("insufficient available balance %s for lock: want to lock %v, available %v", currency, locked, balance.Available)
}

// UpdateBalances 更新账户余额
// 使用新的余额映射表更新账户余额，线程安全
func (a *Account) UpdateBalances(balances BalanceMap) {
	a.Lock()
	defer a.Unlock()

	if a.balances == nil {
		a.balances = make(BalanceMap)
	}

	for _, balance := range balances {
		a.balances[balance.Currency] = balance
	}
}

// UpdateFuturesPositions 更新合约持仓
// 使用新的持仓映射表更新合约持仓信息，线程安全
func (a *Account) UpdateFuturesPositions(positions FuturesPositionMap) {
	a.Lock()
	defer a.Unlock()

	maps.Copy(a.FuturesInfo.Positions, positions)
}

// Print 打印账户信息
// 输出账户类型、保证金水平、手续费率、余额等关键信息
func (a *Account) Print(log LogFunc) {
	a.Lock()
	defer a.Unlock()

	if a.AccountType != "" {
		log("AccountType: %s", a.AccountType)
	}

	switch a.AccountType {
	case AccountTypeMargin, AccountTypeFutures:
		if a.MarginLevel.Sign() != 0 {
			log("MarginLevel: %f", a.MarginLevel.Float64())
		}

		if a.MarginTolerance.Sign() != 0 {
			log("MarginTolerance: %f", a.MarginTolerance.Float64())
		}

		if a.BorrowEnabled != nil {
			log("BorrowEnabled: %v", *a.BorrowEnabled)
		}

		if a.MarginInfo != nil {
			log("MarginInfo: %#v", a.MarginInfo)
		}
	}

	if a.TransferEnabled != nil {
		log("TransferEnabled: %v", *a.TransferEnabled)
	}

	if a.MakerFeeRate.Sign() != 0 {
		log("MakerFeeRate: %v", a.MakerFeeRate)
	}

	if a.TakerFeeRate.Sign() != 0 {
		log("TakerFeeRate: %v", a.TakerFeeRate)
	}

	a.balances.Print(log)
}
