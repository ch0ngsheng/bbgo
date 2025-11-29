## 设置 Systemd

如果您想将 bbgo 二进制文件部署到 Linux 系统，可以使用 systemd 启动您的守护进程。

为此，将服务文件添加到目录 `/etc/systemd/system/bbgo.service`，内容如下：

```shell
[Unit]
After=network-online.target
Wants=network-online.target

[Install]
WantedBy=multi-user.target

[Service]
WorkingDirectory=/home/bbgo
# KillMode=process
ExecStart=/home/bbgo/bbgo run
User=bbgo
Restart=always
RestartSec=60
```

然后，要加载服务文件，您需要运行：

```shell
systemctl daemon-reload
```

然后您可以通过运行 enable 和 start 来启动您的服务：

```shell
systemctl enable bbgo.service
systemctl start bbgo.service
```

要停止您的服务，您可以运行：

```shell
systemctl stop bbgo.service
```

