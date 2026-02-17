package adb

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"picodroid/pkg/config"
)

const (
	SwipeDurationMs    = 300
	LongPressDurationMs = 1500
)

var DefaultSwipeCoords = map[string][]int{
	"up":    {500, 1600, 500, 400},
	"down":  {500, 400, 500, 1600},
	"left":  {900, 1000, 100, 1000},
	"right": {100, 1000, 900, 1000},
}

func RunCommand(args []string) (string, error) {
	retries := config.AppConfig.MaxRetries
	var stdout, stderr bytes.Buffer
	var err error

	for i := 0; i <= retries; i++ {
		cmd := exec.Command(config.AppConfig.ADBPath, args...)
		stdout.Reset()
		stderr.Reset()
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		err = cmd.Run()
		if err == nil {
			return strings.TrimSpace(stdout.String()), nil
		}

		errStr := stderr.String()
		if strings.Contains(strings.ToLower(errStr), "error") {
			if i < retries {
				delay := time.Duration(math.Pow(2, float64(i))) * time.Second
				fmt.Printf("ADB Error (attempt %d/%d): %s\nRetrying in %s...\n", i+1, retries+1, errStr, delay)
				time.Sleep(delay)
				continue
			}
		}
		return "", fmt.Errorf("adb error: %s, stderr: %s", err, errStr)
	}
	return "", err
}

func Connect(addr string) error {
	if addr == "" {
		return nil
	}
	out, err := RunCommand([]string{"connect", addr})
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", addr, err)
	}
	if strings.Contains(out, "unable") || strings.Contains(out, "failed") {
		return fmt.Errorf("failed to connect to %s: %s", addr, out)
	}
	fmt.Printf("ADB Connected: %s\n", out)
	return nil
}

func Pair(addr, code string) error {
	out, err := RunCommand([]string{"pair", addr, code})
	if err != nil {
		return fmt.Errorf("pairing failed: %w", err)
	}
	if strings.Contains(out, "failed") {
		return fmt.Errorf("pairing failed: %s", out)
	}
	fmt.Printf("Pairing Success: %s\n", out)
	return nil
}

func GetScreenResolution() ([]int, error) {
	out, err := RunCommand([]string{"shell", "wm", "size"})
	if err != nil {
		return nil, err
	}

	if strings.Contains(out, "Override size:") {
		parts := strings.Split(out, "Override size:")
		if len(parts) > 1 {
			return parseSize(parts[1])
		}
	}
	if strings.Contains(out, "Physical size:") {
		parts := strings.Split(out, "Physical size:")
		if len(parts) > 1 {
			return parseSize(parts[1])
		}
	}
	return nil, fmt.Errorf("could not parse resolution from: %s", out)
}

func parseSize(s string) ([]int, error) {
	s = strings.TrimSpace(s)
	dims := strings.Split(s, "x")
	if len(dims) != 2 {
		return nil, fmt.Errorf("invalid size format: %s", s)
	}
	w, err1 := strconv.Atoi(dims[0])
	h, err2 := strconv.Atoi(dims[1])
	if err1 != nil || err2 != nil {
		return nil, fmt.Errorf("invalid dimensions: %s", s)
	}
	return []int{w, h}, nil
}

func GetForegroundApp() (string, error) {
	out, err := RunCommand([]string{"shell", "dumpsys", "activity", "activities"})
	if err != nil {
		return "", err
	}
	
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "ResumedActivity") && strings.Contains(line, "ActivityRecord{") {
			start := strings.Index(line, "{")
			end := strings.LastIndex(line, "}")
			if start != -1 && end != -1 && end > start {
				content := line[start+1 : end]
				parts := strings.Fields(content)
				for _, p := range parts {
					if strings.Contains(p, "/") && !strings.HasPrefix(p, "u0") {
						return p, nil
					}
				}
			}
		}
	}
	return "", fmt.Errorf("foreground app not found in dumpsys output")
}


func Tap(x, y int) error {
	_, err := RunCommand([]string{"shell", "input", "tap", strconv.Itoa(x), strconv.Itoa(y)})
	return err
}

