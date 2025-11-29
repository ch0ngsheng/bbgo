* [English👈](./README.md)
* [中文](./README.zh_TW.md)

# BBGO

一个用 Go 编写的现代加密货币交易机器人框架。

## 当前状态

[![Go](https://github.com/c9s/bbgo/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/c9s/bbgo/actions/workflows/go.yml)
[![GoDoc](https://godoc.org/github.com/c9s/bbgo?status.svg)](https://pkg.go.dev/github.com/c9s/bbgo)
[![Go Report Card](https://goreportcard.com/badge/github.com/c9s/bbgo)](https://goreportcard.com/report/github.com/c9s/bbgo)
[![DockerHub](https://img.shields.io/docker/pulls/yoanlin/bbgo.svg)](https://hub.docker.com/r/yoanlin/bbgo)
[![Coverage Status](http://codecov.io/github/c9s/bbgo/coverage.svg?branch=main)](http://codecov.io/github/c9s/bbgo?branch=main)
<img alt="open collective badge" src="https://opencollective.com/bbgo/tiers/badge.svg">
<img alt="open collective badge" src="https://opencollective.com/bbgo/tiers/backer/badge.svg?label=backer&color=brightgreen" />

## 社区

[![Telegram Global](https://img.shields.io/badge/telegram-global-blue.svg)](https://t.me/bbgo_intl)
[![Telegram Taiwan](https://img.shields.io/badge/telegram-tw-blue.svg)](https://t.me/bbgocrypto)
[![Twitter](https://img.shields.io/twitter/follow/bbgotrading?label=Follow&style=social)](https://twitter.com/bbgotrading)

## 您可以使用 BBGO 做什么

### 交易机器人用户 💁‍♀️ 💁‍♂️

您可以使用 BBGO 运行内置策略。

### 策略开发者 🥷

您可以使用 BBGO 的交易单元和回测单元来实现自己的策略。

### 交易单元开发者 🧑‍💻

您可以使用 BBGO 的底层通用交易所 API；目前它支持 4+ 个主要交易所，因此您不必重复实现。

## 功能特性

- 交易所抽象接口。
- 流集成（用户数据 WebSocket、市场数据 WebSocket）。
- 通过 WebSocket 实时订单簿集成。
- TWAP 订单执行支持。参见 [TWAP 订单执行](./doc/topics/twap.md)
- 盈亏（PnL）计算。
- Slack/Telegram 通知。
- 回测：基于 K 线的回测引擎。参见 [回测](./doc/topics/back-testing.md)
- 内置参数优化工具。
- 内置网格策略和许多其他内置策略。
- 多交易所会话支持：您可以使用不同的账户或子账户连接到 2 个以上的交易所。
- 指标接口类似于 `pandas.Series`（[系列](https://github.com/c9s/bbgo/blob/main/doc/development/series.md)）（[用法](https://github.com/c9s/bbgo/blob/main/doc/development/indicator.md)）：
    - [累积/派发指标](./pkg/indicator/ad.go)
    - [Arnaud Legoux 移动平均线](./pkg/indicator/alma.go)
    - [平均真实波幅](./pkg/indicator/atr.go)
    - [布林带](./pkg/indicator/boll.go)
    - [商品通道指数](./pkg/indicator/cci.go)
    - [累积移动平均线](./pkg/indicator/cma.go)
    - [双指数移动平均线](./pkg/indicator/dema.go)
    - [方向性运动指数](./pkg/indicator/dmi.go)
    - [布朗运动漂移因子](./pkg/indicator/drift.go)
    - [简易波动指标](./pkg/indicator/emv.go)
    - [指数加权移动平均线](./pkg/indicator/ewma.go)
    - [赫尔移动平均线](./pkg/indicator/hull.go)
    - [趋势线（工具）](./pkg/indicator/line.go)
    - [移动平均收敛散度指标](./pkg/indicator/macd.go)
    - [能量潮指标](./pkg/indicator/obv.go)
    - [枢轴点](./pkg/indicator/pivot.go)
    - [运行移动平均线](./pkg/indicator/rma.go)
    - [相对强弱指数](./pkg/indicator/rsi.go)
    - [简单移动平均线](./pkg/indicator/sma.go)
    - [Ehler 超级平滑滤波器](./pkg/indicator/ssf.go)
    - [随机振荡器](./pkg/indicator/stoch.go)
    - [超级趋势](./pkg/indicator/supertrend.go)
    - [三重指数移动平均线](./pkg/indicator/tema.go)
    - [Tillson T3 移动平均线](./pkg/indicator/till.go)
    - [三角移动平均线](./pkg/indicator/tma.go)
    - [可变指数动态平均线](./pkg/indicator/vidya.go)
    - [波动率指标](./pkg/indicator/volatility.go)
    - [成交量加权平均价格](./pkg/indicator/vwap.go)
    - [零滞后指数移动平均线](./pkg/indicator/zlema.go)
    - 以及更多...
- HeikinAshi OHLC / 普通 OHLC（查看[此配置](https://github.com/c9s/bbgo/blob/main/config/skeleton.yaml#L5)）
- React 驱动的 Web 仪表板。
- Docker 镜像就绪。
- Kubernetes 支持。
- Helm 图表就绪。
- 高精度浮点数（最多 16 位数字，使用 `-tags dnum` 运行）。

## 截图

![bbgo dashboard](assets/screenshots/dashboard.jpeg)

![bbgo backtest report](assets/screenshots/backtest-report.jpg)

## 内置策略

| 策略        | 描述                                                                                                                             | 类型       | 回测支持 |
|-------------|-----------------------------------------------------------------------------------------------------------------------------------------|------------|------------------|
| grid        | 第一代网格策略，提供更多灵活性，但您需要准备库存                                                                                                   | maker      |                  |
| grid2       | 第二代网格策略，可以将您的计价资产转换为网格，支持基础+计价模式                              | maker      |                  |
| bollgrid    | 使用内置布林带指标实现的基本网格策略                                                         | maker      |                  | 
| xmaker      | 跨交易所做市策略，它在另一侧对冲您的库存风险                                                  | maker      | no               |
| xnav        | 此策略帮助您记录当前净资产价值                                                                              | tool       | no               |
| xalign      | 此策略自动对齐您的余额持仓                                                                                | tool       | no               |
| xfunding    | 资金费率策略                                                                                                             | funding    | no               |
| autoborrow  | 此策略使用保证金借入资产，帮助您保持最小余额                                                        | tool       | no               |
| pivotshort  | 此策略找到枢轴低点，当价格突破前一个低点时进入交易                                            | long/short |                  |
| schedule    | 此策略定期以固定数量买入/卖出，您可以使用它作为单一 DCA，或用于补充手续费资产如 BNB。       | tool       |                  |
| irr         | 此策略基于预测回报率开仓                                                                    | long/short |                  |
| bollmaker   | 此策略持有长期多/空持仓，在两侧下挂单，并使用布林带控制持仓大小 | maker      |                  |
| wall        | 此策略在订单簿上创建一堵墙（大量订单）                                                                       | maker      | no               |
| scmaker     | 此做市策略专为稳定币市场设计，如 USDC/USDT                                                         | maker      |                  |
| drift       |                                                                                                                                         | long/short |                  |
| rsicross    | 当快速 RSI 上穿慢速 RSI 时，此策略开多仓，这是使用 v2 指标的演示策略       | long/short |                  |
| marketcap   | 此策略实现基于市值重新平衡投资组合的策略                                    | rebalance  | no               |
| supertrend  | 此策略使用 DEMA 和超级趋势指标开多/空仓                                                        | long/short |                  |
| trendtrader | 此策略基于趋势线突破开多/空仓                                                                 | long/short |                  |
| elliottwave |                                                                                                                                         | long/short |                  |
| ewoDgtrd    |                                                                                                                                         | long/short |                  |
| fixedmaker  |                                                                                                                                         | maker      |                  |
| factoryzoo  |                                                                                                                                         | long/short |                  |
| fmaker      |                                                                                                                                         | maker      |                  |
| linregmaker | 基于线性回归的做市商                                                                                                  | maker      |                  |
| convert     | 转换策略是一个工具，帮助您将特定资产转换为目标资产                                                      | tool       | no               |




## 支持的交易所

- Binance 现货交易所（和 binance.us）
- OKX 现货交易所（原 OKEX）
- Kucoin 现货交易所
- MAX 现货交易所（位于台湾）
- Bitget 交易所
- Bybit 交易所

## 文档和通用主题

- 查看[文档索引](doc/README.md)

## 要求

* Go SDK 1.22

* Linux / MacOS / Windows (WSL)

* 注册账户后获取您的交易所 API 密钥和密钥（您可以选择一个或多个交易所）：

  - MAX: <https://max.maicoin.com/signup?r=c7982718>
  - Binance: <https://accounts.binance.com/en/register?ref=38192708>
  - OKEx: <https://www.okex.com/join/2412712?src=from:ios-share>
  - Kucoin: <https://www.kucoin.com/ucenter/signup?rcode=r3KX2D4>

  这个项目由一小群人维护和支持。如果您想支持这个项目，请使用上面提供的推荐代码链接在交易所注册。

## 安装

### 从二进制文件安装

以下脚本将帮助您设置配置文件和 dotenv 文件：

```sh
# 币安交易所的网格交易策略
bash <(curl -s https://raw.githubusercontent.com/c9s/bbgo/main/scripts/setup-grid.sh) binance

# MAX 交易所的网格交易策略
bash <(curl -s https://raw.githubusercontent.com/c9s/bbgo/main/scripts/setup-grid.sh) max

# 币安交易所的布林带网格交易策略
bash <(curl -s https://raw.githubusercontent.com/c9s/bbgo/main/scripts/setup-bollgrid.sh) binance

# MAX 交易所的布林带网格交易策略
bash <(curl -s https://raw.githubusercontent.com/c9s/bbgo/main/scripts/setup-bollgrid.sh) max
```

如果您已经在某处有配置，仅下载脚本可能适合您：

```sh
bash <(curl -s https://raw.githubusercontent.com/c9s/bbgo/main/scripts/download.sh)
```

或参考[发布页面](https://github.com/c9s/bbgo/releases)并手动下载。

自 v2 起，我们添加了来自 dnum 的新浮点数实现，以支持更高精度的十进制数。要下载和设置，请参考 [Dnum 安装](doc/topics/dnum-binary.md)

### 一键 Linode StackScript

StackScript 允许您一键部署带有 bbgo 的轻量级实例。

- BBGO grid on Binance <https://cloud.linode.com/stackscripts/950715>
- BBGO grid USDT/TWD on MAX <https://cloud.linode.com/stackscripts/793380>
- BBGO grid USDC/TWD on MAX <https://cloud.linode.com/stackscripts/797776>
- BBGO grid LINK/TWD on MAX <https://cloud.linode.com/stackscripts/797774>
- BBGO grid USDC/USDT on MAX <https://cloud.linode.com/stackscripts/797777>
- BBGO grid on MAX <https://cloud.linode.com/stackscripts/795788>
- BBGO bollmaker on Binance <https://cloud.linode.com/stackscripts/1002384>

### 从源码构建

参见 [从源码构建](./doc/build-from-source.md)

## 配置

添加您的 dotenv 文件：

```sh
# 对于币安交易所，如果您有的话
BINANCE_API_KEY=
BINANCE_API_SECRET=

# 如果您想使用 binance.us，将此更改为 1
BINANCE_US=0

# 对于 MAX 交易所，如果您有的话
MAX_API_KEY=
MAX_API_SECRET=

# 对于 OKEx 交易所，如果您有的话
OKEX_API_KEY=
OKEX_API_SECRET=
OKEX_API_PASSPHRASE

# 对于 kucoin 交易所，如果您有的话
KUCOIN_API_KEY=
KUCOIN_API_SECRET=
KUCOIN_API_PASSPHRASE=
KUCOIN_API_KEY_VERSION=2

# 对于 Bybit 交易所，如果您有的话
BYBIT_API_KEY=
BYBIT_API_SECRET=
```

准备您的 dotenv 文件 `.env.local` 和 BBGO yaml 配置文件 `bbgo.yaml`。

要查看可用的环境变量，请参见 [环境变量](./doc/configuration/envvars.md)

最小的 bbgo.yaml 可以通过以下方式生成：

```sh
curl -o bbgo.yaml https://raw.githubusercontent.com/c9s/bbgo/main/config/minimal.yaml
```

运行策略：

```sh
bbgo run
```

启动带有前端仪表板的 bbgo：

```sh
bbgo run --enable-webserver
```

如果您想切换到另一个 dotenv 文件，可以添加 `--dotenv` 选项或 `--config`：

```sh
bbgo sync --dotenv .env.dev --config config/grid.yaml --session binance
```

查询转账历史：

```sh
bbgo transfer-history --session max --asset USDT --since "2019-01-01"
```

<!--
计算盈亏：

```sh
bbgo pnl --exchange binance --asset BTC --since "2019-01-01"
```
-->

## 高级配置

### 与币安同步系统时间

BBGO 为 UNIX 系统/子系统提供了与币安同步日期的脚本。需要预先安装 `jq` 和 `bc`。
要在 Ubuntu 中安装依赖项，请尝试以下命令：

```bash
sudo apt install -y bc jq
```

要同步日期，请尝试：

```bash
sudo ./scripts/sync_time.sh
```

您也可以将脚本添加到 crontab，以便系统时间可以定期与币安同步。

### 测试网（模拟交易）

目前仅支持币安测试网。要在测试网中运行 bbgo，请从 [币安测试网络](https://testnet.binance.vision) 申请新的 API 密钥，并在启动 bbgo 之前设置以下环境变量：

```bash
export PAPER_TRADE=1
export DISABLE_MARKET_CACHE=1 # 测试网支持的交易对远少于主网
```

### 通知

- [设置 Telegram 通知](./doc/configuration/telegram.md)
- [设置 Slack 通知](./doc/configuration/slack.md)

### 同步交易数据

默认情况下，BBGO 不会从交易所会话同步您的交易数据，因此很难正确计算您的盈亏。

通过将交易和订单同步到本地数据库，您可以获得一些好处，如盈亏计算、回测和资产计算。

您只能使用一个数据库驱动程序 MySQL 或 SQLite 来存储您的交易数据。

**注意**：SQLite 未完全支持，我们建议您使用 MySQL 而不是 SQLite。

#### 配置 MySQL 数据库

要使用 MySQL 数据库进行数据同步，首先，您需要安装 MySQL 服务器：

```sh
# 对于 Ubuntu Linux
sudo apt-get install -y mysql-server

# 对于较新的 Ubuntu Linux
sudo apt install -y mysql-server
```

或[在 docker 中运行](https://hub.docker.com/_/mysql)

创建您的 mysql 数据库：

```sh
mysql -uroot -e "CREATE DATABASE bbgo CHARSET utf8"
```

然后在您的 `.env.local` 文件中放入这些环境变量：

```sh
DB_DRIVER=mysql
DB_DSN="user:password@tcp(127.0.0.1:3306)/bbgo"
```

#### 配置 Sqlite3 数据库

要使用 SQLite3 而不是 MySQL，只需在您的 `.env.local` 文件中放入这些环境变量：

```sh
DB_DRIVER=sqlite3
DB_DSN=bbgo.sqlite3
```

## 同步您自己的交易数据

一旦您配置了数据库，您就可以从交易所同步您自己的交易数据。

参见 [配置私有交易数据同步](./doc/configuration/sync.md)

## 使用 Redis 在 BBGO 会话之间保持持久性

要使用 Redis，首先您需要安装 Redis 服务器：

```sh
# 对于 Ubuntu/Debian Linux
sudo apt-get install -y redis

# 对于较新的 Ubuntu/Debian Linux
sudo apt install -y redis
```

在您的 `bbgo.yaml` 中设置以下环境变量：

```yaml
persistence:
  redis:
    host: 127.0.0.1  # Redis 服务器的 IP 地址或主机名，如果与 BBGO 在同一台机器上则为 127.0.0.1  
    port: 6379  # Redis 服务器端口，默认 6379
    db: 0  # 要使用的数据库编号。如果其他应用程序也在使用 Redis，您可以设置为另一个数据库以避免冲突。
```

## 内置策略

查看策略目录 [strategy](pkg/strategy) 了解所有内置策略：

- `pricealert` 策略演示如何使用通知系统 [pricealert](pkg/strategy/example/pricealert)。参见[文档](./doc/strategy/pricealert.md)。
- `buyandhold` 策略演示如何订阅 K 线事件并提交市价订单 [buyandhold](pkg/strategy/example/pricedrop)
- `bollgrid` 策略使用内置布林带指标实现基本网格策略 [bollgrid](pkg/strategy/bollgrid)
- `grid` 策略实现固定价格带网格策略 [grid](pkg/strategy/grid)。参见[文档](./doc/strategy/grid.md)。
- `supertrend` 策略使用超级趋势指标作为趋势，DEMA 指标作为噪声过滤器 [supertrend](pkg/strategy/supertrend)。参见[文档](./doc/strategy/supertrend.md)。
- `support` 策略使用高成交量的 K 线作为支撑 [support](pkg/strategy/support)。参见[文档](./doc/strategy/support.md)。
- `flashcrash` 策略实现捕获闪崩的策略 [flashcrash](pkg/strategy/flashcrash)
- `marketcap` 策略实现基于市值重新平衡投资组合的策略 [marketcap](pkg/strategy/marketcap)。参见[文档](./doc/strategy/marketcap.md)。
- `pivotshort` - 专注于做空的策略。
- `irr` - 回报率策略。
- `drift` - 漂移策略。
- `grid2` - 第二代网格策略。
- `rebalance` - 基于目标权重重新平衡您的投资组合。 [rebalance](pkg/strategy/rebalance)。参见[文档](./doc/strategy/rebalance.md)。

要运行这些内置策略，只需修改配置文件使其适合您，例如，如果您想运行 `buyandhold` 策略：

```sh
vim config/buyandhold.yaml

# 使用配置运行 bbgo
bbgo run --config config/buyandhold.yaml
```

## 回测

参见 [回测](./doc/topics/back-testing.md)

## 添加策略

参见 [开发策略](./doc/topics/developing-strategy.md)

## 编写您自己的私有策略

创建您的 go 包，使用 `go mod` 初始化仓库，并将 bbgo 添加为依赖项：

```sh
go mod init
go get github.com/c9s/bbgo@main
```

在策略文件中编写您自己的策略：

```sh
vim strategy.go
```

您可以从 <https://github.com/c9s/bbgo/blob/main/pkg/strategy/example/skeleton/strategy.go> 获取骨架策略

现在添加您的配置：

```sh
mkdir config
(cd config && curl -o bbgo.yaml https://raw.githubusercontent.com/c9s/bbgo/main/config/minimal.yaml)
```

将您的策略包路径添加到配置文件 `config/bbgo.yaml`

```yaml
---
build:
  dir: build
  imports:
  - github.com/your_id/your_swing
  targets:
  - name: swing-amd64-linux
    os: linux
    arch: amd64
  - name: swing-amd64-darwin
    os: darwin
    arch: amd64
```

运行 `bbgo run` 命令，bbgo 将编译一个导入您策略的包装二进制文件：

```sh
dotenv -f .env.local -- bbgo run --config config/bbgo.yaml
```

或者您可以通过以下方式构建自己的包装二进制文件：

```shell
bbgo build --config config/bbgo.yaml
```

另请参见：

- <https://github.com/narumiruna/bbgo-template>
- <https://github.com/narumiruna/bbgo-marketcap>
- <https://github.com/austin362667/shadow>
- <https://github.com/jnlin/bbgo-strategy-infinite-grid>
- <https://github.com/yubing744/trading-gpt>

## 命令用法

### 向特定交易所会话提交订单

```shell
bbgo submit-order --session=okex --symbol=OKBUSDT --side=buy --price=10.0 --quantity=1
```

### 列出特定交易所会话的未平仓订单

```sh
bbgo list-orders open --session=okex --symbol=OKBUSDT
bbgo list-orders open --session=max --symbol=MAXUSDT
bbgo list-orders open --session=binance --symbol=BNBUSDT
```

### 取消未平仓订单

```shell
# 对于 okex，订单 ID 和交易对都是必需的
bbgo cancel-order --session=okex --order-id=318223238325248000 --symbol=OKBUSDT

# 对于 max，您只需提供订单 ID
bbgo cancel-order --session=max --order-id=1234566
```

### 调试用户数据流

```shell
bbgo userdatastream --session okex
bbgo userdatastream --session max
bbgo userdatastream --session binance
```

## 动态注入

为了最小化策略代码，bbgo 支持动态依赖注入。

在执行您的策略之前，如果 bbgo 找到使用 bbgo 组件的嵌入字段，它会将组件注入到您的策略对象中。例如：

```go
type Strategy struct {
  Symbol string `json:"symbol"
  Market types.Market
}
```

支持的组件（目前仅限单交易所策略）：

- `*bbgo.ExchangeSession`
- `bbgo.OrderExecutor`

如果您的策略中有 `Symbol string` 字段，您的策略将被检测为基于交易对的策略，那么以下类型可以自动注入：

- `types.Market`

## 策略执行阶段

1. 从配置文件加载配置。
2. 分配并初始化交易所会话。
3. 将交易所会话添加到环境（数据层）。
4. 使用给定的环境初始化交易者对象（逻辑层）。
5. 交易者初始化环境并启动交易所连接。
6. 按顺序调用 strategy.Run() 方法。

## 交易所 API 示例

请查看示例目录：[examples](examples)

初始化 MAX API：

```go
key := os.Getenv("MAX_API_KEY")
secret := os.Getenv("MAX_API_SECRET")

maxRest := maxapi.NewRestClient(maxapi.ProductionAPIURL)
maxRest.Auth(key, secret)
```

创建用户数据流以获取订单簿（深度）：

```go
stream := max.NewStream(key, secret)
stream.Subscribe(types.BookChannel, symbol, types.SubscribeOptions{})

streambook := types.NewStreamBook(symbol)
streambook.BindStream(stream)
```

## 部署

- [Helm Chart](./doc/deployment/helm-chart.md)
- 裸机或 VPS

## 开发

- [添加新交易所](./doc/development/adding-new-exchange.md)
- [迁移](./doc/development/migration.md)

### 设置您的本地仓库

1. 从 GitHub 仓库点击 "Fork" 按钮。
2. 将您分叉的仓库克隆到 `$GOPATH/github.com/c9s/bbgo`。
3. 将目录更改为 `$GOPATH/github.com/c9s/bbgo`。
4. 创建分支并开始您的开发。
5. 测试您的更改。
6. 将您的更改推送到您的分叉。
7. 发送拉取请求。

### 测试桌面应用

对于 webview

```sh
make embed && go run -tags web ./cmd/bbgo-webview
```

对于 lorca

```sh
make embed && go run -tags web ./cmd/bbgo-lorca
```

## 常见问题

### 什么是持仓？

- 基础货币和计价货币 <https://www.ig.com/au/glossary-trading-terms/base-currency-definition>
- 如何计算平均成本？ <https://www.janushenderson.com/en-us/investor/planning/calculate-average-cost/>

### 寻找新策略？

您可以就任何主题撰写一篇关于 BBGO 的文章，750-1500 字用于交换，我可以为您实现该策略（取决于复杂性和工作量）。如果您感兴趣，请在 telegram <https://t.me/c123456789s> 或 x/twitter <https://x.com/c9s> 上私信我，我们可以讨论。

### 添加新的加密货币交易所支持？

如果您希望 BBGO 支持当前 BBGO 中未包含的新加密货币交易所，我们可以为您实现。费用是 10 ETH。如果您感兴趣，请在 telegram <https://t.me/c123456789s> 上私信我。

## 社区

- Telegram 群组 <https://t.me/bbgo_intl>
- Telegram 群组（台湾）<https://t.me/bbgocrypto>
- X/Twitter <https://x.com/bbgotrading>

## 贡献

参见 [贡献](./CONTRIBUTING.md)

### 财务贡献者

[[成为支持者](https://opencollective.com/bbgo#backer)]

<a href="https://opencollective.com/bbgo#backers" target="_blank"><img src="https://opencollective.com/bbgo/tiers/backer.svg?width=890"></a>

## BBGO 代币经济学

为了支持 BBGO 的开发，我们创建了一个奖励池，通过分发 $BBG 代币来支持贡献者。
在 [$BBG 合约页面](contracts/README.md) 和我们的[官方网站](https://bbgo.finance) 查看详细信息

## 支持者

- GitBook

## 许可证

AGPL 许可证

