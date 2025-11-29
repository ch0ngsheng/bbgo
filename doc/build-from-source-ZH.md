# 从源码构建

## 安装 Go SDK

前往 Go 官方网站下载 Go SDK <https://go.dev/dl/>。

安装示例：

```shell
wget https://go.dev/dl/go1.17.4.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.17.4.linux-amd64.tar.gz
```

然后编辑您的 ~/.profile 或 ~/.bashrc，在末尾添加以下行：

```shell
export PATH=$PATH:/usr/local/go/bin
```

要使更改生效，您需要重新登录，或运行：

```shell
source $HOME/.profile
```

确保您的 `go` 已成功安装：

```shell
go version
```

## 安装 go-sqlite

如果您需要使用 go-sqlite，您需要先启用 CGO：

```
CGO_ENABLED=1 go get github.com/mattn/go-sqlite3
```

## 安装

### 通过 go install 安装 bbgo

安装 bbgo：

```sh
go install -x github.com/c9s/bbgo/cmd/bbgo@main
```

您的二进制文件将安装到默认的 GOPATH `~/go/bin`。
您可以通过在 `~/.zshrc` 或 `~/.bashrc` 中添加以下代码将 bin 路径添加到您的 PATH 环境变量：

```shell
export PATH=~/go/bin:$PATH
```

然后，检查版本，应该是 `1.x-dev`：

```shell
bbgo version
```

如果不是，尝试运行 `ls -lh ~/go/bin/bbgo` 查看二进制文件是否已安装。
如果它已经存在，这意味着您的 PATH 配置错误。

如果您希望在其他地方安装 go 相关的二进制文件，可以将 GOPATH 设置为其他位置，例如：

```shell
export GOPATH=~/mygo
```

然后您的 bbgo 将安装在 `~/mygo/bin/bbgo`。

### 通过 git clone 安装

由于默认的 GOPATH 位于 `~/go`，您可以将 bbgo 仓库克隆到文件夹 `~/go/src/github.com/c9s/bbgo`：

```shell
mkdir -p ~/go/src/github.com/c9s
git clone git@github.com:c9s/bbgo.git ~/go/src/github.com/c9s/bbgo
cd ~/go/src/github.com/c9s/bbgo
```

下载 go 模块：

```shell
go mod download
```

然后您应该能够使用 `go run` 运行 bbgo

```shell
go run ./cmd/bbgo run
```

您也可以使用 makefile 构建 bbgo：

```shell
cd apps/frontend && yarn install
make bbgo
```

如果您不需要 Web 界面，可以构建 bbgo 的精简版本：

```shell
make bbgo-slim
```

## 在 Alpine 容器中构建

启动一个带有 alpine 镜像的 docker 容器：

```shell
docker run -it --rm alpine
```

运行以下命令安装依赖项：

```shell
apk add git go gcc libc-dev sqlite
export CGO_ENABLED=1
go get github.com/mattn/go-sqlite3
go install github.com/c9s/bbgo/cmd/bbgo@latest
```

您安装的 bbgo 二进制文件将位于：

```
/root/go/bin/bbgo version
```

您可以使用上述说明编写自己的 Dockerfile。

