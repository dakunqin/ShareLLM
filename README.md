# ShareLLM

Share a local Ollama model with people you trust through an OpenAI-compatible API. The Windows desktop app opens an outbound WebSocket connection to a self-hosted Go gateway. The model stays on your computer.

**v0.1 · 私密分享**　[客户端使用指南](desktop/USAGE.md) · [Docker 网关部署](desktop/docker/README.md) · [构建说明](desktop/README.md)

## Quick start

1. Start Ollama on Windows and download a chat model. Build the desktop app with Go 1.27, Node.js and PowerShell 7 using `npm ci` followed by `./desktop/build.ps1`.
2. Open `desktop/release/ShareLLM.exe`. Select a model, choose local mode and start sharing. Send a test message in the app.
3. For remote access, deploy the gateway behind HTTPS. Select the external gateway mode and enter its root URL and node token.
4. Give your guest the displayed Base URL, model name and API key. Keep the node token private. Stop sharing to revoke access.

## API

`GET /v1/models` lists the shared model. `POST /v1/chat/completions` supports streaming via SSE. Use a Bearer API key. Each node accepts two concurrent requests and up to 1 MiB per request.

## Privacy

The gateway and model host can read prompts and responses. Only use trusted gateways and share keys privately. LAN mode uses plain HTTP. The host must remain online.

## 中文简介

ShareLLM 让你把电脑上的 Ollama 模型分享给朋友。选择一个模型，开启分享，将接口地址、模型名和访问密钥交给对方。停止分享后，原密钥失效。使用独立网关时，模型电脑无需开放公网入站端口。

当前版本支持文本对话。公共算力池、积分和视频生成尚未开放。
