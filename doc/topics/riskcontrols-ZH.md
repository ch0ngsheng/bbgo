# 风险控制
------------

### 1. 介绍

为策略创建了两种类型的风险控制：
- 持仓限制风险控制 (pkg/risk/riskcontrol/position.go)
- 熔断风险控制 (pkg/risk/riskcontrol/circuit_break.go)

### 2. 持仓限制风险控制

初始化：

```go
s.positionRiskControl = riskcontrol.NewPositionRiskControl(s.PositionHardLimit, s.MaxPositionQuantity, s.orderExecutor.TradeCollector())

s.positionRiskControl.OnReleasePosition(func(quantity fixedpoint.Value, side types.SideType) {
    createdOrders, err := s.orderExecutor.SubmitOrders(ctx, types.SubmitOrder{
        Symbol:   s.Symbol,
        Market:   s.Market,
        Side:     side,
        Type:     types.OrderTypeMarket,
        Quantity: quantity,
    })

    if err != nil {
        log.WithError(err).Errorf("failed to submit orders")
        return
    }

    log.Infof("created position release orders: %+v", createdOrders)
})
```

策略应提供 OnReleasePosition 回调，当持仓（正或负）超过硬限制时将调用该回调。

在提交订单之前修改数量：

```
    buyQuantity, sellQuantity := s.positionRiskControl.ModifiedQuantity(s.Position.Base)
```

它根据硬限制和持仓计算买入和卖出数量的缩减。

### 3. 熔断风险控制

初始化

```go
s.circuitBreakRiskControl = riskcontrol.NewCircuitBreakRiskControl(
    s.Position,
    session.Indicators(s.Symbol).EWMA(s.CircuitBreakEMA),
    s.CircuitBreakLossThreshold,
    s.ProfitStats,
    24*time.Hour)
```

应该传入持仓和盈亏状态。还需要一个价格 EWMA 来计算未实现盈亏。


验证参数：

```
if s.CircuitBreakLossThreshold.Float64() > 0 {
    return fmt.Errorf("circuitBreakLossThreshold should be non-positive")
}
return nil
```

熔断条件应该不大于零。

在提交订单之前检查熔断：
```
    // 当累计亏损超过熔断条件时熔断
    if s.circuitBreakRiskControl.IsHalted(kline.EndTime) {
        return
    }

    submitOrders, err := s.generateSubmitOrders(ctx)
    if err != nil {
        log.WithError(err).Error("failed to generate submit orders")
        return
    }
    log.Infof("submit orders: %+v", submitOrders)

    if s.DryRun {
        log.Infof("dry run, not submitting orders")
        return
    }
```

请注意，如果有多个提交订单的地方，建议在 Strategy.Run() 的一个地方检查并重用该标志，然后再提交订单。这可以避免从 IsHalted() 生成重复的日志。

