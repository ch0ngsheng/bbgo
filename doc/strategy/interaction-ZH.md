# 交互

在您的策略中，您可以通过命令注册您的消息交互。


```
package mymaker

import (
    "github.com/c9s/bbgo/pkg/bbgo"
)

func init() {
    bbgo.RegisterInteraction(&MyInteraction{})
}

type MyInteraction struct {}

func (m *MyInteraction) Commands(interact bbgo.Interact) {
    interact.Command("closePosition", func(w bbgo.InteractWriter, symbol string, percentage float64) {
    
    })
}


type Strategy struct {}
```


交互引擎从 Telegram 或 Slack 等消息软件程序中解析命令。
然后将参数传递给策略中定义的命令处理程序。

