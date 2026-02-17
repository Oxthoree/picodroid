#!/bin/bash
set -e

# PicoDroid (Go Edition) Persistent Installer
# Usage: ./install.sh

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
CYAN='\033[0;36m'
BOLD='\033[1m'
RESET='\033[0m'

info() { printf "${CYAN}>${RESET} %s\n" "$1"; }
success() { printf "${GREEN}>${RESET} %s\n" "$1"; }
warn() { printf "${YELLOW}>${RESET} %s\n" "$1"; }
error() { printf "${RED}error:${RESET} %s\n" "$1"; exit 1; }

printf "\n${CYAN}PicoDroid${RESET} (Go Edition) System Installer\n\n"

# 1. PATH Setup Function
update_path() {
    local NEW_PATH="$1"
    if [[ ":$PATH:" != *":$NEW_PATH:"* ]]; then
        info "Adding $NEW_PATH to PATH..."
        export PATH="$PATH:$NEW_PATH"
        
        # Make it persistent
        local SHELL_CONFIG=""
        if [[ "$SHELL" == *"zsh"* ]]; then SHELL_CONFIG="$HOME/.zshrc"
        else SHELL_CONFIG="$HOME/.bashrc"; fi
        
        if ! grep -q "$NEW_PATH" "$SHELL_CONFIG" 2>/dev/null; then
            echo "export PATH=\"\$PATH:$NEW_PATH\"" >> "$SHELL_CONFIG"
            success "Added to $SHELL_CONFIG. Please restart your terminal later."
        fi
    fi
}

# 2. Go Installation
install_go() {
    if [[ -f "/usr/local/go/bin/go" ]]; then
        info "Found Go in /usr/local/go/bin. Ensuring symlink..."
        sudo ln -sf /usr/local/go/bin/go /usr/local/bin/go
        update_path "/usr/local/go/bin"
        return
    fi

    info "Go not found. Installing to /usr/local/go..."
    OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
    ARCH="$(uname -m)"
    if [[ "$ARCH" == "x86_64" ]]; then ARCH="amd64"
    elif [[ "$ARCH" == "aarch64" ]]; then ARCH="arm64"; fi
    
    GO_TAR="go1.21.0.$OS-$ARCH.tar.gz"
    URL="https://go.dev/dl/$GO_TAR"
    
    info "Downloading Go..."
    curl -L "$URL" -o "/tmp/$GO_TAR"
    
    sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf "/tmp/$GO_TAR"
    rm "/tmp/$GO_TAR"
    
    # Create symlink for immediate availability
    sudo ln -sf /usr/local/go/bin/go /usr/local/bin/go
    
    update_path "/usr/local/go/bin"
}

if ! command -v go &> /dev/null; then
    install_go
else
    success "Go is already installed: $(go version)"
fi

# 3. ADB Installation
check_adb() {
    if ! command -v adb &> /dev/null; then
        if [[ -f "/usr/local/bin/adb" ]]; then
             update_path "/usr/local/bin"
             return
        fi
        
        warn "ADB not found. Installing to /usr/local/bin..."
        SDK_URL="https://dl.google.com/android/repository/platform-tools-latest-linux.zip"
        if [[ "$(uname -s)" == "Darwin" ]]; then
            SDK_URL="https://dl.google.com/android/repository/platform-tools-latest-darwin.zip"
        fi

        curl -L "$SDK_URL" -o "/tmp/platform-tools.zip"
        unzip -q "/tmp/platform-tools.zip" -d "/tmp/"
        
        sudo cp /tmp/platform-tools/adb /usr/local/bin/adb
        sudo cp /tmp/platform-tools/fastboot /usr/local/bin/fastboot
        sudo chmod +x /usr/local/bin/adb /usr/local/bin/fastboot
        rm -rf /tmp/platform-tools /tmp/platform-tools.zip
        success "ADB Installed to /usr/local/bin."
    else
        success "ADB is already installed."
    fi
}
check_adb

# 4. Build & System Install
info "Building PicoDroid..."
go mod tidy
go build -o picodroid cmd/picodroid/main.go

info "Installing PicoDroid to /usr/local/bin..."
sudo cp ./picodroid /usr/local/bin/picodroid
sudo chmod +x /usr/local/bin/picodroid

success "PicoDroid installed successfully!"

# 5. Config Setup
if [[ ! -f .env ]]; then
    if [[ -f .env.example ]]; then cp .env.example .env
    else
        cat <<EOF > .env
LLM_PROVIDER=openai
OPENAI_API_KEY=
EOF
    fi
    warn "ACTION REQUIRED: Edit $(pwd)/.env to set API keys!"
fi

printf "\n${GREEN}Installation Complete!${RESET}\n"
printf "You can now run ${BOLD}picodroid${RESET} from any directory.\n\n"
printf "Commands:\n"
printf "  ${BOLD}picodroid \"your goal\"${RESET}\n"
printf "  ${BOLD}picodroid --gateway${RESET}    (Telegram mode)\n"
printf "  ${BOLD}picodroid --pair${RESET}       (Pair via Wi-Fi)\n\n"
