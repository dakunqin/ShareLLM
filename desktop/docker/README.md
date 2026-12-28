从 GitHub 源码构建时，请先在 desktop 目录运行以下命令生成网关，再进入 docker 目录。需要 Go 1.27。

~~~sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o docker/sharellm-server-linux-amd64 ./server
cd docker
~~~
# ShareLLM 网关部署（Linux x86-64）

安装 Docker Engine 和 Compose 插件。解压后进入 docker 目录。仅首次初始化时执行以下两种方案之一。

- 公网新域名：先把域名指向服务器，确保 TCP 80、443 空闲且可访问。执行 sh init.sh llm.example.com（换成真实域名，不带 https://）。脚本在 .env 中指定两个 Compose 文件，Caddy 自动申请证书。首次需要拉取 Caddy 镜像。
- 仅本机或已有宿主机反向代理：执行 sh init.sh。默认仅绑定 127.0.0.1:8080。已有代理转发到该地址，保留 Authorization、支持 /ws/node WebSocket 升级、关闭 SSE 缓冲并将读取超时设为 300 秒。若端口占用，在 .env 增加 SHARELLM_PORT=18080 并同步修改代理目标。

启动及检查：

    docker compose up -d --build
    docker compose ps
    docker compose logs --tail=50
    curl -i http://127.0.0.1:8080/v1/models

未携带密钥返回 401 是正常的。公网还需用 https://你的域名/v1/models 检查 HTTPS。仅在私人终端查看 .env 中的 SHARELLM_NODE_TOKEN。不要分享 .env 或把节点令牌交给调用者。

Windows 客户端先启动 Ollama，选择模型及独立网关。地址填 https://你的域名，不带 /v1，令牌填上述值。仅当桌面端与网关在同一台机器时可用 http://127.0.0.1:8080。开始分享，发送测试消息。调用者使用界面生成的 Base URL、模型名和 API Key。

停止用 docker compose down。重新启动用 docker compose up -d。保留 .env 和证书卷。更新时替换二进制并重新执行 docker compose up -d --build。运行网关无需 Ollama 或 GPU。
