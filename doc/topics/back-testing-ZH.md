## 回测

*在开始回测之前，您需要设置 [MySQL](../../README.md#configure-mysql-database) 或 [SQLite3
](../../README.md#configure-sqlite3-database)。强烈建议使用 MySQL。*

首先，您需要在 `bbgo.yaml` 中添加回测配置：

```yaml
backtest:
  # 您的回测将从 2021-01-10 开始，请确保在 2021-01-10 之前同步数据 
  # 因为像 EMA 这样的指标需要更多数据来计算当前的 EMA 值。
  startTime: "2021-01-10"

  # 您的回测将在 2021-01-10 结束
  endTime: "2021-01-21"
  
  # 您想要同步和回测的交易对数据
  symbols:
  - BTCUSDT

  sessions:
  - binance
  
  # feeMode 是可选的
  # 有效值为：quote, native, token
  #   quote: 始终从计价余额中扣除手续费
  #   native: 加密货币交易所手续费扣除，买入订单的基础手续费，卖出订单的计价手续费。
  #   token: 将手续费计为加密货币交易所手续费代币
  # feeMode: quote
  
  accounts:
    # 您想要开始的初始账户余额
    binance: # 交易所名称
      balances:
        BTC: 0.0
        USDT: 10000.0
```

关于日期格式的说明，支持以下日期格式：
* RFC3339，看起来像 `2006-01-02T15:04:05Z07:00`
* RFC822，看起来像 `02 Jan 06 15:04 MST`
* 您也可以使用 `2021-11-26T15:04:56`

然后，您可以同步远程交易所 K 线（蜡烛图）数据用于回测：

```sh
bbgo backtest -v --sync --config config/grid.yaml
```

要自定义同步数据范围，添加 `--sync-from`：

```sh
bbgo backtest -v --sync --sync-only --sync-from 2020-11-01 --config config/grid.yaml
```

请注意，您应该从 startTime 之前的更早日期开始同步，因为像 EMA 这样的指标需要更多数据来计算当前的 EMA 值。
这里我们在 `2021-01-10` 之前同步一个月。

- `--sync` - 在我们开始回测之前，将数据同步到最新数据点。
- `--sync-only` - 仅执行回测数据同步。不运行回测。
- `--sync-from` - 从特定端点同步数据。请注意，一旦您开始同步，您不能简单地在初始日期之前添加更多数据。
- `-v` - 详细消息输出
- `--config config/grid.yaml` - 使用特定的配置文件而不是默认配置文件 `./bbgo.yaml`

运行回测：

```sh
bbgo backtest --base-asset-baseline --config config/grid.yaml
```

如果您正在开发策略，您可能想从这样的命令开始：

```shell
godotenv -f .env.local -- go run ./cmd/bbgo backtest --config config/grid.yaml --base-asset-baseline
```

## 另请参见

* [apps/backtest-report](../../apps/backtest-report) - BBGO 的内置回测报告查看器

* [MDD](https://www.investopedia.com/terms/m/maximum-drawdown-mdd.asp) - 如果您想测试最大回撤（MDD），您可以将开始日期调整到 2020-03-12 附近。

