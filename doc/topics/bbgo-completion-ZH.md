# bbgo 自动补全


## 用法

```shell
(base) ➜  bbgo git:(main) ✗  bbgo completion -h

./build/bbgo/bbgo completion -h    
为指定 shell 生成 bbgo 的自动补全脚本。
有关如何使用生成的脚本的详细信息，请参阅每个子命令的帮助。

用法:
  bbgo completion [command]

可用命令:
  bash        为 bash 生成自动补全脚本
  fish        为 fish 生成自动补全脚本
  powershell  为 powershell 生成自动补全脚本
  zsh         为 zsh 生成自动补全脚本

```

## shell 配置

```shell
(base) ➜  bbgo git:(main) ✗ ./build/bbgo/bbgo completion zsh -h


为 zsh shell 生成自动补全脚本。

如果您的环境中尚未启用 shell 补全，您需要
启用它。您可以执行以下操作一次：

        echo "autoload -U compinit; compinit" >> ~/.zshrc

要在当前 shell 会话中加载补全：

        source <(bbgo completion zsh); compdef _bbgo bbgo

要为每个新会话加载补全，执行一次：

#### Linux:

        bbgo completion zsh > "${fpath[1]}/_bbgo"

#### macOS:

        bbgo completion zsh > $(brew --prefix)/share/zsh/site-functions/_bbgo

您需要启动新的 shell 才能使此设置生效。

```

## 演示效果
使用 `tab` 键调出自动补全提示

```shell
(base) ➜  bbgo git:(main) ✗ ./build/bbgo/bbgo account -
--binance-api-key              -- binance api key                                                                                                                                                                                                
--binance-api-secret           -- binance api secret                                                                                                                                                                                             
--config                       -- config file                                                                                                                                                                                                    
--cpu-profile                  -- cpu profile                                                                                                                                                                                                    
--debug                        -- debug mode                                                                                                                                                                                                     
--dotenv                       -- the dotenv file you want to load                                                                                                                                                                               
--ftx-api-key                  -- ftx api key                                                                                                                                                                                                    
--ftx-api-secret               -- ftx api secret                                                                                                                                                                                                 
--ftx-subaccount               -- subaccount name. Specify it if the crede
```

