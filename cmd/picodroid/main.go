package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"picodroid/pkg/adb"
	"picodroid/pkg/agent"
	"picodroid/pkg/config"
)

var (
	isBusy bool
	mu     sync.Mutex
)

func main() {
	pairMode := flag.Bool("pair", false, "Start interactive pairing wizard")
	stabilizeMode := flag.Bool("stabilize", false, "Switch connection to persistent TCP/IP mode (port 5555)")
	gatewayMode := flag.Bool("gateway", false, "Start Telegram Gateway mode")
	flag.Parse()

	if err := config.Load(); err != nil {
		fmt.Printf("Configuration Error: %v\n", err)
		os.Exit(1)
	}

	if *pairMode {
		runPairingWizard()
		return
	}

	if *stabilizeMode {
		runStabilize()
		return
	}

	if *gatewayMode {
		runGateway()
		return
	}

	if config.AppConfig.ADBRemoteAddr != "" {
		fmt.Printf("Connecting to remote ADB: %s...\n", config.AppConfig.ADBRemoteAddr)
		if err := adb.Connect(config.AppConfig.ADBRemoteAddr); err != nil {
			fmt.Printf("Warning: Remote ADB connect failed: %v\n", err)
		}
	}


	goal := flag.Arg(0)
	if goal == "" {
		fmt.Print("Enter your goal: ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			goal = strings.TrimSpace(scanner.Text())
		}
	}

	if goal == "" {
		fmt.Println("No goal provided. Exiting.")
		return
	}

	if err := agent.RunAgent(goal, func(msg string) {
		fmt.Println(">> " + msg)
	}); err != nil {
		fmt.Printf("Agent Error: %v\n", err)
		os.Exit(1)
	}
}

func runPairingWizard() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("\n=== PicoDroid Wireless Pairing Wizard ===")
	fmt.Println("This will fix 'device offline' issues by pairing via Wi-Fi.")
	fmt.Println("\nStep 1: On your Android phone:")
	fmt.Println("  Go to Developer Options > Wireless Debugging (Turn ON)")
	fmt.Println("  Tap 'Pair device with pairing code'")
	
	fmt.Print("\nStep 2: Enter the IP address and Port shown (e.g., 192.168.1.5:39123): ")
	pairAddr, _ := reader.ReadString('\n')
	pairAddr = strings.TrimSpace(pairAddr)

	fmt.Print("Step 3: Enter the 6-digit Wi-Fi Pairing Code: ")
	code, _ := reader.ReadString('\n')
	code = strings.TrimSpace(code)

	if pairAddr == "" || code == "" {
		fmt.Println("Error: Address and Code are required.")
		return
	}

	fmt.Printf("\nRunning: adb pair %s %s ...\n", pairAddr, code)
	if err := adb.Pair(pairAddr, code); err != nil {
		fmt.Printf("Pairing Failed: %v\n", err)
		fmt.Println("Check if the pairing code expired or the IP changed.")
		return
	}

	fmt.Println("\n✅ Pairing Successful!")
	fmt.Println("\nStep 4: Connect")
	fmt.Println("  Go BACK to the main Wireless Debugging screen.")
	fmt.Println("  Look for 'IP address & Port' (Port might be DIFFERENT now).")
	
	fmt.Print("Enter the IP:PORT for connection: ")
	connectAddr, _ := reader.ReadString('\n')
	connectAddr = strings.TrimSpace(connectAddr)

	if connectAddr != "" {
		if err := adb.Connect(connectAddr); err != nil {
			fmt.Printf("Connect Failed: %v\n", err)
		} else {
			fmt.Println("✅ Connected!")
			fmt.Printf("\nUpdate your .env file with:\nADB_REMOTE_ADDR=%s\n", connectAddr)
		}
	}
}

