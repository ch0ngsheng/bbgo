# 策略测试

预构建的小型回测数据 mysql 数据库文件位于 `data/bbgo_test.sql`，其中包含来自币安的 30 天 BTCUSDT K 线数据。

对于 SQLite，它是 `data/bbgo_test.sqlite3`。

您可以在没有网络的环境中使用此文件来测试您的策略。

数据库中小型回测数据集已同步：

- exchange: binance
- symbol: BTCUSDT
- startDate: 2022-06-01
- endDate: 2022-06-30

SQL 文件通过 git-lfs 添加，因此您需要先安装 git-lfs：

```shell
git lfs install
```

## 使用 MySQL 测试

要将 SQL 文件导入到您的 MySQL 数据库，您可以执行：

```shell
mysql -uroot -pYOUR_PASSWORD < data/bbgo_test.sql
```

正确设置您的数据库：

```shell
DB_DRIVER=mysql
DB_DSN=root:123123@tcp(127.0.0.1:3306)/bbgo
```

## 使用 SQLite3 测试

在本地创建您自己的 sqlite3 数据库副本：

```shell
cp -v data/bbgo_test.sqlite3 bbgo_test.sqlite3
```

配置环境变量以使用 SQLite3：

```shell
DB_DRIVER="sqlite3"
DB_DSN="bbgo_test.sqlite3"
```

