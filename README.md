# CSV Viewer

<img src="logo.png" width="128" alt="CSV Viewer">

CSV 文件查看编辑工具，基于 Wails + Vue 3 构建。

## 功能

- 多文件标签页
- 编码自动检测（UTF-8/GBK）
- 分隔符自动检测
- 编辑模式 + Ctrl+S 保存
- 列排序、列过滤
- 首行标题切换

## 构建

```bash
# 安装 Wails
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 开发
wails dev

# 构建
wails build
# 或
build.bat
```

## 使用

1. 打开文件：点击「打开 CSV 文件」
2. 编辑：点击「切换编辑」→ 双击单元格 → Ctrl+S 保存
3. 排序/过滤：开启对应开关后点击表头

## 快捷键

| 快捷键 | 功能 |
|--------|------|
| Ctrl+S | 保存 |
| Enter | 确认编辑 |
| Esc | 取消编辑 |
