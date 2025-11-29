### 重新平衡策略

此策略根据目标权重自动重新平衡您的投资组合。

#### 参数

- `schedule`
    - 用于安排重新平衡执行的 CRON 表达式，例如：`@every 5m`、`@every 1h`、`0 0 * * * *`。
    - [CRON 表达式格式](https://pkg.go.dev/github.com/robfig/cron#hdr-CRON_Expression_Format)
- `quoteCurrency`
    - 交易市场中的计价货币，例如 `USDT`、`TWD`。
- `targetWeights`
    - 定义投资组合中每种基础货币的期望目标权重的映射。
- `threshold`
    - 阈值表示当前权重与目标权重之间的最大允许差异，将启动重新平衡。例如，阈值设置为 `1%`，如果 `BTC` 的当前权重为 `52%`，目标权重为 `50%`，则策略将卖出 `BTC` 直到达到 `50%`。
- `maxAmount` 
    - 每个订单在计价货币中的最高允许值。
- `orderType`
    - 要下的订单类型，例如 `LIMIT`、`LIMIT_MAKER`、`MARKET`
- `priceType`
    - 用于确定买入或卖出货币价格的方法，例如 `MAKER`、`TAKER`、`MID`、`LAST`
- `balanceType`
    - 确定如何计算当前权重。如果设置为 `TOTAL`，权重将包括锁定资金。例如 `TOTAL`、`AVAILABLE`。
- `dryRun`
    - 如果设置为 `true`，策略将模拟重新平衡而不实际下订单。
- `onStart`
    - 指示策略启动时是否重新平衡投资组合。

#### 示例

参见 [rebalance.yaml](../../config/rebalance.yaml)

