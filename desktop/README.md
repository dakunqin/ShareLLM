# ShareLLM Go 版

在项目根目录执行 npm ci 安装构建依赖。使用 Go 1.27，在 Windows PowerShell 7 运行 ./desktop/build.ps1 构建 Windows 客户端和服务端。前端源码位于 app.js、style.css 和 ui/index.html。ui/app.js 和 ui/style.css 是内嵌的构建产物。

在 desktop 目录运行 go test ./core 验证模拟链路，go vet . ./core ./server 静态检查。设置 TEST_OLLAMA 为本地 Ollama 根地址后可用 lfm3-omni:latest 做真实测试。TEST_GATEWAY 指向独立的测试网关时需要将该隔离网关的节点令牌设为 token。Windows 客户端加 --smoke-test 可验证 Vue 挂载和 Go 绑定后自动退出。

Linux 服务端交叉编译命令（PowerShell）：

~~~powershell
$env:GOOS='linux'
$env:GOARCH='amd64'
go build -ldflags="-s -w" -o release/sharellm-server-linux-amd64 ./server
~~~

[使用说明](USAGE.md)
