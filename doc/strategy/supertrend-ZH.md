### 超级趋势策略

此策略使用超级趋势指标作为趋势，DEMA 指标作为噪声过滤器。
超级趋势策略需要启用保证金才能提交空单，您可以使用 `leverage` 参数来限制风险。
**请注意，使用大于 1 的杠杆具有高风险。**


#### 参数

- `symbol`
    - 交易对符号，例如 `BTCUSDT`、`ETHUSDT`
- `interval`
    - K 线时间间隔，例如 `5m`、`1h`
- `leverage`
    - 订单的杠杆。  
- `fastDEMAWindow`
    - 快速 DEMA 的 MA 窗口。
- `slowDEMAWindow`
    - 慢速 DEMA 的 MA 窗口。
- `superTrend`
    - 用于决定当前趋势的超级趋势指标。
    - `averageTrueRangeWindow`
        - 超级趋势使用的 ATR 指标的 MA 窗口。 
    - `averageTrueRangeMultiplier`
        - 用于计算上下限价格的乘数，越高，趋势越强，但也会降低敏感性。
- `linearRegression`
    - 使用线性回归作为趋势确认
    - `interval`
        - 线性回归的时间间隔
    - `window`
        - 线性回归的窗口
- `takeProfitAtrMultiplier`
    - 根据 ATR 倍数设置止盈，0 表示禁用此功能。
- `stopLossByTriggeringK`
    - 将止损价格设置为触发 K 线的最低/最高价。
- `stopByReversedSupertrend`
    - 通过反向超级趋势信号止盈/止损。
- `stopByReversedDema`
    - 通过反向 DEMA 信号止盈/止损。
- `stopByReversedLinGre`
    - 通过反向线性回归信号止盈/止损。
- `exits`
    - 止盈/止损的退出方法
    - `roiStopLoss`
        - 持仓 ROI（当前为价格变化）的止损百分比
        - `percentage`


#### 示例

参见 [supertrend.yaml](../../config/supertrend.yaml)

