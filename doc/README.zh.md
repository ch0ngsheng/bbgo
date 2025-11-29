# BBGO 文档索引
--------------------------

### 通用主题
* [命令](commands/bbgo.md) - BBGO 命令行用法
* [从源码构建](build-from-source.md) - 如何构建 bbgo
* [回测](topics/back-testing.md) - 如何回测策略
* [TWAP](topics/twap.md) - TWAP 订单执行，用于买入/卖出大量订单
* [Dnum 安装](topics/dnum-binary.md) - 高精度版本 bbgo 的安装
* [bbgo 自动补全](topics/bbgo-completion.md) - 方便使用命令行

### 配置
* [设置 Slack 通知](configuration/slack.md)
* [设置 Telegram 通知](configuration/telegram.md) - 设置 Telegram 机器人通知
* [环境变量](configuration/envvars.md)
* [同步交易数据](configuration/sync.md) - 同步私有交易数据

### 部署
* [Helm Chart 部署](deployment/helm-chart.md)
* [设置 Systemd](deployment/systemd.md)

### 策略
* [网格策略](strategy/grid.md) - 网格策略说明
* [交互](strategy/interaction.md) - 策略的交互注册
* [价格提醒](strategy/pricealert.md) - 在价格变化时发送价格提醒通知
* [超级趋势](strategy/supertrend.md) - 超级趋势策略使用超级趋势指标作为趋势，DEMA 指标作为噪声过滤器
* [支撑](strategy/support.md) - 在高成交量支撑位买入的支撑策略

### 开发
* [开发策略](topics/developing-strategy.md) - 开发策略
* [添加新交易所](development/adding-new-exchange.md) - 添加新交易所的检查清单
* [KuCoin 命令行测试工具](development/kucoin-cli.md) - Kucoin 命令行工具
* [SQL 迁移](development/migration.md) - 添加新的 SQL 迁移脚本
* [发布流程](development/release-process.md) - 如何发布新版本

