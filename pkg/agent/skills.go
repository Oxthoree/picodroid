package agent

import (
	"fmt"
	"os"
	"strings"
	"time"

	"picodroid/pkg/adb"
	"picodroid/pkg/config"
	"picodroid/pkg/llm"
	"picodroid/pkg/ui"
)


type SkillResult struct {
	Success bool
	Message string
	Data    string
}

func ExecuteSkill(decision *llm.ActionDecision, elements []ui.UIElement) SkillResult {
	skill := decision.Action

	switch skill {
	case "read_screen":
		return ReadScreen(elements)
	case "submit_message":
		return SubmitMessage(elements)
	case "copy_visible_text":
		return CopyVisibleText(decision, elements)
	case "find_and_tap":
		return FindAndTap(decision, elements)
	case "wait_for_content":
		return WaitForContent(elements)
	case "ask_gemini":
		return AskGemini(decision.Query)
	case "ask_chatgpt":
		return AskChatGPT(decision.Query)
	case "send_whatsapp":
		return SendWhatsApp(decision.Text, decision.Query)
	default:
		return SkillResult{Success: false, Message: fmt.Sprintf("Unknown skill: %s", skill)}
	}
}

func ReadScreen(elements []ui.UIElement) SkillResult {
	var sb strings.Builder
	seen := make(map[string]bool)

	collect := func(els []ui.UIElement) int {
		count := 0
		for _, el := range els {
			if el.Text != "" && !seen[el.Text] {
				seen[el.Text] = true
				sb.WriteString(el.Text + "\n")
				count++
			}
		}
		return count
	}

	collect(elements)

	for i := 0; i < 5; i++ {
		adb.Swipe("up")
		time.Sleep(1500 * time.Millisecond)
	}

	text := sb.String()

	return SkillResult{
		Success: true,
		Message: fmt.Sprintf("Read text (%d chars)", len(text)),
		Data:    text,
	}
}

func SubmitMessage(elements []ui.UIElement) SkillResult {
	for _, el := range elements {
		txt := strings.ToLower(el.Text)
		id := strings.ToLower(el.ID)
		if strings.Contains(txt, "send") || strings.Contains(id, "send") {
			adb.Tap(el.Center[0], el.Center[1])
			return SkillResult{Success: true, Message: fmt.Sprintf("Tapped send button: %s", el.Text)}
		}
	}
	return SkillResult{Success: false, Message: "Send button not found"}
}

func AskGemini(query string) SkillResult {
	if err := adb.LaunchApp("com.google.android.apps.bard"); err != nil {
		return SkillResult{Success: false, Message: fmt.Sprintf("Failed to launch Gemini: %v", err)}
	}
	time.Sleep(3 * time.Second)

	adb.DumpScreen(config.AppConfig.ScreenDumpPath, config.AppConfig.LocalDumpPath)
	xmlContent, _ := os.ReadFile(config.AppConfig.LocalDumpPath)
	elements, _ := ui.ParseXML(string(xmlContent))

	keywords := []string{"keyboard", "type", "text input", "enter query"}
	var target *ui.UIElement
	
	for _, k := range keywords {
		matched := ui.FindElementByText(elements, k)
		if matched != nil {
			target = matched
			break
		}
	}

	if target != nil {
		fmt.Printf("Switching to Text Mode (Tapping '%s')...\n", target.ContentDesc)
		adb.Tap(target.Center[0], target.Center[1])
		time.Sleep(1 * time.Second)
	} else {
		fmt.Println("Blind Mode: Tapping Keyboard Toggle (Bottom-Right)...")
		adb.Tap(980, 2250) 
		time.Sleep(1 * time.Second)
		
		fmt.Println("Blind Mode: Tapping Input Field (Bottom-Center)...")
		adb.Tap(540, 2300)
		time.Sleep(1 * time.Second)
	}

	adb.Enter()
	time.Sleep(500 * time.Millisecond)
	adb.Enter()
	
	fmt.Println("Waiting 10s for Gemini response...")
	time.Sleep(10 * time.Second)
	
	adb.DumpScreen(config.AppConfig.ScreenDumpPath, config.AppConfig.LocalDumpPath)
	xmlContent, _ = os.ReadFile(config.AppConfig.LocalDumpPath)
	elements, _ = ui.ParseXML(string(xmlContent))
	
	var answerBuilder strings.Builder
	for _, el := range elements {
		if el.Text != "" {
			answerBuilder.WriteString(el.Text + "\n")
		}
	}
	answer := answerBuilder.String()
	
	return SkillResult{Success: true, Message: "Query sent. Screen content captured.", Data: answer}
}

