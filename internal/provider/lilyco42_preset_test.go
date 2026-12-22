package provider

import (
	"slices"
	"testing"
)

func TestLilyco42Preset(t *testing.T) {
	p := Preset("lilyco42")
	if p == nil {
		t.Fatal("expected lilyco42 preset to be registered")
	}
	if p.Kind != KindRelay {
		t.Fatalf("kind = %q, want %q", p.Kind, KindRelay)
	}
	if p.Chat != "https://ag.lilyco42.top/v1" {
		t.Fatalf("chat = %q", p.Chat)
	}
	if p.Responses != "https://ag.lilyco42.top/v1" {
		t.Fatalf("responses = %q", p.Responses)
	}
	if p.Anthropic != "https://ag.lilyco42.top" {
		t.Fatalf("anthropic = %q", p.Anthropic)
	}
	if !slices.Contains(p.Models, "gemini-4-neon-medium") {
		t.Fatal("expected gemini-4-neon-medium in preset models")
	}
	if !slices.Contains(p.Drawers, "gemini-3.1-flash-image") {
		t.Fatal("expected gemini-3.1-flash-image in preset drawers")
	}
}
