package ui

import (
	"testing"
)

func TestParseXML(t *testing.T) {
	xmlContent := `
<hierarchy rotation="0">
  <node index="0" text="" resource-id="" class="android.widget.FrameLayout" package="com.android.launcher3" content-desc="" checkable="false" checked="false" clickable="false" enabled="true" focusable="false" focused="false" scrollable="false" long-clickable="false" password="false" selected="false" bounds="[0,0][1080,2400]">
    <node index="0" text="Search" resource-id="com.android.launcher3:id/search_container_all_apps" class="android.widget.TextView" package="com.android.launcher3" content-desc="Search" checkable="false" checked="false" clickable="true" enabled="true" focusable="true" focused="false" scrollable="false" long-clickable="true" password="false" selected="false" bounds="[48,150][1032,270]" />
    <node index="1" text="" resource-id="" class="android.widget.FrameLayout" package="com.android.launcher3" content-desc="" checkable="false" checked="false" clickable="false" enabled="true" focusable="false" focused="false" scrollable="true" long-clickable="false" password="false" selected="false" bounds="[0,270][1080,2400]">
       <node index="0" text="Chrome" resource-id="com.android.launcher3:id/icon" class="android.widget.TextView" package="com.android.launcher3" content-desc="Chrome" checkable="false" checked="false" clickable="true" enabled="true" focusable="true" focused="false" scrollable="false" long-clickable="true" password="false" selected="false" bounds="[48,318][252,564]" />
    </node>
  </node>
</hierarchy>
`

	elements, err := ParseXML(xmlContent)
	if err != nil {
		t.Fatalf("ParseXML failed: %v", err)
	}

	if len(elements) != 2 {
		t.Errorf("Expected 2 elements, got %d", len(elements))
	}

    foundChrome := false
    for _, el := range elements {
        if el.Text == "Chrome" {
            foundChrome = true
            if !el.Clickable {
                t.Error("Chrome should be clickable")
            }
            if el.Bounds != "[48,318][252,564]" {
                t.Errorf("Unexpected bounds for Chrome: %s", el.Bounds)
            }
        }
    }
    if !foundChrome {
        t.Error("Chrome element not found")
    }
}