func SendWhatsApp(contact, message string) SkillResult {
	adb.LaunchApp("com.whatsapp")
	time.Sleep(3 * time.Second)
	
	fmt.Println("Looking for Search button...")
	
	getElements := func() []ui.UIElement {
		adb.DumpScreen(config.AppConfig.ScreenDumpPath, config.AppConfig.LocalDumpPath)
		content, _ := os.ReadFile(config.AppConfig.LocalDumpPath)
		els, _ := ui.ParseXML(string(content))
		return els
	}

	elements := getElements()
	searchBtn := ui.FindElementByText(elements, "Search")
	if searchBtn == nil {
		searchBtn = ui.FindElementByText(elements, "Cari")
	}
	
	if searchBtn != nil {
		fmt.Printf("Tap Search at %v\n", searchBtn.Center)
		adb.Tap(searchBtn.Center[0], searchBtn.Center[1])
	} else {
		fmt.Println("Blind Tap Search (Top Right)...")
		adb.Tap(900, 150)
	}
	time.Sleep(1 * time.Second)
	
	adb.Type(contact)
	time.Sleep(2 * time.Second)
	
	fmt.Printf("Analyzing results for '%s'...\n", contact)
	elements = getElements()
	
	var target *ui.UIElement
	for _, el := range elements {
		if strings.EqualFold(el.Text, contact) && el.Center[1] > 300 {
			target = &el
			break
		}
	}
	
	if target == nil {
		for _, el := range elements {
			if strings.Contains(strings.ToLower(el.Text), strings.ToLower(contact)) && el.Center[1] > 300 {
				target = &el
				break
			}
		}
	}

	if target != nil {
		adb.Tap(540, target.Center[1])
	} else {
		fmt.Println("Contact not found in dump (checked Y>300). Blind Tap First Result...")
		adb.Tap(540, 500)
	}
	fmt.Println("Waiting for Chat Window to open...")
	time.Sleep(4 * time.Second)
	
	adb.Type(message)
	time.Sleep(1 * time.Second)
	
	fmt.Println("Looking for Send button...")
	elements = getElements()
	var sendBtn *ui.UIElement
	
	findSend := func(keyword string) *ui.UIElement {
		for _, el := range elements {
			if (strings.Contains(strings.ToLower(el.Text), strings.ToLower(keyword)) || 
			    strings.Contains(strings.ToLower(el.ContentDesc), strings.ToLower(keyword)) ||
				strings.Contains(strings.ToLower(el.ID), strings.ToLower(keyword))) && 
				el.Center[1] > 1000 {
				return &el
			}
		}
		return nil
	}

	sendBtn = findSend("Send")
	if sendBtn == nil { sendBtn = findSend("Kirim") }
	if sendBtn == nil { sendBtn = findSend("send") }
	
	if sendBtn != nil {
		fmt.Printf("Found Send Button at %v. Tapping.\n", sendBtn.Center)
		adb.Tap(sendBtn.Center[0], sendBtn.Center[1])
	} else {
		fmt.Println("Send button not found. Blind Tap (Bottom Right)...")
		adb.Tap(980, 2225)
	}
	
	return SkillResult{Success: true, Message: fmt.Sprintf("Sent '%s' to '%s'", message, contact)}
}

