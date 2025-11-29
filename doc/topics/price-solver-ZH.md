# 使用价格求解器

价格求解器是一种根据其他市场的价格计算市场价格的工具。当您
想要计算交易所上不直接可用的市场价格时，它很有用。

## 简单价格求解器

简单价格求解器是一种根据其他市场的价格计算市场价格的价格求解器。

您可以向结构体添加一个字段来存储价格求解器：

	priceSolver    *pricesolver.SimplePriceSolver

要使用简单价格求解器，您需要创建 `SimplePriceSolver` 的实例并将
源市场的市场数据流绑定到它。

	s.priceSolver = pricesolver.NewSimplePriceResolver(sourceMarkets)
	s.priceSolver.BindStream(s.sourceSession.MarketDataStream)

要更新目标市场的价格，您可以调用价格求解器的 `UpdatePrice` 方法。
    
    s.priceSolver.Update(symbol, price)

