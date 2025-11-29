# GRPC 服务器

## 集成 GRPC 服务

### 安装 Evans

```shell
brew tap ktr0731/evans
brew install evans
```

使用 gRPC 服务器选项启动您的 bbgo：

```shell
go run ./cmd/bbgo run --config grid_kucoin.yaml  --debug --enable-grpc
```

gRPC 服务器端口位于 50051（默认端口），您可以使用 evans 连接到 gRPC 服务器：

```shell
evans --host localhost --port 50051 -r repl
```

```shell
bbgo@localhost:6688> package bbgo
bbgo@localhost:6688> show service
bbgo@localhost:6688> show message
```

您可以使用 evans 获取消息的描述：

```shell
bbgo@localhost:6688> desc QueryKLinesRequest
+-----------+-------------+----------+
|   FIELD   |    TYPE     | REPEATED |
+-----------+-------------+----------+
| exchange  | TYPE_STRING | false    |
| interval  | TYPE_STRING | false    |
| limit     | TYPE_INT64  | false    |
| symbol    | TYPE_STRING | false    |
| timestamp | TYPE_INT64  | false    |
+-----------+-------------+----------+
```


您可以通过 evans 发送请求：

```shell
evans -r cli call --file evans/userDataService/subscribe.json  bbgo.UserDataService.Subscribe
evans -r cli call --file evans/marketDataService/subscribe_kline.json  bbgo.MarketDataService.Subscribe
```



