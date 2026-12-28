# ShareLLM 0.1 · Go 私密分享版

## 首次打开

Windows x64 需要 WebView2 运行时和已启动的 Ollama（127.0.0.1:11434）。客户端已内嵌界面，不需要安装 Go 或 Node.js。请先在 Ollama 中准备一个能正常回答问题的本地模型。

1. 打开 ShareLLM.exe。若模型列表为空，启动 Ollama 后点刷新。
2. 选一个模型，保留“仅本机”，点击“开始分享”。状态变为“分享中”后，在下方发送测试消息。首次加载模型可能需要等待。
3. 停止后可改选“局域网”，选择与朋友同网段的网卡。仅在可信专用网络允许入站 TCP 17891。HTTP 明文传输，请勿把该端口直接映射到公网。
4. 把接口地址（含 /v1）、模型名称和 API Key 发给可信的使用者。对方填入支持自定义 Base URL 的 OpenAI 兼容客户端。每次开始都会创建新密钥。停止分享或关闭窗口即断开节点，重新连接网关时保持当前分享的密钥。

## 独立网关

本机演示可以双击 ShareLLM-Server.exe，保持控制台打开，复制 Temporary node token 后的令牌。客户端选“独立网关”，填写 http://127.0.0.1:8080 和令牌。按 Ctrl+C 停止服务。节点令牌仅给节点管理员，调用者只需要 API Key。

公网部署示例使用 Linux x86-64 和 Caddy。将 sharellm-server-linux-amd64 上传到服务器，以普通用户运行以下命令。首次生成的令牌需妥善保存，重启后使用同一个 SHARELLM_NODE_TOKEN 环境变量。

~~~sh
chmod +x sharellm-server-linux-amd64
export SHARELLM_NODE_TOKEN="$(./sharellm-server-linux-amd64 -generate-token)"
./sharellm-server-linux-amd64
~~~

服务默认只监听 127.0.0.1:8080。可用 -listen 调整。域名解析到该服务器，HTTPS 反向代理配置示例如下，将 share.example.com 替换为自己的域名。

~~~caddy
share.example.com {
    reverse_proxy 127.0.0.1:8080 {
        flush_interval -1
    }
}
~~~

客户端选择独立网关，填 https://share.example.com 和节点令牌。网关可读取对话，请仅连接可信服务。网关无需安装 Ollama。分享者机器需要保持在线。公网环境应限制访问频率和来源，避免记录授权头与正文。

## 接口

将下列变量换成客户端显示的值。在 PowerShell 中执行。

~~~powershell
$base = 'http://127.0.0.1:17891/v1'
$headers = @{Authorization='Bearer 替换为分享密钥'}
Invoke-RestMethod "$base/models" -Headers $headers
$body = @{ model='lfm3-omni:latest'; messages=@(@{role='user';content='你好'}); stream=$false } | ConvertTo-Json -Depth 5
Invoke-RestMethod "$base/chat/completions" -Method Post -Headers $headers -ContentType 'application/json; charset=utf-8' -Body ([Text.Encoding]::UTF8.GetBytes($body))
~~~

支持 GET /v1/models 和 POST /v1/chat/completions。stream 为 true 时返回 SSE。每个客户端一次分享一个模型，最多两个并发请求，正文不超过 1 MiB，响应空闲超时 180 秒。401 表示密钥失效或节点离线，429 表示忙，502 时检查本地模型和内存。每 5 秒心跳，连接中断后每 3 秒重试。

当前仅验证文本对话。未实现账户、积分、公共调度、多媒体生成、托盘和自动更新。Go 二进制协议与旧版 Node.js 原型不互通。
