package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vagnerbarbosa/vagnerbarbosa.github.io/cmd/import-linkedin/internal/models"
)

const minimalConfig = `site:
    title: "Test"
content:
    experiences: []
    education: []
    certifications: []
    privacy:
        pt: "Privacidade"
        en: "Privacy"
`

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}
	return path
}

func TestReadYAMLErrors(t *testing.T) {
	if _, err := ReadYAML(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("expected error for missing file")
	}
	bad := writeTempConfig(t, "site: [unclosed")
	if _, err := ReadYAML(bad); err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestWriteYAMLError(t *testing.T) {
	cfg := &models.ConfigPortfolio{}
	badPath := filepath.Join(t.TempDir(), "no", "such", "dir", "config.yaml")
	if err := WriteYAML(badPath, cfg); err == nil {
		t.Error("expected error writing to missing directory")
	}
}

func TestYAMLManager(t *testing.T) {
	path := writeTempConfig(t, minimalConfig)
	m, err := NewYAMLManager(path)
	if err != nil {
		t.Fatalf("NewYAMLManager failed: %v", err)
	}
	if m.GetConfig() == nil || m.GetConfig().Content.Privacy.PT != "Privacidade" {
		t.Fatalf("unexpected config: %+v", m.GetConfig())
	}

	experiences := []models.Experience{{Company: "iFood", Title: "Senior"}}
	if err := m.UpdateExperiences(experiences); err != nil {
		t.Fatalf("UpdateExperiences failed: %v", err)
	}
	education := []models.Education{{Institution: "FIAP", Degree: "Pós"}}
	if err := m.UpdateEducation(education); err != nil {
		t.Fatalf("UpdateEducation failed: %v", err)
	}
	certifications := []models.Certification{{Name: "SFPC", Organization: "CertiProf"}}
	if err := m.UpdateCertifications(certifications); err != nil {
		t.Fatalf("UpdateCertifications failed: %v", err)
	}

	if err := m.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	saved, err := ReadYAML(path)
	if err != nil {
		t.Fatalf("ReadYAML after Save failed: %v", err)
	}
	if len(saved.Content.Experiences) != 1 || saved.Content.Experiences[0].Company != "iFood" {
		t.Errorf("experiences not saved: %+v", saved.Content.Experiences)
	}
	if len(saved.Content.Education) != 1 || saved.Content.Education[0].Institution != "FIAP" {
		t.Errorf("education not saved: %+v", saved.Content.Education)
	}
	if len(saved.Content.Certifications) != 1 || saved.Content.Certifications[0].Name != "SFPC" {
		t.Errorf("certifications not saved: %+v", saved.Content.Certifications)
	}
	if saved.Content.Privacy.PT != "Privacidade" {
		t.Errorf("privacy lost on Save: %+v", saved.Content.Privacy)
	}
}

func TestYAMLManagerErrors(t *testing.T) {
	if _, err := NewYAMLManager(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("expected error for missing file")
	}
	bad := writeTempConfig(t, "site: [unclosed")
	if _, err := NewYAMLManager(bad); err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestFileExists(t *testing.T) {
	path := writeTempConfig(t, minimalConfig)
	if !FileExists(path) {
		t.Error("expected FileExists true for existing file")
	}
	if FileExists(filepath.Join(t.TempDir(), "missing.yaml")) {
		t.Error("expected FileExists false for missing file")
	}
}

func TestBackupManager(t *testing.T) {
	path := writeTempConfig(t, minimalConfig)

	// Default manager: backup next to the original file.
	backupPath, err := CreateDefaultBackup(path)
	if err != nil {
		t.Fatalf("CreateDefaultBackup failed: %v", err)
	}
	if !strings.Contains(filepath.Base(backupPath), ".backup.") {
		t.Errorf("unexpected backup name: %s", backupPath)
	}
	original, _ := os.ReadFile(path)
	backup, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("failed to read backup: %v", err)
	}
	if string(original) != string(backup) {
		t.Error("backup content differs from original")
	}

	// Custom backup directory, created on demand.
	backupDir := filepath.Join(t.TempDir(), "backups", "nested")
	manager := NewBackupManager(backupDir)
	customPath, err := manager.CreateBackup(path)
	if err != nil {
		t.Fatalf("CreateBackup with custom dir failed: %v", err)
	}
	if filepath.Dir(customPath) != backupDir {
		t.Errorf("backup not in custom dir: %s", customPath)
	}

	// Missing source file.
	if _, err := manager.CreateBackup(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("expected error for missing source file")
	}

	if err := manager.CleanupOldBackups("*.backup.*", time.Hour); err != nil {
		t.Errorf("CleanupOldBackups failed: %v", err)
	}
}

func TestCopyFileErrors(t *testing.T) {
	dir := t.TempDir()
	if err := copyFile(filepath.Join(dir, "missing"), filepath.Join(dir, "dst")); err == nil {
		t.Error("expected error copying missing source")
	}
	src := writeTempConfig(t, minimalConfig)
	if err := copyFile(src, filepath.Join(dir, "no", "such", "dst")); err == nil {
		t.Error("expected error copying to missing directory")
	}
}
