## TWAP 订单执行

是的，bbgo 支持 TWAP 订单执行。如果您有一个大额订单要执行，
您可以使用此功能根据订单簿中的第一个买/卖价格更新您的订单价格。


### 用法

```
bbgo execute-order --session binance --symbol=BTCUSDT \
   --side=sell \
   --target-quantity=100.0 \
   --slice-quantity=0.01 \
   --stop-price=58000
```

上述命令将总共卖出 100 BTC，对于每个切片，它下一个 0.01 BTC 的限价卖出订单，并且只有当价格高于 58000 时才下卖出订单。

```
bbgo execute-order --session max --symbol=USDTTWD --side=sell --target-quantity=1000.0 --slice-quantity=100.0 --stop-price=28.90
```

`--symbol=SYMBOL` 是市场的交易对，交易对应为大写，例如 `USDTTWD` 或 `BTCUSDT`

`--side=SIDE` 是您的订单方向。可以是 `buy` 或 `sell`。

`--target-quantity=TARGET_QUANTITY` 是您想要买入/卖出的最终数量。

`--slice-quantity=SLICE_QUANTITY` 是每个订单的切片数量。例如，如果您有 targetQuantity=100.0 和 sliceQuantity=10.0，则订单将被拆分为 10 个订单。

`--stop-price` 您的订单的最高/最低价格。例如，当前最佳买/卖价格是 28.65 和 28.70，
如果您的买入止损价格为 `28.60`，您的买入订单将保持在价格 `28.6` 并且不会被更新。
如果您的卖出止损价格为 `28.75`，您的卖出订单将保持在价格 `28.75` 并且不会被更新。

`--price-ticks` 价格的增量档位价差。例如，当前最佳买/卖价格是 28.00 和 28.10，
USDT/TWD 交易对的单档位是 0.01，
如果您设置 `--price-ticks=2`，则订单执行器将为您的买入订单使用 28.00 + 0.01 * 2，为您的卖出订单使用 28.10 - 0.01 * 2。

`--deadline` 您的订单执行的截止时间，如果时间超过截止时间，则剩余数量将作为市价单发送。

