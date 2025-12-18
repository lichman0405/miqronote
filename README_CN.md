<div align="center">

# ✨ MiqroNote

**一款美观的、本地优先的 Notion 克隆应用，采用现代技术栈构建。**

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Vue.js](https://img.shields.io/badge/Vue.js-4FC08D?style=for-the-badge&logo=vuedotjs&logoColor=white)
![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?style=for-the-badge&logo=typescript&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-003B57?style=for-the-badge&logo=sqlite&logoColor=white)

[功能特性](#-功能特性) • [技术学习](#-技术学习) • [快速开始](#-快速开始) • [构建打包](#-构建打包)

**[English](README.md)** | 简体中文

</div>

---

## 📚 关于本项目

> **这是一个学习和练习项目。**

MiqroNote 的创建目的是探索和学习不同技术组合在真实应用场景中的运用。主要学习目标是理解 Go、Vue 3、TipTap 和 SQLite 如何在 Wails 桌面应用框架中协同工作。

**作者:** Shadow Li  
**邮箱:** shadow.li981@gmail.com

---

## 🎓 技术学习

本项目涵盖了广泛的技术和概念。以下是你可以学到的内容：

| 技术 | 学习内容 | 难度 |
|------|---------|:----:|
| **Wails v2** | 使用 Go + Web 前端构建桌面应用 | ⭐⭐⭐ |
| **Vue 3 组合式 API** | 响应式状态、组合函数、`<script setup>` 语法 | ⭐⭐ |
| **TypeScript** | 类型安全的前端开发 | ⭐⭐ |
| **TipTap / ProseMirror** | 自定义富文本编辑器、扩展、命令系统 | ⭐⭐⭐⭐ |
| **Pinia** | Vue 的集中式状态管理 | ⭐⭐ |
| **GORM + SQLite** | Go 语言的 ORM 数据持久化 | ⭐⭐ |
| **CSS 变量 & 主题化** | 深色模式、设计系统、毛玻璃效果 | ⭐⭐ |
| **拖拽排序 (vuedraggable)** | 可排序列表和看板视图 | ⭐⭐ |
| **NSIS 安装程序** | Windows 桌面应用打包 | ⭐ |

---

## 🌟 功能特性

### ✍️ 富文本编辑器
- 基于 TipTap 的块状编辑
- 斜杠命令 (`/标题`, `/待办`, `/代码`, `/图片`)
- 文本对齐：左对齐、居中、右对齐、两端对齐
- 带语法高亮的代码块

### 📊 数据库视图
- **表格视图**: 类似电子表格的数据管理
- **看板视图**: 拖拽式任务组织
- **画廊视图**: 可视化卡片布局

### 📦 模板与导出
- 将页面保存为模板以便快速复用
- 支持完整格式的 Markdown 导出
- 直接导入 Markdown 文件

### 🎨 现代化 UI/UX
- 星际蓝主题配深邃暗色模式
- 带背景模糊的毛玻璃侧边栏
- 外观自定义设置面板

### 🔒 隐私优先
- 100% 本地存储 - 数据永远不会离开你的设备
- SQLite 数据库保证可靠持久化
- 无云端依赖 - 离线可用

---

## 🚀 快速开始

### 前置要求

- [Go](https://golang.org/dl/) 1.21+
- [Node.js](https://nodejs.org/) 18+
- [Wails CLI](https://wails.io/docs/gettingstarted/installation)

### 安装步骤

```bash
# 克隆仓库
git clone https://github.com/[your-username]/miqronote.git
cd miqronote

# 安装前端依赖
cd frontend && npm install && cd ..

# 以开发模式运行
wails dev
```

---

## 📦 构建打包

### 生产构建

```bash
wails build
```

输出路径: `build/bin/miqronote.exe`

### Windows 安装程序

```bash
# 需要 NSIS (https://nsis.sourceforge.io)
wails build -nsis
```

输出路径: `build/bin/miqronote-amd64-installer.exe`

---

## 🏗️ 项目结构

```
miqronote/
├── app.go              # Go 后端 (Wails 绑定)
├── models/             # 数据库模型
├── frontend/
│   ├── src/
│   │   ├── components/ # Vue 组件
│   │   ├── stores/     # Pinia 状态
│   │   └── App.vue     # 根组件
│   └── wailsjs/        # 自动生成的绑定
└── wails.json          # Wails 配置
```

---

## 📄 许可证

MIT 许可证 - 欢迎使用本项目进行学习！

---

<div align="center">

由 **Shadow Li** 用 ❤️ 制作

*一个探索 Go、Vue 和桌面开发的学习项目*

</div>
