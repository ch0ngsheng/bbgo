# Helm Chart

## 要求

- redis（可选，如果您需要持久化）
- docker 镜像（您可以使用 docker hub 中的镜像或自己构建一个）

## 安装

如果您需要 redis：

```sh
helm repo add bitnami https://charts.bitnami.com/bitnami
helm install redis bitnami/redis
```

要获取动态生成的 redis 密码，您可以使用以下命令：

```sh
export REDIS_PASSWORD=$(kubectl get secret --namespace bbgo redis -o jsonpath="{.data.redis-password}" | base64 --decode)
```

在本地准备您的 docker 镜像（您也可以使用 docker hub 中的 docker 镜像）：

```sh
make docker DOCKER_TAG=1.16.0
```

docker 标签版本号来自文件 [Chart.yaml](charts/bbgo/Chart.yaml)

选择您的实例名称：

```sh
export INSTANCE=grid
```

准备您的密钥：

```sh
kubectl create secret generic bbgo-$INSTANCE --from-env-file .env.local
```

配置您的配置文件，图表默认读取 config/bbgo.yaml 来创建 configmap：

```sh
cp config/grid.yaml bbgo-$INSTANCE.yaml
vim bbgo-$INSTANCE.yaml
```

准备您的 configmap：

```sh
kubectl create configmap bbgo-$INSTANCE --from-file=bbgo.yaml=bbgo-$INSTANCE.yaml
```

使用首选的发布名称安装图表，发布名称映射到我们刚刚创建的密钥，即 `bbgo-grid`：

```sh
helm install bbgo-$INSTANCE ./charts/bbgo
```

默认情况下，helm 图表使用发布名称的 configmap 和 dotenv 密钥，
如果您有一个不名为 `bbgo-$INSTANCE` 的现有 configmap，您可以通过 
`existingConfigmap` 选项指定 configmap：

```sh
helm install --set existingConfigmap=bbgo-$INSTANCE bbgo-$INSTANCE ./charts/bbgo
```

要使用最新版本：

```sh
helm install --set existingConfigmap=bbgo-$INSTANCE --set image.tag=latest bbgo-$INSTANCE ./charts/bbgo
```

或者，如果您有自定义 values.yaml 来覆盖默认值：

```sh
helm install --values deploy/my-bbgo-values.yaml bbgo-$INSTANCE ./charts/bbgo
```

要升级：

```sh
helm upgrade bbgo-$INSTANCE ./charts/bbgo
helm upgrade --set image.tag=1.15.2 bbgo-$INSTANCE ./charts/bbgo
```

## 删除已安装的图表

```sh
helm delete bbgo-$INSTANCE
```

