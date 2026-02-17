package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"picodroid/pkg/adb"
	"picodroid/pkg/config"
	"picodroid/pkg/llm"
	"picodroid/pkg/memory"
	"picodroid/pkg/skills"
	"picodroid/pkg/ui"
)

func RunAgent(goal string, reportFunc func(string)) error {
	steps := config.AppConfig.MaxSteps
	res, err := adb.GetScreenResolution()
	if err != nil {
		fmt.Printf("Warning: Could not detect screen resolution: %v\n", err)
	} else {
		fmt.Printf("Screen resolution: %dx%d\n", res[0], res[1])
	}

	fmt.Printf("PicoDroid Started\nGoal: %s\nProvider: %s\n", goal, config.AppConfig.LLMProvider)

	provider := llm.GetProvider()
	
	workspace := "."
	
	memStore := memory.NewMemoryStore(workspace)
	memContext, _ := memStore.GetMemoryContext()
	
	skillLoader := skills.NewLoader(workspace)
	loadedSkills, _ := skillLoader.LoadAll()
	
	soulContent := "You are an Android Driver Agent. Your job is to achieve the user's goal by navigating the Android UI."
	if soulData, err := os.ReadFile("SOUL.md"); err == nil {
		soulContent = string(soulData)
	}

	var promptBuilder strings.Builder
	promptBuilder.WriteString(soulContent + "\n\n")
	
	promptBuilder.WriteString(`You will receive:
1. GOAL — the user's task.
2. FOREGROUND_APP — current app.
3. SCREEN_CONTEXT — JSON array of UI elements.
4. LAST_ACTION_RESULT — outcome of previous action.

Output ONLY valid JSON:
Output ONLY valid JSON.
For 'tap', uses coordinates: [x, y].
For 'swipe', use coordinates: [start_x, start_y, end_x, end_y].
If you have satisfied the user's goal output {"action": "done"}.

IMPORTANT: 'coordinates' must be a SINGLE array of integers.
IMPORTANT: Output ONE action object only.
IMPORTANT: If you want to open an app, ALWAYS use 'launch' action with the package name.
`)

	if len(loadedSkills) > 0 {
		promptBuilder.WriteString("\n## Available Skills\n")
		for _, s := range loadedSkills {
			promptBuilder.WriteString(fmt.Sprintf("\n### %s\n%s\n%s\n", s.Name, s.Description, s.Content))
		}
	}

	if memContext != "" {
		promptBuilder.WriteString("\n## Memory Context\n" + memContext + "\n")
	}
	
	promptBuilder.WriteString("\n## Memory Tool\nIf you need to remember something for later, use action 'write_memory'.\n{\"action\": \"write_memory\", \"text\": \"...\"}\n")

	promptBuilder.WriteString(`
Allowed actions: tap, type, swipe, enter, back, home, wait, done, launch, open_url, find_and_tap, write_memory`)
	
	for _, s := range loadedSkills {
		promptBuilder.WriteString(", " + s.Name)
	}

	systemPrompt := promptBuilder.String()

	messages := []llm.ChatMessage{
		{Role: "system", Content: systemPrompt},
	}


	for step := 0; step < steps; step++ {
		fmt.Printf("\n--- Step %d/%d ---\n", step+1, steps)

		fmt.Println("Scanning screen...")
		if err := adb.DumpScreen(config.AppConfig.ScreenDumpPath, config.AppConfig.LocalDumpPath); err != nil {
			fmt.Printf("Error capturing screen: %v\n", err)
		}

		xmlContent, err := os.ReadFile(config.AppConfig.LocalDumpPath)
		var elements []ui.UIElement
		var compact []ui.CompactUIElement
		
		if err == nil {
			elements, _ = ui.ParseXML(string(xmlContent))
			compact = ui.FilterElements(elements, config.AppConfig.MaxElements)
		}

		foregroundApp, _ := adb.GetForegroundApp()
		if foregroundApp != "" {
			fmt.Printf("Foreground: %s\n", foregroundApp)
		}



		screenContextBytes, _ := json.Marshal(compact)
		screenContext := string(screenContextBytes)
		
		userContent := fmt.Sprintf("GOAL: %s\n\nFOREGROUND_APP: %s\n\nSCREEN_CONTEXT:\n%s", goal, foregroundApp, screenContext)
		
		messages = append(messages, llm.ChatMessage{Role: "user", Content: userContent})
		

		fmt.Print("Thinking...")
		reportFunc("🧠 *Thinking...*")
		decision, err := provider.GetDecision(context.Background(), messages)
		if err != nil {
			fmt.Printf("\nLLM Error: %v\n", err)
			time.Sleep(2 * time.Second)
			continue
		}
		fmt.Printf("\nDecision: %s (%s)\n", decision.Action, decision.Reason)
		if decision.Think != "" {
			fmt.Printf("Think: %s\n", decision.Think)
		}

		decisionBytes, _ := json.Marshal(decision)
		fmt.Printf("DEBUG: Raw Decision: %s\n", string(decisionBytes))
		reportFunc(fmt.Sprintf("🤖 *Action*: `%s`\n_Reason_: %s", decision.Action, decision.Reason))
		
		messages = append(messages, llm.ChatMessage{Role: "assistant", Content: string(decisionBytes)})

		if decision.Action == "done" {
			fmt.Println("Goal achieved!")
			reportFunc("🎉 *Goal Achieved!*")
			return nil
		}
		if decision.Action == "wait" {
			time.Sleep(2 * time.Second)
			continue
		}

		lastResult, err := executeAction(decision, elements)
		if err != nil {
			fmt.Printf("Action Error: %v\n", err)
			lastResult = fmt.Sprintf("Error: %v", err)
		} else {
            if lastResult == "" { lastResult = "Success" }
			reportFunc(fmt.Sprintf("✅ *Result*: %s", lastResult))
        }

		messages = append(messages, llm.ChatMessage{Role: "user", Content: fmt.Sprintf("ACTION_RESULT: %s", lastResult)})

		time.Sleep(time.Duration(config.AppConfig.StepDelay) * time.Second)
	}

	return fmt.Errorf("max steps reached")
}

