### 支撑策略

此策略使用高成交量的 K 线作为支撑并买入目标资产，然后在指定价格获利了结。


#### 参数

- `symbol`
    - 交易对符号，例如 `BTCUSDT`、`ETHUSDT`
- `quantity`
    - 每个订单的数量
- `interval`
    - K 线时间间隔，例如 `5m`、`1h`
- `minVolume`
    - 阈值，例如 `1000000`、`5000000`。成交量大于此值的 K 线被视为支撑，并触发市价买入订单。  
- `triggerMovingAverage`
    - 当前 K 线时间间隔中的 MA 窗口，用于过滤噪声。收盘价必须低于此 MA 才能触发买入订单。
    - `interval`
        - K 线时间间隔，例如 `5m`、`1h`
    - `window`
        - 指定 K 线时间间隔中的 MA 窗口，用于过滤噪声。
- `longTermMovingAverage`
    - 更长 K 线时间间隔中的 MA 窗口。收盘价必须高于此 MA 才能触发买入订单。
    - `interval`
        - K 线时间间隔，例如 `5m`、`1h`
    - `window`
        - 指定 K 线时间间隔中的 MA 窗口，用于过滤噪声。
- `maxBaseAssetBalance`
    - 目标资产的最大数量。如果当前余额达到此阈值，将不会提交订单。
- `minQuoteAssetBalance`
    - 计价资产的最小数量。如果当前余额达到此阈值，将不会提交订单。
- `targets`
    - `profitPercentage`
        - 止盈比率，例如 0.01 表示当价格上涨 1% 时止盈。 
    - `quantityPercentage`
        - 止盈的持仓比率，例如 0.5 表示止盈时卖出原始买入订单持仓的 50%。 
- `trailingStopTarget`
  - 使用追踪止损止盈
  - `callbackRatio`
    - 追踪止损的回调比率
  - `minimumProfitPercentage`
    - 追踪止损的最小利润比率。当利润高于最小值时触发追踪止损。


#### 示例

参见 [support.yaml](../../config/support.yaml)

