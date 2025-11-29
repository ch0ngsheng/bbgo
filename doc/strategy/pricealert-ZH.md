### 价格提醒策略

当指定交易对的价格变化大于阈值时，此策略将向指定频道发送通知。


### 先决条件 
在使用价格提醒策略之前，请设置 Telegram/Slack 通知。参见 [设置 Telegram 机器人通知
](../configuration/telegram.md) 和 [设置 Slack 通知](../configuration/slack.md)。


#### 参数

- `symbol`
    - 交易对符号，例如 `BTCUSDT`、`ETHUSDT`
- `interval`
    - K 线时间间隔，例如 `5m`、`1h`
- `minChange`
    - 提醒阈值，例如 `100`、`500`。这是价格变化的固定值。单个 K 线中任何大于此值的价格变化都会触发提醒。  


#### 示例

参见 [pricealert.yaml](../../config/example/pricealert.yaml) 和 [pricealert-tg.yaml](../../config/pricealert-tg.yaml)