func executeAction(d *llm.ActionDecision, elements []ui.UIElement) (string, error) {
	switch d.Action {
	case "tap":
		if len(d.Coordinates) == 2 {
			return "", adb.Tap(d.Coordinates[0], d.Coordinates[1])
		}
		return "", fmt.Errorf("invalid tap coordinates")
	case "type":
		if len(d.Coordinates) == 2 {
			adb.Tap(d.Coordinates[0], d.Coordinates[1])
            time.Sleep(300 * time.Millisecond)
		}
		return "", adb.Type(d.Text)
	case "enter":
		return "", adb.Enter()
	case "home":
		return "", adb.Home()
	case "back":
		return "", adb.Back()
	case "swipe", "scroll":
		dir := d.Direction
		if dir == "" { dir = "up" }
		return "", adb.Swipe(dir)
	case "launch":
		if d.Package != "" {
			err := adb.LaunchApp(d.Package)
			if err != nil {
				return "", fmt.Errorf("launch failed: %v. HINT: If package name is wrong, use 'find_and_tap' instead.", err)
			}
			return fmt.Sprintf("Launched %s", d.Package), nil
		}
		if d.Text != "" { return "", adb.LaunchApp(d.Text) }
		return "", fmt.Errorf("missing package name for launch")
	case "ask_gemini":
		res := AskGemini(d.Query)
		fmt.Printf("Gemini Result: %s\n", res.Message)
		if !res.Success { return "", fmt.Errorf(res.Message) }
		return res.Data, nil
	case "ask_chatgpt":
		res := AskChatGPT(d.Query)
		fmt.Printf("ChatGPT Result: %s\n", res.Message)
		if !res.Success { return "", fmt.Errorf(res.Message) }
		return res.Data, nil
	case "send_whatsapp":
		contact := d.Text
		message := d.Query
		
		if (len(contact) > 50 || strings.Contains(contact, "\n")) && len(message) < 50 {
			fmt.Printf("WARNING: LLM swapped Contact/Message. Auto-fixing...\nOriginal Contact: %s\nOriginal Message: %s\n", contact, message)
			contact, message = message, contact
		}
		
		if contact == "" { contact = "Unknown" }
		
		res := SendWhatsApp(contact, message)
		fmt.Printf("WhatsApp Result: %s\n", res.Message)
		return res.Message, nil
	case "read_screen", "submit_message", "copy_visible_text", "find_and_tap":
		res := ExecuteSkill(d, elements)
		fmt.Printf("Skill result: %s\n", res.Message)
		return res.Data, nil
	case "write_memory":
		memStore := memory.NewMemoryStore(".") 
		if d.Text != "" {
			err := memStore.AppendToday(d.Text)
			if err != nil {
				return "", fmt.Errorf("failed to write memory: %v", err)
			}
			fmt.Printf("Memory Written: %s\n", d.Text)
			return fmt.Sprintf("Stored in memory: %s", d.Text), nil
		}
		return "", fmt.Errorf("empty memory text")
	default:
		return "", fmt.Errorf("unknown action: %s", d.Action)
	}
}
