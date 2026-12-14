# Prism 黑胶播放器

在木架上挑一张唱片，往上一提，黑胶就会滑出封套，落上转盘。Prism 是一款 Windows 本地音乐播放器，整个程序约 5 MiB，双击就能听。

**[下载 Prism.exe](https://github.com/Jieice/Prism/releases/latest/download/Prism.exe)**　·　[下载 14.5 秒实机演示](https://github.com/Jieice/Prism/releases/download/v2.1.0/Prism.mp4)　·　[版本说明与校验值](https://github.com/Jieice/Prism/releases/latest)

![在唱片架上切换封套，上提黑胶进入全屏唱机](docs/preview.webp)

## 放上第一张唱片

1. 在 Windows x64 上打开 `Prism.exe`。程序会读取系统的“音乐”文件夹，也可以把自己的音乐目录拖进窗口。
2. 点击封套选歌，点击中央的黑胶开始播放。横向拖动或滚动鼠标滚轮可以换唱片。唱标和环境光会跟着封面变色。
3. 按住中央封套向上提，松开后进入全屏唱机。按 `Esc` 回到木架。

支持 FLAC、MP3、WAV 和 OGG Vorbis 的单声道与双声道文件。程序需要 OpenGL 3.3，运行时离线，不写曲库、缓存或偏好文件。下次打开会重新扫描，调音恢复原声。

<details>
<summary>展开查看唱片架、沉浸模式和调音台截图</summary>

![唱片架](docs/rack.jpg)
![唱机与同步歌词](docs/turntable.jpg)
![六段调音台](docs/equalizer.jpg)

</details>

演示中的唱片封面、歌词和器乐配乐为展示制作，程序不附带音乐。视频配乐为后期合入，调音效果请在播放器内试听。

## 沉浸模式

按住中央封套往上提再松开，唱片就会离开纸套落到唱机上。也可以点击沉浸，或按 `F` 或 `F11` 进入全屏。唱臂随进度向内移动。点击唱片可以暂停或继续，点击歌词可以跳转。播放时静置 3 秒，控制区和指针会渐隐，移动鼠标即可恢复。按 `Esc` 关闭当前面板，再按一次可退出全屏。

## 调音

点击右下角的调音，或按 `E` 打开六段均衡器。启动时默认为原声。可选暖声、人声、低音、通透四种预设。上下拖动旋钮或滚动鼠标可调整 60 Hz、160 Hz、400 Hz、1 kHz、3 kHz 和 10 kHz，每段可增减 6 dB。曲线显示六段滤波器叠加的频率响应，自动预留的音量余量在下方单独显示。采样率过低时，会跳过接近或超过奈奎斯特频率的频段。

选择原声可保留当前旋钮位置，重新打开右上角开关即可对比听感。点击重置清空调整。启用时根据滤波曲线自动预留余量，听起来可能会稍轻。调音只影响本播放器的输出，退出后会恢复默认设置。

## 运行

播放器只读取音乐和歌词。除了直接拖放，还能用“添加音乐”选择歌曲。按 `F5` 可以重新扫描系统音乐文件夹，补充新加入的曲目。

| 操作 | 快捷键 |
| --- | --- |
| 播放或暂停 | 空格 |
| 上一首或下一首 | `←` 或 `→` |
| 快退或快进 5 秒 | `Shift` 加 `←` 或 `→` |
| 音量和静音 | `↑`、`↓`、`M` |
| 导入、歌词、列表 | `Ctrl+O`、`L`、`Q` |
| 沉浸模式、调音台 | `F` 或 `F11`、`E` |

自动识别音乐内嵌的专辑封面、同名 JPG 或 PNG 图片，读取 FLAC、MP3 常见标签和同名 LRC 歌词。比如把 `落日来信.flac`、`落日来信.jpg` 和 `落日来信.lrc` 放在一起就能看到封面及同步歌词。支持 24 位 FLAC，界面会显示文件位深和采样率。波形根据原始音频样本在后台生成。

图标、着色器与音频解码器已编入 EXE，字体使用 Windows 自带字体。播放音乐无需另装 Go、FFmpeg 或第三方 DLL。

## 项目结构

- `main.go`、`player.go` 负责窗口启动及曲库和播放状态。
- `render.go`、`rack.go`、`focus.go`、`rack.fs`、`jewel.fs`、`stage.fs` 实现木架、纸封套、黑胶转盘、唱臂与舞台光效。
- `equalizer.go` 计算滤波参数和余量，`panel.fs` 绘制旋钮和金属面板，`audio.c` 在音频回调中处理双声道信号，切换时交叉淡化 20 毫秒。
- `audio.c` 使用内嵌的 FLAC、MP3、WAV 与 Vorbis 解码器，使用 Windows Unicode 文件路径。
- `library.go`、`ui.go` 分别负责音乐标签、封面、LRC 和界面操作。
- `tools/NOTICE.txt` 收录了播放器所用开源组件的版权和许可声明。

## 从源码重新构建

安装 Go 1.26.4 或更新版本、MinGW-w64 GCC 和 GNU windres 后，在项目根目录用 PowerShell 运行 `./build.ps1` 即可构建。如需同时运行测试，请使用以下命令。

```powershell
./build.ps1 -Test
```

首次编译需要网络下载 Go 开源依赖。正常的 EXE 运行不需要网络。默认交付物为 `Prism.exe`。项目的测试音乐和验证截图保存在 `.work`。测试会静音打开系统音乐目录内支持的歌曲。如已安装 FFmpeg，还会生成四种格式的短测试音。设置 `$env:PRISM_TEST_SCENE='1'` 可运行隐藏窗口的交互测试，该测试使用至少三首带封面的本地歌曲和前述测试音。

录制操作演示需要 FFmpeg。准备至少三首带封面的歌曲，第一首超过 80 秒。用 `PRISM_DEMO_DIR` 指定独立目录可避免录入私人曲库。省略该选项时会读取系统音乐文件夹。以下命令会在隐藏窗口中生成静音视频 `.work/Prism.mp4`。

```powershell
$env:PRISM_DEMO_DIR = './.work/demo-music'
$env:PRISM_DEMO = '1'
go test -count=1 -run '^TestDemo$' .
```

## 第三方组件

本播放器依赖的 dhowden/tag、raylib、GLFW、Go、miniaudio、dr_flac、dr_mp3、dr_wav 和 stb_vorbis 的许可声明见 `tools/NOTICE.txt` 及依赖源码。
