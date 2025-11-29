# 环境变量

## MAX 交易所

```shell
# MAX_QUERY_CLOSED_ORDERS_NUM_OF_PAGES=[页数]
# MAX 交易所 API 不支持基于时间范围的已关闭订单查询
# 我们只能通过页码同步已关闭的订单，这里是您想要同步的最大页数
MAX_QUERY_CLOSED_ORDERS_NUM_OF_PAGES=10


# MAX_QUERY_CLOSED_ORDERS_LIMIT=[每次查询的限制]
# 使用默认限制 1000 可能会导致服务器响应超时，您可以降低此限制以防止此类错误。
# 默认值 = 1000
MAX_QUERY_CLOSED_ORDERS_LIMIT=500


# MAX_QUERY_CLOSED_ORDERS_ALL=[1 或 0]
# MAX 交易所 API 不支持基于时间范围的已关闭订单查询
# 如果您想同步所有订单，必须从第一页开始
# 要启用此模式，请将此变量设置为 1
MAX_QUERY_CLOSED_ORDERS_ALL=1
```

