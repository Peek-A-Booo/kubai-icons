<p align="center"><img src="assets/logo.png" width="128" alt="" /></p>

# Kubai Icons for MyGo

[![CI](https://github.com/kubai087/kubai-icons/actions/workflows/ci.yml/badge.svg)](https://github.com/kubai087/kubai-icons/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/kubai087/kubai-icons/packages/mygo/kubai.svg)](https://pkg.go.dev/github.com/kubai087/kubai-icons/packages/mygo/kubai)

[English](README.md) · 简体中文

把 [Kubai Icons](https://icons.kubai.design/) 全部三种风格的图标（3,100 多个分层图标、1,450 个线性图标和 814 个双色图标）带到 [MyGo](https://github.com/egoist/mygo) 原生 UI，悬停时和网页版一样动起来：文件夹打开，信封拆开，日历翻到第二天。全部由 MyGo 自己绘制，不用 WebView。

![MyGo 绘制的图标在播放悬停动画](assets/motion.gif)

由 [@houko](https://github.com/houko)（小莫）开发，原仓库是 [yldm-tech/mygo-kubai-icons](https://github.com/yldm-tech/mygo-kubai-icons)，是图标的第一个 Go 移植，现已并入 Kubai Icons 主仓库，和 [Kubai Icons for NSGo](../nsgo) 放在一起。见[致谢](#致谢)。

## 安装

```sh
go get github.com/kubai087/kubai-icons/packages/mygo/kubai@latest
```

需要 Go 1.27.3 和 MyGo v0.8.3 或更高版本，与 MyGo 本身的要求一致。模块的版本号与 npm 包一致（标签为 `packages/mygo/vX.Y.Z`），同一版本对应同一次 Kubai Icons 发布里的图标；再次 `go get` 这个模块的 `@latest` 即可升级。

## 用法

每个图标是一个函数，返回共享的 `*kubai.Icon`。`View` 把它显示出来，指针悬停时播放动画：

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/kubai"
)

func sidebar(c *ui.Context) {
	ui.Row(c).Gap(8).Children(func() {
		kubai.Folder().View(c, kubai.Options{Size: 24})
		ui.Text(c, "Documents")
	})
}
```

函数名是上游 id 的驼峰写法：`folder-plus` 是 `FolderPlus`，`wifi-off` 是 `WifiOff`。每个基础图标后面跟着它带角标的组合版（`FolderCheck`、`BellX`），上游有的还带一个加斜杠的 `-off` 版。

### Options

| 字段 | 作用 |
|---|---|
| `Size` | 图标画布的边长，单位 DIP，默认 24。阴影会略超出这个范围。 |
| `Color` | 主色，图标的所有颜色都由它推导，默认 `kubai.DefaultColor`（#5393FF）。 |
| `Variant` | `kubai.Color`，或清透风格 `kubai.Soft`。 |
| `BadgeColor`、`SemanticBadge` | 角标圆盘的颜色，或使用各角标自带的语义色：加是绿色，删是红色。 |
| `Hovered` | 按悬停状态播放动画，让父元素来驱动：`Options{Hovered: row.Hovered()}`。 |
| `Still` | 不响应指针。 |
| `Active` | 点击切换类图标（`Icon.Tap()`，比如书签）的已选中状态。 |
| `NoShadow` | 不画投影。 |
| `Label` | 给辅助技术的名称；不设置时视为装饰元素。 |

动画遵循 MyGo 的「减少动态效果」设置。

菜单图标、托盘图标这类只接受 SVG、不接受元素的地方，用 `Icon.SVG(options, hovered)` 取静止状态或悬停结束状态的 `*ui.SVG`（不含投影）。

### 二进制体积

没用到的图标不会进入可执行文件。一个基础图标和它的组合版共用一块压缩数据，中位数 1.2 KB，最大不到 16 KB，第一次显示其中任意一个时才解码。`all` 包按名称列出全部图标，适合图库和选择器；导入它会保留所有图标，实测让测试程序增大了 3.3 MB。

## 线性和双色图标

`line` 和 `duotone` 两个包分别提供 1,450 个线性图标和 814 个双色图标，用法与 `kubai` 相同：每个图标是一个与网站上同名的函数，`View` 在悬停时播放动效。

```go
import (
    "github.com/kubai087/kubai-icons/packages/mygo/duotone"
    "github.com/kubai087/kubai-icons/packages/mygo/line"
)

outline := line.Camera().View(c, line.Options{Size: 24})
filled := line.Camera().View(c, line.Options{Size: 24, Variant: line.Fill})
tinted := line.Camera().View(c, line.Options{Size: 24, Variant: line.SolidTint, StrokeWidth: 1.5})
twoTone := duotone.Camera().View(c, duotone.Options{Size: 24})
```

线性图标提供与网页版相同的四种变体，用 `Variant` 选择：`line.Outline`（默认）、`line.LineDuo`、`line.Fill` 和 `line.SolidTint`；`StrokeWidth` 设置描边宽度，大于 0 的任意值都可以，默认 2。`Color` 设置线性图标的描边颜色（默认黑色）或双色图标的主色（默认 #5A76F2）；浅色默认按网页版的方式由它调出，也可以用 `Light`（双色图标的主体、线性双色图标的浅色部分）和 `FillColor`（面性填充图标的填色区域）指定。`BadgeColor` 设置角标颜色，默认与 `Color` 相同；`SemanticBadge: true` 让线性图标的角标使用各自含义的颜色：加是绿色，删是红色。`Still: true` 关闭悬停动效，`SVG(options, false)` 返回静止状态的图标。双色图标保持悬停姿态，直到指针离开；线性动效播放一次，循环动效在指针停留时重复。

## 图库

在本机运行原生版图库示例：

```sh
go run github.com/kubai087/kubai-icons/packages/mygo/examples/gallery@latest
```

默认只显示基础图标，带角标和斜杠的版本在各自的详情里；搜索时包含全部版本，关掉开关可以在网格里显示全部。可以按分类浏览、按名称搜索（也支持中文名，见 `all.Entry.Zh`），选主色、清透风格和尺寸，悬停播放动画。可见的图标还会依次自动播放；用点击、轻点或方向键选中图标时也会播放一次。点击图标可以看自动循环演示的大图、按当前设置生成的 Go 代码，以及它带角标和斜杠的各个版本。界面跟随系统或浏览器语言显示中文或英文；系统要求减少动态效果时，图库不会自动播放。它也能编译到浏览器（`GOOS=js GOARCH=wasm`），在浏览器里支持直达链接：`?icon=folder-plus` 打开某个图标，`?q=文件夹` 带上搜索词，另有 `?soft`、`?size=48`，`?all` 显示全部版本。

![图库示例](assets/gallery.png)

## 实现原理

[生成器](../go/generate.mjs) 用 [Movo v0.2.2](https://github.com/SoaringLabs/movo/releases/tag/v0.2.2) 将 Layered 图标编译为可按需链接的 Go 动画程序，并按图标家族压缩图层布局。每个视图单独管理播放状态，悬停中断后从上一帧继续。静态 SVG 与动画使用相同的程序。

标记里没有滤镜，因为 MyGo 不画滤镜。上游投下阴影的每个部件各自成为一层（[`packages/go/layers.mjs`](../go/layers.mjs)），本包把一个姿态的各层依次画进同一张位图，这些层下面先画出各自的阴影，按上游的偏移和不透明度模糊。这样部件的阴影会落在先画的部件上，与网页版一致，满屏的图标每个仍只占一张纹理。图形顶边的内高光用遮罩裁成形状的白色细条绘制（[`packages/go/highlight.mjs`](../go/highlight.mjs)）。

播放时，`View` 使用 MyGo 的 `Motion` 时长和缓动曲线，通过 `Painter.AnimationFrame` 请求重绘。绘制预算用尽时，视图保留上一张位图并在下一帧重试。

线性和双色两个包由 [`packages/go/flat.mjs`](../go/flat.mjs) 用另一种方式生成：保存每个图标的图形和本库定义的动效，运行时用移植到 Go 的动效代码（[`packages/go/flat`](../go/flat)）计算每一帧，所以弹簧、循环和依次开始的部件都与网页版一致。测试会在多个时间点把它们的姿态与本库自己的结果比较。

## 与上游的差异

MyGo 的 SVG 渲染器不画滤镜，也不画文字，因此：

- 图形顶边那道很淡的内高光是一条硬边的白色细条，上游的高光边缘是渐隐的。
- 几十个图标（如 `calendar`、`languages`、`quiz`、`ruby-text` 及其组合版）里的文字，转换成了 Go Bold 字体的字形轮廓，和上游使用的系统字体略有不同；中文字「文」和「字」是按相同笔画粗细手绘的。
- 键盘焦点不会自动触发动画；需要从获得焦点的控件传入 `Hovered`。

想对比两者，可以运行 `internal/compare/compare.sh`：它用上游代码经 `rsvg-convert` 渲染图标，再用本移植经 MyGo 渲染，左右并排输出。

## 目录结构

| 路径 | 内容 |
|---|---|
| `kubai/` | 用户导入的包：运行时（`kubai.go`、`shadow.go`，以及从 [`packages/go/shared`](../go/shared) 复制来的 `movo_gen.go`、`data_gen.go` 和 `color_gen.go`，NSGo 包也使用这部分）和生成的图标（`icons_gen.go`）。 |
| `all/` | 按名称列出全部分层图标，供图库和选择器使用。 |
| `line/`、`duotone/` | 线性和双色图标（`icons_gen.go`）。 |
| `internal/motiondata/` | 生成的分层图标动效程序。 |
| `internal/flat/` | 它们的运行时，从 [`packages/go/flat`](../go/flat) 复制而来，旁边是 MyGo 的视图代码（`view.go`）。 |
| `examples/gallery/` | 原生图库示例。 |
| `gen/glyphs/` | 生成字形表 [`packages/go/glyphs.json`](../go/glyphs.json)。 |
| `internal/compare/` | 把本移植和上游并排渲染对比的脚本，以及生成动画 GIF 的脚本。 |
| `internal/brand/` | 用本包绘制 logo 和社交预览图，输出到 `assets/`：`go run ./internal/brand`。 |
| `licenses/` | 图标和 Go 字体的许可证。 |

## 重新生成

在仓库根目录运行：

```sh
node packages/go/generate.mjs --target mygo
(cd packages/mygo && go test ./...)
```

图标数据从本仓库里的图标生成。修改图标的 PR 不需要提交生成文件：CI 会重新生成并测试，每次发布的版本 PR 会提交它们。`go run ./gen/glyphs > ../go/glyphs.json` 重建字形表；图标用到了字形表里没有的字符时，生成器会报错。

## 发布

本包和 npm 包一起发布：每次发布时，仓库的发布流程会按 npm 的版本号打上 `packages/mygo/vX.Y.Z` 标签，Go 模块只需要这个标签。

## 许可

本模块代码采用 MIT 协议（[LICENSE](LICENSE)）。图标来自 Kubai Icons，由 Kubai087 及 Kubai Icons 贡献者以 MIT 协议发布（[licenses/kubai-icons.txt](licenses/kubai-icons.txt)）。字形轮廓来自 Bigelow & Holmes 设计的 Go 字体（[licenses/go-fonts.txt](licenses/go-fonts.txt)）。

## 致谢

Kubai Icons for MyGo 由 [@houko](https://github.com/houko)（小莫，[@suzukaze_haduki](https://x.com/suzukaze_haduki)）开发：用本库自己的代码沿动效逐个关键帧渲染图标的生成器、运行时、投影、字形表和图库都出自他手。并入之前的提交历史保留在本仓库里。可以在 GitHub 上[赞助 houko](https://github.com/sponsors/houko)。

线性和双色两个包由 [@Peek-A-Booo](https://github.com/Peek-A-Booo)（Ethan）开发，他把本库的动效代码移植到了 Go（[#243](https://github.com/kubai087/kubai-icons/pull/243)）。

## 友情链接

- [Kubai Icons](https://icons.kubai.design/)：原版图标，支持 React、Vue 和 SVG。
- [MyGo](https://mygo.run/)：用 Go 写桌面应用，可以用原生 UI，也可以用网页前端。
- [Awesome MyGo](https://awesomemygo.dev/)：收录用 MyGo 开发的应用、UI 组件、插件和文档。
- [AI Logo](https://ailogo.yldm.ai/)：AI 和各类服务的品牌图标，支持 React、Go 和 CDN。
