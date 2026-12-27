package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestYAMLRoundTripPreservesPrivacy(t *testing.T) {
	input := `site:
    title: "Vagner Barbosa"
    description: "Vagner Barbosa Minimal Page"
    baseurl: ""
    username: "Vagner Barbosa"
    user_description: "Software Engineer"
    user_title: "Software Engineer"
    email: "contato@vagnerbarbosa.com"
content:
    about:
        pt: "Sobre"
        en: "About"
    experiences: []
    education: []
    certifications: []
    technologies:
        - Go
    privacy:
        pt: "Este site não coleta dados pessoais."
        en: "This website does not collect personal data."
`
	dir := t.TempDir()
	inPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(inPath, []byte(input), 0644); err != nil {
		t.Fatalf("failed to write input: %v", err)
	}

	cfg, err := ReadYAML(inPath)
	if err != nil {
		t.Fatalf("ReadYAML failed: %v", err)
	}
	if cfg.Content.Privacy.PT != "Este site não coleta dados pessoais." {
		t.Errorf("Privacy.PT not parsed: %q", cfg.Content.Privacy.PT)
	}
	if cfg.Content.Privacy.EN != "This website does not collect personal data." {
		t.Errorf("Privacy.EN not parsed: %q", cfg.Content.Privacy.EN)
	}

	outPath := filepath.Join(dir, "config-out.yaml")
	if err := WriteYAML(outPath, cfg); err != nil {
		t.Fatalf("WriteYAML failed: %v", err)
	}
	out, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("failed to read output: %v", err)
	}
	outStr := string(out)

	if !strings.Contains(outStr, "privacy:") {
		t.Fatalf("privacy section lost in round-trip:\n%s", outStr)
	}
	if !strings.Contains(outStr, "Este site não coleta dados pessoais.") ||
		!strings.Contains(outStr, "This website does not collect personal data.") {
		t.Errorf("privacy texts lost in round-trip:\n%s", outStr)
	}
	// pt must come before en, matching the curated config.yaml order.
	privacyIdx := strings.Index(outStr, "privacy:")
	ptIdx := strings.Index(outStr[privacyIdx:], "pt:")
	enIdx := strings.Index(outStr[privacyIdx:], "en:")
	if ptIdx == -1 || enIdx == -1 || ptIdx > enIdx {
		t.Errorf("privacy order: expected pt before en:\n%s", outStr)
	}

	// Re-reading the written file must yield the same privacy values.
	cfg2, err := ReadYAML(outPath)
	if err != nil {
		t.Fatalf("ReadYAML of written file failed: %v", err)
	}
	if cfg2.Content.Privacy != cfg.Content.Privacy {
		t.Errorf("privacy changed after round-trip: %+v -> %+v", cfg.Content.Privacy, cfg2.Content.Privacy)
	}
}
