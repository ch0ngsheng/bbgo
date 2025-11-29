## Dnum：高精度数值实现
----------------------------------------------
`fixedpoint` 的 `dnum` 版本支持最多 16 位小数精度。它比仅支持最多 8 位小数精度的旧版本慢两倍。我们建议策略开发者在 `float64` 中进行算法计算，然后将其转换回 `fixedpoint` 以与交易所交互，以保持速度和会计结果准确性之间的平衡。

要安装 dnum 版本的 bbgo，我们创建了几个脚本用于快速设置：

```sh
# 币安交易所的网格交易策略
bash <(curl -s https://raw.githubusercontent.com/c9s/bbgo/main/scripts/setup-grid-dnum.sh) binance

# max 交易所的网格交易策略
bash <(curl -s https://raw.githubusercontent.com/c9s/bbgo/main/scripts/setup-grid-dnum.sh) max

# 币安交易所的布林带网格交易策略
bash <(curl -s https://raw.githubusercontent.com/c9s/bbgo/main/scripts/setup-bollgrid-dnum.sh) binance

# max 交易所的布林带网格交易策略
bash <(curl -s https://raw.githubusercontent.com/c9s/bbgo/main/scripts/setup-bollgrid-dnum.sh) max
```

如果您已经在某处有配置，您可能只想使用仅下载脚本：
```sh
bash <(curl -s https://raw.githubusercontent.com/c9s/bbgo/main/scripts/download-dnum.sh)
```

预编译的 dnum 二进制文件也可在 [发布页面](https://github.com/c9s/bbgo/releases) 获得。

