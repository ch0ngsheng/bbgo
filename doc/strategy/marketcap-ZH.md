### 市值策略

此策略将根据来自 coinmarketcap 的市值重新平衡您的投资组合。

### 先决条件 

在环境变量中设置您的 `COINMARKETCAP_API_KEY`。

#### 参数

- `interval`
    - 重新平衡投资组合的时间间隔，例如 `5m`、`1h`
- `quoteCurrency`
    - 您投资组合的计价货币，例如 `USDT`、`TWD`。
- `quoteCurrencyWeight`
    - 计价货币在您投资组合中的权重。其余权重将按市值分配给其他货币。
- `baseCurrencies`
    - 您想在投资组合中持有的货币列表。
- `threshold`
    - 当前权重与目标权重之间的差异阈值，用于触发重新平衡。例如，如果阈值为 `1%`，`BTC` 的当前权重为 `52%`，目标权重为 `50%`，则策略将卖出 `BTC` 直到达到 `50%`。
- `dryRun`
    - 如果为 `true`，则策略不会下订单。
- `maxAmount` 
    - 每个订单在计价货币中的最大金额。

#### 示例

参见 [marketcap.yaml](../../config/marketcap.yaml)

