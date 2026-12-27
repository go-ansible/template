package template

import (
	"strings"
	"testing"
)

func TestMultilineParenthesisedIfCondition(t *testing.T) {
	e := New()
	src := `{%     if (
         hostvars[host].wireguard_dc is defined and
         wireguard_dc is defined and
         wireguard_dc['name'] != hostvars[host].wireguard_dc['name']
       )
%}YES{% endif %}`
	vars := map[string]any{
		"host": "wg",
		"hostvars": map[string]any{
			"wg": map[string]any{"wireguard_dc": map[string]any{"name": "other"}},
		},
		"wireguard_dc": map[string]any{"name": "mine"},
	}
	got, err := e.Render(src, vars)
	if err != nil {
		t.Fatalf("multiline if failed: %v", err)
	}
	if got != "YES" {
		t.Fatalf("got %q, want YES", got)
	}
	// The false branch is still evaluated, not merely parsed.
	vars["wireguard_dc"].(map[string]any)["name"] = "other"
	got, err = e.Render(src, vars)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestMultilineConditionKeepsStringLiteralNewlines(t *testing.T) {
	e := New()
	src := "{% if 'a\\nb' == 'a\\nb' %}\nYES\n{% endif %}"
	got, err := e.Render(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != "\nYES\n" {
		t.Fatalf("got %q", got)
	}
}

func TestJoinBlockNewlinesLeavesRawUntouched(t *testing.T) {
	src := "{% raw %}\n{{ x }}\n{% if (\n  1\n) %}raw{% endif %}\n{% endraw %}\n"
	got := joinBlockNewlines(src)
	if got != src {
		t.Fatalf("raw block changed:\n got %q\nwant %q", got, src)
	}
	// A raw block's contents must still render literally.
	e := New()
	out, err := e.Render(src, map[string]any{"x": "value"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "{{ x }}") || !strings.Contains(out, "{% if (") {
		t.Fatalf("raw content rendered unexpectedly: %q", out)
	}
}
