package manifest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.oxl.at/open-bot-list/downloader/internal/config"
)

func writeTestFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write fixture %s: %v", name, err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", path, err)
	}
	return string(b)
}

// TestProcessUserAgentManifests verifies that the user-agent manifest CSV files
// (matches/user_agent/*.csv) are transformed correctly into the .map and .lst
// outputs consumed by the log-flagger.
func TestProcessUserAgentManifests(t *testing.T) {
	origRuntime := config.PATH_RUNTIME
	origOutput := config.PATH_OUTPUT
	t.Cleanup(func() {
		config.PATH_RUNTIME = origRuntime
		config.PATH_OUTPUT = origOutput
	})

	runtimeDir := t.TempDir()
	outputDir := t.TempDir()
	config.PATH_RUNTIME = runtimeDir
	config.PATH_OUTPUT = outputDir

	// Fixture mirroring matches/user_agent/ai.csv (header + a couple of new AI entries).
	writeTestFile(t, runtimeDir, "match_user_agent_ai.csv",
		`"organization","match_name","user_agent_sub","docs_url"`+"\n"+
			`"Anthropic","http_user_agent_crawler_anthropic_claudebot","ClaudeBot",""`+"\n"+
			`"xAI","http_user_agent_crawler_grok","GrokBot",""`+"\n"+
			`"DeepSeek","http_user_agent_crawler_deepseek","DeepSeekBot",""`+"\n")

	// Fixture mirroring matches/user_agent/_overall.csv.
	writeTestFile(t, runtimeDir, "match_user_agent__overall.csv",
		`"file","kind","match"`+"\n"+`"ai","*","http_user_agent_ai"`+"\n")

	categories := map[string]string{
		"_overall": "user_agent/_overall.csv",
		"ai":       "user_agent/ai.csv",
	}

	// Map files: "<match_name><space><user_agent_sub>"
	if err := ProcessGenericManifests(categories, 4, 1, 2, "http_user_agent", "_sub"); err != nil {
		t.Fatalf("ProcessGenericManifests: %v", err)
	}
	mapOut := readTestFile(t, filepath.Join(outputDir, "http_user_agent_ai_sub.map"))
	for _, want := range []string{
		"http_user_agent_crawler_anthropic_claudebot ClaudeBot",
		"http_user_agent_crawler_grok GrokBot",
		"http_user_agent_crawler_deepseek DeepSeekBot",
	} {
		if !strings.Contains(mapOut, want) {
			t.Errorf("map output missing %q:\n%s", want, mapOut)
		}
	}

	// List files: one unique "<user_agent_sub>" per line.
	if err := ProcessOverallGenericManifests(categories, "user_agent", 4, 0, 2, "_sub"); err != nil {
		t.Fatalf("ProcessOverallGenericManifests: %v", err)
	}
	lstOut := readTestFile(t, filepath.Join(outputDir, "http_user_agent_ai_sub.lst"))
	for _, want := range []string{"ClaudeBot", "GrokBot", "DeepSeekBot"} {
		if !strings.Contains(lstOut, want) {
			t.Errorf("list output missing %q:\n%s", want, lstOut)
		}
	}
}
