<div align="center">

# ✨ MiqroNote

**A beautiful, local-first Notion clone built with modern technologies.**

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Vue.js](https://img.shields.io/badge/Vue.js-4FC08D?style=for-the-badge&logo=vuedotjs&logoColor=white)
![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?style=for-the-badge&logo=typescript&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-003B57?style=for-the-badge&logo=sqlite&logoColor=white)

[Features](#-features) • [Tech Learning](#-tech-learning) • [Getting Started](#-getting-started) • [Building](#-building)

English | **[简体中文](README_CN.md)**

</div>

---

## 📚 About This Project

> **This is a learning and practice project.**

MiqroNote was created to explore and learn different technology combinations in a real-world application scenario. The goal is to understand how Go, Vue 3, TipTap, and SQLite work together in a desktop application using Wails.

**Author:** Shadow Li  
**Email:** shadow.li981@gmail.com

---

## 🎓 Tech Learning

This project covers a wide range of technologies and concepts. Here's a breakdown of what you can learn:

| Technology | What You'll Learn | Difficulty |
|------------|-------------------|:----------:|
| **Wails v2** | Building desktop apps with Go + Web frontend | ⭐⭐⭐ |
| **Vue 3 Composition API** | Reactive state, composables, `<script setup>` syntax | ⭐⭐ |
| **TypeScript** | Type-safe frontend development | ⭐⭐ |
| **TipTap / ProseMirror** | Custom rich text editors, extensions, commands | ⭐⭐⭐⭐ |
| **Pinia** | Centralized state management for Vue | ⭐⭐ |
| **GORM + SQLite** | ORM-based data persistence in Go | ⭐⭐ |
| **CSS Variables & Theming** | Dark mode, design systems, glassmorphism | ⭐⭐ |
| **Drag & Drop (vuedraggable)** | Sortable lists and Kanban boards | ⭐⭐ |
| **NSIS Installer** | Packaging Windows desktop applications | ⭐ |

---

## 🌟 Features

### ✍️ Rich Text Editor
- Block-based editing powered by TipTap
- Slash commands (`/heading`, `/todo`, `/code`, `/image`)
- Text alignment: Left, center, right, justify
- Code blocks with syntax highlighting

### 📊 Database Views
- **Table View**: Spreadsheet-like data management
- **Kanban Board**: Drag-and-drop task organization
- **Gallery View**: Visual card-based layout

### 📦 Templates & Export
- Save pages as templates for quick reuse
- Markdown export with full formatting support
- Import Markdown files directly

### 🎨 Modern UI/UX
- Interstellar Blue theme with deep dark mode
- Glassmorphism sidebar with backdrop blur
- Settings panel for appearance customization

### 🔒 Privacy First
- 100% local storage - Your data never leaves your device
- SQLite database for reliable persistence
- No cloud dependencies - Works offline

---

## 🚀 Getting Started

### Prerequisites

- [Go](https://golang.org/dl/) 1.21+
- [Node.js](https://nodejs.org/) 18+
- [Wails CLI](https://wails.io/docs/gettingstarted/installation)

### Installation

```bash
# Clone the repository
git clone https://github.com/[your-username]/miqronote.git
cd miqronote

# Install frontend dependencies
cd frontend && npm install && cd ..

# Run in development mode
wails dev
```

---

## 📦 Building

### Production Build

```bash
wails build
```

Output: `build/bin/miqronote.exe`

### Windows Installer

```bash
# Requires NSIS (https://nsis.sourceforge.io)
wails build -nsis
```

Output: `build/bin/miqronote-amd64-installer.exe`

---

## 🏗️ Project Structure

```
miqronote/
├── app.go              # Go backend (Wails bindings)
├── models/             # Database models
├── frontend/
│   ├── src/
│   │   ├── components/ # Vue components
│   │   ├── stores/     # Pinia state
│   │   └── App.vue     # Root component
│   └── wailsjs/        # Auto-generated bindings
└── wails.json          # Wails configuration
```

---

## 📄 License

MIT License - Feel free to use this project for learning!

---

<div align="center">

Made with ❤️ by **Shadow Li**

*A learning project exploring Go, Vue, and desktop development*

</div>