func Type(text string) error {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" {
			escaped := escapeShellText(line)
			escaped = strings.ReplaceAll(escaped, " ", "%s")
			
			if _, err := RunCommand([]string{"shell", "input", "text", escaped}); err != nil {
				return err
			}
		}
		if i < len(lines)-1 {
			RunCommand([]string{"shell", "input", "keyevent", "66"})
		}
	}
	return nil
}


func Swipe(direction string) error {
	coords, ok := DefaultSwipeCoords[direction]
	if !ok {
		coords = DefaultSwipeCoords["up"]
	}
	_, err := RunCommand([]string{
		"shell", "input", "swipe",
		strconv.Itoa(coords[0]), strconv.Itoa(coords[1]),
		strconv.Itoa(coords[2]), strconv.Itoa(coords[3]),
		strconv.Itoa(SwipeDurationMs),
	})
	return err
}

func Back() error {
	_, err := RunCommand([]string{"shell", "input", "keyevent", "4"})
	return err
}

func Home() error {
	_, err := RunCommand([]string{"shell", "input", "keyevent", "3"})
	return err
}

func Enter() error {
	_, err := RunCommand([]string{"shell", "input", "keyevent", "66"})
	return err
}

func Screenshot(localPath string) error {
	remotePath := config.AppConfig.DeviceScreenshotPath
	if _, err := RunCommand([]string{"shell", "screencap", "-p", remotePath}); err != nil {
		return err
	}
	_, err := RunCommand([]string{"pull", remotePath, localPath})
	return err
}

func Pull(remotePath, localPath string) error {
	_, err := RunCommand([]string{"pull", remotePath, localPath})
	return err
}

func DumpScreen(remotePath, localPath string) error {
	RunCommand([]string{"shell", "rm", remotePath})
	RunCommand([]string{"shell", "uiautomator", "dump", remotePath})
	
	out, _ := RunCommand([]string{"shell", "ls", remotePath})
	if strings.Contains(out, "No such") || strings.Contains(out, "No such file") || out == "" {
		RunCommand([]string{"shell", "echo '<hierarchy></hierarchy>' > " + remotePath})
	}

	if _, errPull := RunCommand([]string{"pull", remotePath, localPath}); errPull != nil {
		os.WriteFile(localPath, []byte("<hierarchy></hierarchy>"), 0644)
		return nil
	}
	
	return nil
}

func escapeShellText(text string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		`'`, `\'`,
		`(`, `\(`,
		`)`, `\)`,
		`<`, `\<`,
		`>`, `\>`,
		`&`, `\&`,
		`|`, `\|`,
		`;`, `\;`,
		`*`, `\*`,
		`?`, `\?`,
		`[`, `\[`,
		`]`, `\]`,
		`{`, `\{`,
		`}`, `\}`,
		`$`, `\$`,
		`!`, `\!`,
        " ", "%s",
	)
	return replacer.Replace(text)
}

func SwitchToTCPIP(port int) error {
	out, err := RunCommand([]string{"tcpip", strconv.Itoa(port)})
	if err != nil {
		return fmt.Errorf("failed to switch to tcpip mode: %w", err)
	}
	if strings.Contains(out, "error") || strings.Contains(out, "help") {
		return fmt.Errorf("failed to switch to tcpip mode: %s", out)
	}
	fmt.Printf("ADB switched to TCP/IP mode: %s\n", out)
	return nil
}

func DisconnectAll() error {
	_, err := RunCommand([]string{"disconnect"})
	return err
}

func LaunchApp(packageName string) error {
	out, err := RunCommand([]string{"shell", "monkey", "-p", packageName, "-c", "android.intent.category.LAUNCHER", "1"})
	if err != nil {
		return fmt.Errorf("failed to launch %s: %w", packageName, err)
	}
	if strings.Contains(out, "No activities found") {
		return fmt.Errorf("app not installed or not launchable: %s", packageName)
	}
	return nil
}

