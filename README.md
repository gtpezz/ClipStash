# ClipStash 📋

![Go](https://shields.io)
![Wails](https://shields.io)
![React](https://shields.io)

*[Русская версия](README.ru.md)*

A lightweight, fast desktop clipboard history manager built with **Go**, **Wails v3**, and **React**.

ClipStash runs silently in your system tray, captures copied text snippets in the background, and lets you quickly search, pin, and restore them to your clipboard with a single click or global shortcut.

---

## ✨ Features

- **Background Clipboard Monitoring:** Automatically captures copied text and bumps duplicate entries to the top of the list instead of cluttering history.
- **Pin Important Snippets:** Keep frequently used commands, links, or templates pinned at the top so they never get evicted when the history limit is reached.
- **Instant Search:** Real-time, case-insensitive filtering across your saved snippets.
- **Incognito Mode (Pause):** Temporarily pause clipboard tracking from the UI or system tray menu when copying passwords or sensitive data.
- **Quick Access UX:** Summon the frameless window from anywhere via the `Alt + V` global shortcut, with automatic hiding on focus loss.
- **Local Persistence:** Automatically saves and restores clipboard history via a local JSON file in the user's OS config directory (`os.UserConfigDir()`).

---

## 🛠 Tech Stack

- **Backend:** Go, [Wails v3](https://wails.io) (Services, Events, System Tray, Global Shortcuts, Application Lifecycle)
- **Frontend:** React, Vite, CSS3

---

## 🚀 Getting Started

### Prerequisites
- [Go](https://go.dev) (1.21+)
- [Node.js](https://nodejs.org) (18+)
- [Wails v3 CLI](https://wails.io):
  ```bash
  go install ://github.com
  ```

### Development Mode (with Hot Reload)
```bash
wails3 dev
```

### Production Build
```bash
wails3 build
```
The compiled binary will be generated in the `bin/` (or `build/bin/`) directory.

---

## 🏗 Project Architecture

- `main.go` — Application entry point, frameless window configuration, system tray setup, global shortcuts, and event listeners.
- `backend/models/` — Core data structures (`ClipItem`).
- `backend/services/` — Decoupled business logic utilizing Wails v3 service lifecycle hooks (`ServiceStartup` / `ServiceShutdown`):
  - `ClipboardService` — Background worker polling system clipboard changes and preventing self-copy loops.
  - `StorageService` — Thread-safe in-memory store (`sync.RWMutex`), search/pin filtering, and JSON disk persistence.
- `frontend/` — React user interface.

# ClipStash 📋

![Go](https://shields.io)
![Wails](https://shields.io)
![React](https://shields.io)

*[English version](README.md)*

Лёгкий и быстрый менеджер истории буфера обмена для десктопа, написанный на **Go**, **Wails v3** и **React**.

Приложение работает в фоновом режиме в системном трее, автоматически сохраняет скопированные текстовые фрагменты и позволяет мгновенно находить, закреплять и возвращать их в буфер обмена по клику или горячей клавише.

---

## ✨ Возможности

- **Автоматический перехват:** Фоновое отслеживание буфера обмена с умным «всплытием» дубликатов наверх списка.
- **Закрепление сниппетов (Pin):** Важные шаблоны, команды и ссылки можно закрепить — они всегда остаются сверху и не удаляются при переполнении лимита.
- **Мгновенный поиск:** Фильтрация истории в реальном времени без учёта регистра.
- **Режим инкогнито (Пауза):** Быстрая приостановка записи (из интерфейса или меню трея) при работе с паролями и чувствительными данными.
- **Быстрый доступ:** Вызов окна без рамок из любого места по глобальной горячей клавише `Alt + V`, автоскрытие при потере фокуса.
- **Локальное хранение:** История автоматически сохраняется и восстанавливается из JSON-файла в системной директории конфигурации пользователя (`os.UserConfigDir()`).

---

## 🛠 Технологический стек

- **Backend:** Go, [Wails v3](https://wails.io) (Services, Events, System Tray, Global Shortcuts, Application Lifecycle)
- **Frontend:** React, Vite, CSS3

---

## 🚀 Запуск и сборка

### Требования
- [Go](https://go.dev) (1.21+)
- [Node.js](https://nodejs.org) (18+)
- [Wails v3 CLI](https://wails.io):
  ```bash
  go install ://github.com
  ```

### Режим разработки (с Hot Reload)
```bash
wails3 dev
```

### Сборка готового приложения
```bash
wails3 build
```
Собранный исполняемый файл появится в директории `bin/` (или `build/bin/`).

---

## 🏗 Архитектура проекта

- `main.go` — точка входа, настройка безрамочного окна, системного трея, глобальных шорткатов и подписка на события.
- `backend/models/` — модели данных (`ClipItem`).
- `backend/services/` — бизнес-логика, разделённая на два сервиса с управлением жизненным циклом (`ServiceStartup` / `ServiceShutdown`):
  - `ClipboardService` — фоновый воркер чтения буфера обмена и защита от дублирования при вставке.
  - `StorageService` — потокобезопасное хранилище в памяти (`sync.RWMutex`), фильтрация и персистентность в JSON.
- `frontend/` — пользовательский интерфейс на React.