func AskChatGPT(query string) SkillResult {
	if err := adb.LaunchApp("com.openai.chatgpt"); err != nil {
		return SkillResult{Success: false, Message: fmt.Sprintf("Failed to launch ChatGPT: %v", err)}
	}
	time.Sleep(3 * time.Second)

	fmt.Println("Tapping Input Field (Fixed: 540, 2150)...")
	adb.Tap(540, 2150)
	time.Sleep(1 * time.Second)

	if err := adb.Type(query); err != nil {
		return SkillResult{Success: false, Message: fmt.Sprintf("Failed to type: %v", err)}
	}
	time.Sleep(2 * time.Second)
	
	fmt.Println("Closing Keyboard...")
	adb.Back() 
	time.Sleep(2 * time.Second)
	
	fmt.Println("Tapping Send Button (Bottom-Right)...")
	adb.Tap(980, 2225) 
	time.Sleep(1 * time.Second)
	
	fmt.Println("Waiting 10s for ChatGPT response...")
	time.Sleep(10 * time.Second)
	
	adb.DumpScreen(config.AppConfig.ScreenDumpPath, config.AppConfig.LocalDumpPath)
	xmlContent, _ := os.ReadFile(config.AppConfig.LocalDumpPath)
	elements, _ := ui.ParseXML(string(xmlContent))
	
	var answerBuilder strings.Builder
	for _, el := range elements {
		if el.Text != "" && len(el.Text) > 10 {
			answerBuilder.WriteString(el.Text + "\n")
		}
	}
	answer := answerBuilder.String()
	
	return SkillResult{Success: true, Message: "Query sent to ChatGPT. Screen captured.", Data: answer}
}

func CopyVisibleText(decision *llm.ActionDecision, elements []ui.UIElement) SkillResult {
	var sb strings.Builder
	count := 0
	query := strings.ToLower(decision.Query)

	for _, el := range elements {
		if el.Text == "" {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(el.Text), query) {
			continue
		}
		sb.WriteString(el.Text + "\n")
		count++
	}

	if count == 0 {
		return SkillResult{Success: false, Message: "No text found"}
	}

	return SkillResult{Success: true, Message: fmt.Sprintf("Copied %d elements", count), Data: sb.String()}
}

func FindAndTap(decision *llm.ActionDecision, elements []ui.UIElement) SkillResult {
	query := strings.TrimSpace(strings.ToLower(decision.Query))
	if query == "" {
		query = strings.TrimSpace(strings.ToLower(decision.Text))
	}

	var bestMatch *ui.UIElement
	var bestScore int

	for i := range elements {
		el := &elements[i]
		elText := strings.TrimSpace(el.Text)
		elID := strings.ToLower(el.ID)
		elDesc := strings.ToLower(el.ContentDesc)
		if elText == "" && elDesc == "" { continue }

		currentScore := 0
		lowerText := strings.ToLower(elText)

		if elText == decision.Query {
			currentScore = 3
		} else if lowerText == query {
			currentScore = 2
		} else if strings.Contains(lowerText, query) || strings.Contains(elDesc, query) || strings.Contains(elID, query) {
			currentScore = 1
		}

		if currentScore > bestScore {
			bestScore = currentScore
			bestMatch = el
		}
	}

	if bestMatch != nil {
		fmt.Printf("FindAndTap: Found '%s' (Score %d) at %v\n", bestMatch.Text, bestScore, bestMatch.Center)
		adb.Tap(bestMatch.Center[0], bestMatch.Center[1])
		return SkillResult{Success: true, Message: fmt.Sprintf("Tapped '%s' (score %d)", bestMatch.Text, bestScore)}
	}

	return SkillResult{Success: false, Message: fmt.Sprintf("Element NOT found matching '%s'", decision.Query)}
}

func WaitForContent(elements []ui.UIElement) SkillResult {
	time.Sleep(3 * time.Second)
	return SkillResult{Success: true, Message: "Waited 3s"}
}
