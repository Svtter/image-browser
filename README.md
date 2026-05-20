# Image Browser

本地图像浏览器，基于 Go + 嵌入式 HTML 构建。

解决 Windows 资源管理器 (Explorer) 在图片较多时显示缩略图又卡又慢的问题。

## 功能

- 自动扫描当前目录及子文件夹中的图片
- 缩略图网格浏览，支持调节缩略图大小
- 文件夹侧边栏 + 面包屑导航
- Lightbox 全屏查看（缩放、旋转、键盘切换）
- 按名称搜索，按名称/大小/时间排序
- 拖拽添加图片
- 删除图片（带确认对话框）
- 路径穿越保护

## 使用

**方式一：直接下载 Release**

下载对应平台的可执行文件，放入图片目录，双击运行即可。

**方式二：自行编译**

```bash
git clone https://github.com/Svtter/image-browser.git
cd image-browser
go build -o image-browser .
```

将编译产物复制到任意图片目录，双击运行。程序会自动在随机端口启动 HTTP 服务并打开浏览器。

## 支持格式

JPG, PNG, GIF, WebP, BMP, SVG, AVIF, JFIF, TIFF, ICO

## 技术栈

- Go (HTTP 服务器, `embed` 嵌入前端)
- 原生 HTML/CSS/JS (无框架依赖)
