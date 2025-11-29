# 同步私有交易数据

您可以使用以下配置（将其添加到您的 bbgo.yaml）来同步您的私有交易数据，例如已关闭的订单和交易：

```yaml
sync:
  # since 是您想要开始同步的日期
  since: 2019-11-01

  # 如果您定义了多个会话，但不想同步所有会话，可以在这里定义一个列表
  sessions:
  - binance
  - max

  # 可选，如果您想从 websocket 流中插入交易和订单
  # 如果您运行多个 bbgo 实例，应该避免启用此选项
  userDataStream:
    # 如果您设置此项，所有接收到的交易将被写入数据库
    trades: true
    # 如果您设置此项，所有接收到的已成交订单将被写入数据库
    filledOrders: true

  # symbols 是您想要同步的交易对
  # 如果未定义，BBGO 将尝试根据您现有的账户余额猜测您的交易对
  symbols:
  - BTCUSDT
  - ETHUSDT
  - LINKUSDT
```

然后您可以通过运行以下命令开始同步：

```shell
bbgo sync --config config/bbgo.yaml
```

或者直接（如果您在当前工作目录中有 bbgo.yaml）：

```shell
bbgo sync
```

