# PicoDroid

**The ultra-lightweight Android driver agent that runs anywhere.**

<p align="center">
  <img src="https://img.shields.io/badge/binary-~8MB-brightgreen" alt="Binary Size">
  <img src="https://img.shields.io/badge/RAM-~12MB-orange" alt="Memory Usage">
  <img src="https://img.shields.io/badge/built_with-Go-00ADD8?logo=go" alt="Go">
  <img src="https://img.shields.io/badge/license-MIT-yellow" alt="License">
</p>

---

Love the idea of open-source AI agents like [OpenClaw](https://github.com/openclaw/openclaw) or [DroidClaw](https://github.com/unitedbyai/droidclaw) but tired of the bloat? **PicoDroid** gives you the same power — persistent memory, tool calling, recursive skills, and Telegram integration — in a single **~8MB binary** that boots in milliseconds.

**No Python. No Node. No 500MB container.** Just one Go binary and a .env file. 

PicoDroid is engineered for speed and efficiency, making it the perfect companion for a cheap $5 VPS, a Raspberry Pi, or even a local terminal. It's not just a script, it's a high-performance system driver.

## ⚡ Why PicoDroid?

| Feature | PicoDroid | Typical Agents (Python/TS) |
|---|---|---|
| **Binary Size** | **~8MB** (Single file) | 300MB - 1GB+ (Env + Deps) |
| **Cold Start** | **Instant** | 5-30 Seconds |
| **RAM Usage** | **~12MB** | 200MB - 1GB+ |
| **Runtime** | **None** (Native) | Python, Node, pip, npm... |

## 🚀 Features

- **Natural Language Control**: "Open WhatsApp and send message to Mom."
- **Telegram Gateway**: Chat with your agent via Telegram.
- **Smart Auth**: Whitelist specific Telegram users or IDs.
- **Remote Control**: Works seamlessly over ADB (USB or TCP/IP).
- **Lightweight**: ~14MB binary, minimal dependencies.

## 📦 Installation

```bash
# Clone & Install
git clone https://github.com/Oxthoree/picodroid
cd picodroid

# Copy example .env
cp .env.example .env

# Run installer
./install.sh
```

## 🛠️ Configuration

Edit `.env`:

```env
# LLM Configuration
LLM_PROVIDER=openai           # openai, anthropic, groq, ollama
LLM_API_KEY=sk-...           # Your API Key
LLM_MODEL=gpt-4-turbo         # Model name
LLM_BASE_URL=                 # Optional: custom endpoint

# Remote Device
ADB_REMOTE_ADDR=192.168.1.5:5555

# Telegram Gateway (Optional)
TELEGRAM_BOT_TOKEN=123456:ABC...
TELEGRAM_ALLOWED_USERS=username1,12345678  # Whitelist users or IDs


```

## 🎮 Usage

### 1. CLI Mode
Run a single task directly from any directory:
```bash
picodroid "Launch X and post: PicoDroid is the ultimate lightweight Android agent! 🚀"
```

### 2. Telegram Gateway Mode
Start the Telegram bot to control your device from anywhere:
```bash
picodroid --gateway
```
*Send commands to your bot like: "Check my notifications"*

### 3. Pairing Mode (Wireless Debugging)
If your device is not connected, use the pairing wizard:
```bash
picodroid --pair
```

### 4. Stabilize Connection
After connecting via Wireless Debugging, switch to a persistent port (5555) so the IP/Port doesn't change:
```bash
picodroid --stabilize
```

## 🧠 Skills
PicoDroid has built-in skills to handle complex tasks:
- **WhatsApp**: Find contacts, send messages.
- **Information**: Ask ChatGPT/Gemini for info before acting.
- **Navigation**: Tap, Swipe, Type, Home, Back.

## 🏗️ Project Structure
- `cmd/picodroid`: Main entry point.
- `pkg/agent`: Core decision engine (brain).
- `pkg/adb`: Android Debug Bridge wrapper.
- `pkg/skills`: Dynamic skill loader.
- `pkg/memory`: Fast file-based memory system.

## 📄 License
MIT — use it however you want.
