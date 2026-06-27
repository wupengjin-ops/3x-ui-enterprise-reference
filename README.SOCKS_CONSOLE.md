# SOCKS5 企业控制台集成说明

本包已经把 `socks-control-console` 合并进 `3x-ui-enterprise`，不是单独插件目录。

## 已完成合并内容

- 后端服务：`service/socks_console/manager.go`
- 控制器：`web/controller/socks_console.go`
- 面板页面：`web/controller/socks_console.html`
- 路由注册：`web/web.go`

## 访问地址

登录 3x-ui 后访问：

```text
/panel/socks
```

如果你使用隐藏面板反代，例如：

```text
https://你的域名/secure-panel/
```

则对应访问：

```text
https://你的域名/secure-panel/panel/socks
```

## 功能

- SOCKS5 节点增删改
- TCP 状态检测
- 在线/离线/延迟显示
- email -> SOCKS outbound tag 映射
- 导出 Xray outbounds 与 routing rules 片段
- 配置持久化到 `/etc/x-ui/socks_console.json`

## 编译

```bash
go build -o x-ui
```

Docker 方式：

```bash
docker compose up -d --build
```
