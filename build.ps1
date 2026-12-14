param([switch]$Test, [switch]$Prepare, [string]$OutputName='Prism.exe')
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:CGO_ENABLED='1'
$env:GOARCH='amd64'
go mod download
if ($LASTEXITCODE) {throw 'go mod download failed'}
$lib = go list -m -f '{{.Dir}}' github.com/gen2brain/raylib-go/raylib
New-Item -ItemType Directory -Force '.work/include' | Out-Null
foreach ($item in 'miniaudio.h','dr_wav.h','dr_flac.h','dr_mp3.h','stb_vorbis.c','stb_image_resize2.h') {
    Copy-Item -LiteralPath "$lib/external/$item" -Destination '.work/include/' -Force
}
if (Test-Path tools/prism.rc) {
    windres -I tools -i tools/prism.rc -O coff -o src/resource_windows_amd64.syso
    if ($LASTEXITCODE) {throw 'windres failed'}
}
if ($Prepare) {return}
if ($Test) {
    if (Get-Command ffmpeg -ErrorAction SilentlyContinue) {
        New-Item -ItemType Directory -Path .work/samples -Force | Out-Null
        foreach ($ext in 'ogg','flac','wav','mp3') {
            ffmpeg -loglevel error -y -f lavfi -i 'sine=frequency=320:duration=2.4' ".work/samples/测试 $ext.$ext"
            if ($LASTEXITCODE) {throw 'Fixture generation failed'}
        }
    }
    go test -count=1 -v ./src
    if ($LASTEXITCODE) {throw 'Tests failed'}
}
# cgo 的构建标识会随源码路径变化，发布文件保留 Git 提交信息。
go build -trimpath -ldflags '-s -w -buildid= -H=windowsgui -extldflags=-static' -o $OutputName ./src
if ($LASTEXITCODE) {throw 'Build failed'}
Get-Item -LiteralPath $OutputName | Select-Object FullName,Length