func runStabilize() {
	currentAddr := config.AppConfig.ADBRemoteAddr
	if currentAddr == "" {
		fmt.Println("Error: No ADB_REMOTE_ADDR in .env. Please connect/pair first.")
		return
	}

	fmt.Printf("Attempting to stabilize connection on %s...\n", currentAddr)
	if err := adb.Connect(currentAddr); err != nil {
		fmt.Printf("Warning: Could not connect to current address: %v\n", err)
	}

	parts := strings.Split(currentAddr, ":")
	if len(parts) != 2 {
		fmt.Println("Error: Invalid address format.")
		return
	}
	ip := parts[0]
	
	fmt.Println("Switching device to persistent TCP/IP mode (port 5555)...")
	if err := adb.SwitchToTCPIP(5555); err != nil {
		fmt.Printf("Failed to switch: %v\n", err)
		fmt.Println("Make sure you are currently connected via Wireless Debugging.")
		return
	}

	fmt.Println("Waiting 3 seconds for adbd restart...")
	time.Sleep(3 * time.Second)

	adb.DisconnectAll()
	
	newAddr := fmt.Sprintf("%s:5555", ip)
	fmt.Printf("Connecting to persistent address: %s...\n", newAddr)
	if err := adb.Connect(newAddr); err != nil {
		fmt.Printf("Failed to connect to %s: %v\n", newAddr, err)
		fmt.Println("Try running './picodroid --stabilize' again or check device.")
		return
	}

	fmt.Println("✅ Connection Stabilized!")
	fmt.Printf("Update your .env file with:\nADB_REMOTE_ADDR=%s\n", newAddr)
}

func runGateway() {
	token := config.AppConfig.TelegramBotToken
	if token == "" {
		log.Fatal("Error: TELEGRAM_BOT_TOKEN is not set in .env")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatalf("Failed to auth with Telegram: %v", err)
	}

	bot.Debug = true
	log.Printf("Authorized on account %s", bot.Self.UserName)

	allowedUsers := config.AppConfig.TelegramAllowedUsers
	isAllowed := func(username string, id int64) bool {
		if len(allowedUsers) == 0 || (len(allowedUsers) == 1 && allowedUsers[0] == "") {
		}
		for _, u := range allowedUsers {
			u = strings.TrimSpace(u)
			if strings.EqualFold(u, username) {
				return true
			}
			if fmt.Sprintf("%d", id) == u {
				return true
			}
		}
		return false
	}

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		msg := update.Message
		chatID := msg.Chat.ID
		text := strings.TrimSpace(msg.Text)
		username := msg.From.UserName
		userID := msg.From.ID

		if text == "" {
			continue
		}

		log.Printf("[%s] (ID: %d) %s", username, userID, text)

		if len(allowedUsers) > 0 && (len(allowedUsers) != 1 || allowedUsers[0] != "") {
			if !isAllowed(username, userID) {
				log.Printf("Unauthorized access attempt by %s (ID: %d)", username, userID)
				bot.Send(tgbotapi.NewMessage(chatID, "⛔ *Unauthorized*: You are not in the allowed user list."))
				continue
			}
		}

		if text == "/start" || text == "/help" {
			reply := tgbotapi.NewMessage(chatID, "🤖 *PicoDroid*\n\nWelcome to PicoDroid.\n\nAutomate and control your Android device remotely with simple text commands.\n\nOpen apps. Send messages. Run actions.\n\nExample: `Open WhatsApp and send a message to Mom`")
			reply.ParseMode = "Markdown"
			bot.Send(reply)
			continue
		}

		mu.Lock()
		if isBusy {
			mu.Unlock()
			bot.Send(tgbotapi.NewMessage(chatID, "⚠️ Agent is busy executing another task. Please wait."))
			continue
		}
		isBusy = true
		mu.Unlock()

		statusMsgConf := tgbotapi.NewMessage(chatID, fmt.Sprintf("🚀 *Starting Task*: `%s`", text))
		statusMsgConf.ParseMode = "Markdown"
		sentMsg, _ := bot.Send(statusMsgConf)
		statusMsgID := sentMsg.MessageID

		go func(goal string, chatID int64, statusMsgID int) {
			defer func() {
				mu.Lock()
				isBusy = false
				mu.Unlock()
			}()

			reporter := func(progress string) {
				var newText string
				if strings.Contains(progress, "Thinking") {
					newText = "🧠 *Thinking...*"
				} else if strings.Contains(progress, "Goal Achieved") {
					newText = "✅ *Done*"
				} else if strings.Contains(progress, "Action") {
					newText = progress
				} else {
					newText = progress
				}

				edit := tgbotapi.NewEditMessageText(chatID, statusMsgID, newText)
				edit.ParseMode = "Markdown"
				bot.Send(edit)
			}

			err := agent.RunAgent(goal, reporter)
			
			if err != nil {
				failMsg := tgbotapi.NewMessage(chatID, fmt.Sprintf("❌ *Refused/Failed*:\n`%v`", err))
				failMsg.ParseMode = "Markdown"
				bot.Send(failMsg)
			} else {
				finalEdit := tgbotapi.NewEditMessageText(chatID, statusMsgID, "✅ *Done*")
				finalEdit.ParseMode = "Markdown"
				bot.Send(finalEdit)
			}
		}(text, chatID, statusMsgID)
	}
}
