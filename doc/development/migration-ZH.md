# 迁移

### 添加新迁移

1. 项目使用 rockerhopper 进行数据库迁移。
   https://github.com/c9s/rockhopper


2. 创建迁移文件


您可以使用工具脚本生成迁移文件：

```
bash utils/generate-new-migration.sh add_pnl_column
```

或者，您可以分别生成迁移文件：

```sh
rockhopper --config rockhopper_sqlite.yaml create --type sql add_pnl_column
rockhopper --config rockhopper_mysql.yaml create --type sql add_pnl_column
```


确保编辑 sqlite3 和 mysql 迁移文件。（[示例](.../../migrations/mysql/20210531234123_add_kline_taker_buy_columns.sql)）

要测试驱动程序，您必须更新 rockhopper_mysql.yaml 文件以连接您的数据库，
然后执行：

```sh
rockhopper --config rockhopper_sqlite.yaml up
rockhopper --config rockhopper_mysql.yaml up
```

然后运行以下命令将迁移文件编译为 go 文件：

```shell
make migrations
```

或

```shell
rockhopper compile --config rockhopper_mysql.yaml --output pkg/migrations/mysql
rockhopper compile --config rockhopper_sqlite.yaml --output pkg/migrations/sqlite3
git add -v pkg/migrations && git commit -m "compile and update migration package" pkg/migrations || true
```


如果您想覆盖 YAML 配置文件中定义的 DSN 和 Driver，可以在 dotenv 文件中添加一些环境变量，如下所示：

```shell
ROCKHOPPER_DRIVER=mysql
ROCKHOPPER_DIALECT=mysql
ROCKHOPPER_DSN="root:123123@unix(/opt/local/var/run/mysql57/mysqld.sock)/bbgo"
```

然后，运行：

```shell
dotenv -f .env.local -- rockhopper --config rockhopper_mysql.yaml up
```

