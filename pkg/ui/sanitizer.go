package ui

import (
	"encoding/xml"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type UIElement struct {
	ID            string
	Text          string
	ContentDesc   string
	Type          string
	Bounds        string
	Center        [2]int
	Size          [2]int
	Clickable     bool
	Editable      bool
	Enabled       bool
	Checked       bool
	Focused       bool
	Selected      bool
	Scrollable    bool
	LongClickable bool
	Password      bool
	Hint          string
	Action        string
	Parent        string
	Depth         int
}

type CompactUIElement struct {
	Text       string   `json:"text"`
	Center     [2]int   `json:"center"`
	Action     string   `json:"action"`
	Enabled    *bool    `json:"enabled,omitempty"`
	Checked    *bool    `json:"checked,omitempty"`
	Focused    *bool    `json:"focused,omitempty"`
	Hint       string   `json:"hint,omitempty"`
	Editable   *bool    `json:"editable,omitempty"`
	Scrollable *bool    `json:"scrollable,omitempty"`
}

type node struct {
	Text          string `xml:"text,attr"`
	ResourceID    string `xml:"resource-id,attr"`
	Class         string `xml:"class,attr"`
	Package       string `xml:"package,attr"`
	ContentDesc   string `xml:"content-desc,attr"`
	Checkable     bool   `xml:"checkable,attr"`
	Checked       bool   `xml:"checked,attr"`
	Clickable     bool   `xml:"clickable,attr"`
	Enabled       bool   `xml:"enabled,attr"`
	Focusable     bool   `xml:"focusable,attr"`
	Focused       bool   `xml:"focused,attr"`
	Scrollable    bool   `xml:"scrollable,attr"`
	LongClickable bool   `xml:"long-clickable,attr"`
	Password      bool   `xml:"password,attr"`
	Selected      bool   `xml:"selected,attr"`
	Bounds        string `xml:"bounds,attr"`
	Nodes         []node `xml:"node"`
}

type hierarchy struct {
	Node node `xml:"node"`
}

func ParseXML(content string) ([]UIElement, error) {
	var h hierarchy
	if err := xml.Unmarshal([]byte(content), &h); err != nil {
		return nil, fmt.Errorf("failed to parse xml: %w", err)
	}

	var elements []UIElement
	walk(&h.Node, "root", 0, &elements)
	return elements, nil
}

func walk(n *node, parentLabel string, depth int, elements *[]UIElement) {
	if n == nil {
		return
	}

	isEditable := strings.Contains(n.Class, "EditText") || strings.Contains(n.Class, "AutoCompleteTextView")
	typeName := getTypeName(n.Class)
	
	text := n.Text
	if text == "" {
		text = n.ContentDesc
	}
	
	nodeLabel := text
	if nodeLabel == "" {
		if parts := strings.Split(n.ResourceID, "/"); len(parts) > 1 {
			nodeLabel = parts[1]
		} else {
			nodeLabel = typeName
		}
	}

	isInteractive := n.Clickable || isEditable || n.LongClickable || n.Scrollable
	hasContent := text != "" || n.ContentDesc != ""

	if isInteractive || hasContent {
		bounds, valid := parseBounds(n.Bounds)
		if valid {
			width := bounds[2] - bounds[0]
			height := bounds[3] - bounds[1]
			
			if width > 0 && height > 0 {
				centerX := (bounds[0] + bounds[2]) / 2
				centerY := (bounds[1] + bounds[3]) / 2

				action := "read"
				if isEditable {
					action = "type"
				} else if n.LongClickable && !n.Clickable {
					action = "longpress"
				} else if n.Scrollable && !n.Clickable {
					action = "scroll"
				} else if n.Clickable {
					action = "tap"
				}

				el := UIElement{
					ID:            n.ResourceID,
					Text:          text,
					ContentDesc:   n.ContentDesc,
					Type:          typeName,
					Bounds:        n.Bounds,
					Center:        [2]int{centerX, centerY},
					Size:          [2]int{width, height},
					Clickable:     n.Clickable,
					Editable:      isEditable,
					Enabled:       n.Enabled,
					Checked:       n.Checked,
					Focused:       n.Focused,
					Selected:      n.Selected,
					Scrollable:    n.Scrollable,
					LongClickable: n.LongClickable,
					Password:      n.Password,
					Action:        action,
					Parent:        parentLabel,
					Depth:         depth,
				}
				*elements = append(*elements, el)
			}
		}
	}

	for i := range n.Nodes {
		walk(&n.Nodes[i], nodeLabel, depth+1, elements)
	}
}

func getTypeName(class string) string {
	parts := strings.Split(class, ".")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return ""
}

func parseBounds(bounds string) ([4]int, bool) {
	s := strings.ReplaceAll(bounds, "][", ",")
	s = strings.ReplaceAll(s, "[", "")
	s = strings.ReplaceAll(s, "]", "")
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return [4]int{}, false
	}
	
	var out [4]int
	for i, p := range parts {
		val, err := strconv.Atoi(p)
		if err != nil {
			return [4]int{}, false
		}
		out[i] = val
	}
	return out, true
}

func FilterElements(elements []UIElement, limit int) []CompactUIElement {
	seen := make(map[string]UIElement)
	
	for _, el := range elements {
		bucketX := (el.Center[0] / 5) * 5
		bucketY := (el.Center[1] / 5) * 5
		key := fmt.Sprintf("%d,%d", bucketX, bucketY)
		
		existing, ok := seen[key]
		if !ok || scoreElement(el) > scoreElement(existing) {
			seen[key] = el
		}
	}

	deduped := make([]UIElement, 0, len(seen))
	for _, el := range seen {
		deduped = append(deduped, el)
	}

	sort.Slice(deduped, func(i, j int) bool {
		return scoreElement(deduped[i]) > scoreElement(deduped[j])
	})

	if len(deduped) > limit {
		deduped = deduped[:limit]
	}

	compact := make([]CompactUIElement, len(deduped))
	for i, el := range deduped {
		compact[i] = toCompact(el)
	}
	return compact
}

func scoreElement(el UIElement) int {
	score := 0
	if el.Enabled {
		score += 10
	}
	if el.Editable {
		score += 8
	}
	if el.Focused {
		score += 6
	}
	if el.Clickable || el.LongClickable {
		score += 5
	}
	if el.Text != "" {
		score += 3
	}
	return score
}

func toCompact(el UIElement) CompactUIElement {
	c := CompactUIElement{
		Text:   el.Text,
		Center: el.Center,
		Action: el.Action,
	}
	if !el.Enabled {
		f := false
		c.Enabled = &f
	}
	if el.Checked {
		t := true
		c.Checked = &t
	}
	if el.Focused {
		t := true
		c.Focused = &t
	}
	if el.Hint != "" {
		c.Hint = el.Hint
	}
	if el.Editable {
		t := true
		c.Editable = &t
	}
	if el.Scrollable {
		t := true
		c.Scrollable = &t
	}
	return c
}

func FindElementByText(elements []UIElement, text string) *UIElement {
	query := strings.ToLower(text)
	for i := range elements {
		el := &elements[i]
		if strings.Contains(strings.ToLower(el.Text), query) || 
		   strings.Contains(strings.ToLower(el.ContentDesc), query) {
			return el
		}
	}
	return nil
}
