## 打印/修改策略字段

以下实用函数在 `elliottwave` 和 `drift` 策略中常用。您可以参考它们在 `pkg/strategy` 中的实现以获取更多详细信息。

为了处理策略字段的输出或修改，BBGO 提供了一个实用工具，简化了参数序列化，类似于 JSON 字段的编组方式。此实用工具采用类似 JSON 的标签语法，并带有用于特定行为的附加标签。

例如：

```go
type Strategy struct {
    // Debug 字段将序列化为 JSON，键为 "debug"。
    Debug bool `json:"debug"`
}
```

此实用工具位于 `github.com/c9s/bbgo/pkg/dynamic`，样式配置可以在 `github.com/c9s/bbgo/pkg/style` 中找到。

要输出配置，请使用 `dynamic.PrintConfig`，它只序列化可以编组为 JSON 的字段：

```go
import (
    "io"
    "github.com/c9s/bbgo/pkg/dynamic"
    "github.com/c9s/bbgo/pkg/interact"
    "github.com/jedib0t/go-pretty/v6/table"
)

func (s *Strategy) Print(f io.Writer, pretty bool, withColor ...bool) {
    var tableStyle *table.Style
    if pretty {
        tableStyle = style.NewDefaultTableStyle()
    }
    dynamic.PrintConfig(s, f, tableStyle, len(withColor) > 0 && withColor[0], dynamic.DefaultWhiteList()...)
}
```

我们现在可以注册一个命令，允许用户与策略交互：

```go
import (
    "bytes"
    "github.com/c9s/bbgo/pkg/bbgo"
    "github.com/c9s/bbgo/pkg/interact"
)

...
bbgo.RegisterCommand("/config", "Show latest config", func(reply interact.Reply) {
    var buffer bytes.Buffer
    s.Print(&buffer, false)
    reply.Message(buffer.String())
})
```

要转储所有策略字段，您可以使用 `dynamic.ParamDump`。如果某些字段应该被排除，只需在字段定义中添加 `ignore: "true"` 标签。

要使字段可修改，请使用 `modifiable: "true"` 标签并调用 `bbgo.RegisterModifier(s)` 以启用编辑。这将自动向策略添加 `/modify` 命令。

