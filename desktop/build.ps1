$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
if(Test-Path go/bin/go.exe){$env:PATH="$PWD\go\bin;$env:PATH";$env:GOPATH="$PWD\deps";$env:GOCACHE="$PWD\cache"}
function Invoke-BuildStep {param($Exe)
 & $Exe @args
 if($LASTEXITCODE){throw "Failed: $Exe"}
}
Invoke-BuildStep ../node_modules/.bin/tailwindcss.cmd -i style.css -o ui/style.css --minify
Invoke-BuildStep ../node_modules/.bin/esbuild.cmd app.js --bundle --minify --outfile=ui/app.js
Invoke-BuildStep go test ./core
Invoke-BuildStep go build -tags production -ldflags "-H windowsgui -s -w" -o release/ShareLLM.exe .
Invoke-BuildStep go build -ldflags "-s -w" -o release/ShareLLM-Server.exe ./server
