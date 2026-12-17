# Kubai Icons for NSGo

[![CI](https://github.com/kubai087/kubai-icons/actions/workflows/ci.yml/badge.svg)](https://github.com/kubai087/kubai-icons/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/kubai087/kubai-icons/packages/nsgo/kubai.svg)](https://pkg.go.dev/github.com/kubai087/kubai-icons/packages/nsgo/kubai)

[English](README.md) · 简体中文

[Kubai Icons](https://icons.kubai.design/) 全部三种风格的图标（3,100 多个分层图标、1,450 个线性图标和 814 个双色图标），用于 [NSGo](https://github.com/nsgo-dev/nsgo) 原生界面。悬停时的动效和网页版一致：文件夹打开，信封拆开，日历翻到第二天。图标经 NSGo 由系统绘制，不用 WebView，NSGo 支持的平台都能使用。

生成器和运行时的核心部分与 [Kubai Icons for MyGo](../mygo) 共用，后者由 [@houko](https://github.com/houko) 开发。线性和双色两个包由 [@Peek-A-Booo](https://github.com/Peek-A-Booo)（Ethan）开发，他把本库的动效代码移植到了 Go（[#243](https://github.com/kubai087/kubai-icons/pull/243)）。

## 安装

```sh
go get github.com/kubai087/kubai-icons/packages/nsgo/kubai@latest
```

需要 Go 1.27.5 和 NSGo v0.6.0 或更高版本。模块的版本号与 npm 包一致（标签为 `packages/nsgo/vX.Y.Z`），同一版本对应同一次 Kubai Icons 发布里的图标。

## 用法

每个图标是一个函数，返回共享的 `*kubai.Icon`。`View` 返回一个节点，显示图标，鼠标悬停时播放动效：

```go
import (
	"github.com/kubai087/kubai-icons/packages/nsgo/kubai"
	"github.com/nsgo-dev/nsgo/core"
)

func sidebarRow(cx *core.Scope) core.Node {
	return core.View{Class: "flex-row items-center gap-2", Children: []core.Node{
		kubai.Folder().View(kubai.Options{Size: 24}),
		core.Text{Content: "Documents"},
	}}
}
```

函数名是图标 id 的驼峰写法：`folder-plus` 是 `FolderPlus`，`wifi-off` 是 `WifiOff`。每个基础图标后面跟着它带角标的组合版（`FolderCheck`、`BellX`），有斜杠版的还带一个 `-off` 版。

### Options

| 字段 | 作用 |
|---|---|
| `Size` | 图标画布的边长，单位为点，默认 24。投影会略超出这个范围，但不占布局空间。 |
| `Color`、`ColorFunc` | 主色，图标的所有颜色都由它推导，默认 `kubai.DefaultColor`（#5393FF）。`ColorFunc` 变化时图标随之更新，适合跟随主题。 |
| `Variant` | `kubai.Color`，或清透风格 `kubai.Soft`。 |
| `BadgeColor`、`SemanticBadge` | 角标圆盘的颜色，或使用各角标自带的语义色：加是绿色，删是红色。 |
| `Hovered` | 一个函数，动效按它的值播放，相当于悬停，让父元素来驱动，比如鼠标所在的按钮。 |
| `Still` | 不响应鼠标。 |
| `Active` | 一个函数，给出点击切换类图标（`Icon.Tap()`，比如书签）的选中状态。 |
| `NoShadow` | 不画投影。 |
| `Label` | 给辅助技术的名称；不设置时视为装饰元素。 |
| `TestID` | 图标视图在 `nsgotest` 里的名称。 |

动效按屏幕刷新逐帧推进；系统要求减少动态效果时，直接跳到结束状态。画布、菜单图标、托盘图标这类地方，用 `Icon.SVG(options, hovered)` 取静止状态或悬停结束状态的 `*core.SVG`（不含投影）。

没用到的图标不会进入可执行文件。一个基础图标和它的组合版共用一块压缩数据，第一次显示其中任意一个时才解码。`all` 包按名称列出全部图标，适合图库和选择器；导入它会保留所有图标。

## 线性和双色图标

`line` 和 `duotone` 两个包分别提供 1,450 个线性图标和 814 个双色图标，用法与 `kubai` 相同：每个图标是一个与网站上同名的函数，`View` 在悬停时播放动效。

```go
import (
    "github.com/kubai087/kubai-icons/packages/nsgo/duotone"
    "github.com/kubai087/kubai-icons/packages/nsgo/line"
)

outline := line.Camera().View(line.Options{Size: 24})
filled := line.Camera().View(line.Options{Size: 24, Variant: line.Fill})
tinted := line.Camera().View(line.Options{Size: 24, Variant: line.SolidTint, StrokeWidth: 1.5})
twoTone := duotone.Camera().View(duotone.Options{Size: 24})
```

线性图标提供与网页版相同的四种变体，用 `Variant` 选择：`line.Outline`（默认）、`line.LineDuo`、`line.Fill` 和 `line.SolidTint`；`StrokeWidth` 设置描边宽度，大于 0 的任意值都可以，默认 2。`Color` 设置线性图标的描边颜色（默认黑色）或双色图标的主色（默认 #5A76F2）；浅色默认按网页版的方式由它调出，也可以用 `Light`（双色图标的主体、线性双色图标的浅色部分）和 `FillColor`（面性填充图标的填色区域）指定。`BadgeColor` 设置角标颜色，默认与 `Color` 相同；`SemanticBadge: true` 让线性图标的角标使用各自含义的颜色：加是绿色，删是红色。`Still: true` 关闭悬停动效，`SVG(options, false)` 返回静止状态的图标。双色图标保持悬停姿态，直到指针离开；线性动效播放一次，循环动效在指针停留时重复。

## 图库

```sh
go run github.com/kubai087/kubai-icons/packages/nsgo/examples/gallery@latest
```

可以选分类、主色和清透风格，鼠标悬停播放动效。它的测试在真实平台上运行时（`nsgo test -target macos ./examples/gallery`）会保存每一步的截图。

## 实现原理

[生成器](../go/generate.mjs) 用 [Movo v0.2.2](https://github.com/SoaringLabs/movo/releases/tag/v0.2.2) 将 Layered 图标编译为可按需链接的 Go 动画程序，并按图标家族压缩图层布局。每个视图单独管理播放状态，悬停中断后从上一帧继续。静态 SVG 与动画使用相同的程序。

线性和双色两个包由 [`packages/go/flat.mjs`](../go/flat.mjs) 用另一种方式生成：保存每个图标的图形和本库定义的动效，运行时用移植到 Go 的动效代码（[`packages/go/flat`](../go/flat)）计算每一帧，所以弹簧、循环和依次开始的部件都与网页版一致。测试会在多个时间点把它们的姿态与本库自己的结果比较。

## 与网页版的差异

NSGo 的 SVG 渲染器不支持遮罩和滤镜，因此：

- 分层图标里用到的遮罩（描边只保留外侧一半，以及角标周围的空隙）由生成器转换成裁剪路径（[`packages/go/masks.mjs`](../go/masks.mjs)）。逐像素对比，带遮罩的姿态都完全一致，只有 UFO 的光束在末端直接截止，不再渐隐。
- 线性和双色图标里的镂空（例如一条描边从另一条上方穿过时留出的空隙）改用 [`cut.go`](../go/flat/cut.go) 每帧计算的裁剪路径，在任何背景上都会露出图标后面的内容。镂空渐显或渐隐时最多分三级透明度，所以少数图标在运动过程中与网页版略有差别。
- 分层图标由一叠视图绘制：本库中投下阴影的每个部件各占一个视图，带 drop-shadow 滤镜，偏移、模糊和不透明度与本库一致；这些部件之间的其余部件各成一个视图（[`packages/go/layers.mjs`](../go/layers.mjs)）。因此每个部件的阴影会落在它下面的部件上，与网页版一致。
- 图形顶边那道很淡的内高光是一条按形状裁切的白色细条（[`packages/go/highlight.mjs`](../go/highlight.mjs)），边缘是硬的，本库的高光边缘是渐隐的。

图标里的文字保留为文字，由系统的文字引擎绘制。

## 重新生成

在仓库根目录运行：

```sh
node packages/go/generate.mjs --target nsgo
(cd packages/nsgo && go test ./...)
```

修改图标的 PR 不需要提交生成文件：CI 会重新生成并测试，每次发布的版本 PR 会提交它们。

## 许可

图标和代码都采用 MIT 协议（[LICENSE](LICENSE)）。生成器和共用的运行时来自 yldm-tech 的 Kubai Icons for MyGo，同样采用 MIT 协议。
