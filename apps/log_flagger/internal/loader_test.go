package internal

import (
	"reflect"
	"sort"
	"testing"
)

func TestLoadListContentsUserAgentMap(t *testing.T) {
	original := LoadedUserAgentMapArray
	t.Cleanup(func() { LoadedUserAgentMapArray = original })

	LoadedUserAgentMapArray = nil

	content := "http_user_agent_crawler_anthropic_claudebot ClaudeBot\n" +
		"http_user_agent_crawler_grok GrokBot\n" +
		"http_user_agent_crawler_deepseek DeepSeekBot\n"

	if err := LoadListContents("http_user_agent_ai_sub.map", content); err != nil {
		t.Fatalf("LoadListContents(.map) failed: %v", err)
	}

	want := [][]string{
		{"ClaudeBot", "http_user_agent_crawler_anthropic_claudebot"},
		{"GrokBot", "http_user_agent_crawler_grok"},
		{"DeepSeekBot", "http_user_agent_crawler_deepseek"},
	}
	if !reflect.DeepEqual(LoadedUserAgentMapArray, want) {
		t.Errorf("LoadedUserAgentMapArray = %v, want %v", LoadedUserAgentMapArray, want)
	}
}

func TestLoadListContentsUserAgentList(t *testing.T) {
	original := LoadedUserAgentLists
	t.Cleanup(func() { LoadedUserAgentLists = original })

	LoadedUserAgentLists = map[string][]string{}

	content := "ClaudeBot\nGrokBot\nDeepSeekBot\n"

	if err := LoadListContents("http_user_agent_ai_sub.lst", content); err != nil {
		t.Fatalf("LoadListContents(.lst) failed: %v", err)
	}

	want := []string{"ClaudeBot", "GrokBot", "DeepSeekBot"}
	if !reflect.DeepEqual(LoadedUserAgentLists["http_user_agent_ai"], want) {
		t.Errorf("LoadedUserAgentLists[http_user_agent_ai] = %v, want %v", LoadedUserAgentLists["http_user_agent_ai"], want)
	}
}

// TestNewAIBotUAMatching verifies that new AI-bot user-agents, once loaded from
// their .map file, are matched end-to-end by the compiled Aho-Corasick matcher.
func TestNewAIBotUAMatching(t *testing.T) {
	originalLists := LoadedUserAgentLists
	originalMapArray := LoadedUserAgentMapArray
	originalCategoryMatcher := LoadedUACategoryMatcher
	originalCategoryIndexToFlags := UACategoryIndexToFlags
	originalSpecificMatcher := LoadedUASpecificMatcher
	originalSpecificIndexToFlags := UASpecificIndexToFlags
	originalSpecificACIndexToArrayIndex := UASpecificACIndexToArrayIndex

	t.Cleanup(func() {
		LoadedUserAgentLists = originalLists
		LoadedUserAgentMapArray = originalMapArray
		LoadedUACategoryMatcher = originalCategoryMatcher
		UACategoryIndexToFlags = originalCategoryIndexToFlags
		LoadedUASpecificMatcher = originalSpecificMatcher
		UASpecificIndexToFlags = originalSpecificIndexToFlags
		UASpecificACIndexToArrayIndex = originalSpecificACIndexToArrayIndex
	})

	LoadedUserAgentLists = map[string][]string{}
	LoadedUserAgentMapArray = nil

	if err := LoadListContents("http_user_agent_ai_sub.map",
		"http_user_agent_crawler_anthropic_claudebot ClaudeBot\n"+
			"http_user_agent_crawler_grok GrokBot\n"+
			"http_user_agent_crawler_deepseek DeepSeekBot\n"); err != nil {
		t.Fatalf("LoadListContents failed: %v", err)
	}

	CompileUAMatcher()

	tests := []struct {
		name      string
		userAgent string
		wantFlag  string
	}{
		{
			name:      "ClaudeBot",
			userAgent: "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; ClaudeBot/1.0; +claude.com/bot)",
			wantFlag:  "http_user_agent_crawler_anthropic_claudebot",
		},
		{
			name:      "GrokBot",
			userAgent: "Mozilla/5.0 (compatible; GrokBot/1.0)",
			wantFlag:  "http_user_agent_crawler_grok",
		},
		{
			name:      "DeepSeekBot",
			userAgent: "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; DeepSeekBot/1.0)",
			wantFlag:  "http_user_agent_crawler_deepseek",
		},
		{
			name:      "No match",
			userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
			wantFlag:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LookupUserAgent(tt.userAgent)
			sort.Strings(got)

			if tt.wantFlag == "" {
				if len(got) != 0 {
					t.Errorf("LookupUserAgent(%q) = %v, want no match", tt.userAgent, got)
				}
				return
			}

			found := false
			for _, f := range got {
				if f == tt.wantFlag {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("LookupUserAgent(%q) = %v, want to contain %q", tt.userAgent, got, tt.wantFlag)
			}
		})
	}
}
