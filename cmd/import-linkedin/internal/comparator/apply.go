// Package comparator handles comparison between LinkedIn data and current config.
package comparator

import (
	"fmt"
	"sort"
	"strings"

	"github.com/vagnerbarbosa/vagnerbarbosa.github.io/cmd/import-linkedin/internal/models"
)

// ApplyChanges applies all detected changes to the config.
func ApplyChanges(diff *Diff, config *models.ConfigPortfolio) error {
	if diff == nil || config == nil {
		return fmt.Errorf("diff and config cannot be nil")
	}

	// Apply experience changes
	if err := applyExperienceChanges(diff.Experiences, config); err != nil {
		return fmt.Errorf("failed to apply experience changes: %w", err)
	}

	// Apply education changes
	if err := applyEducationChanges(diff.Education, config); err != nil {
		return fmt.Errorf("failed to apply education changes: %w", err)
	}

	// Apply certification changes
	if err := applyCertificationChanges(diff.Certifications, config); err != nil {
		return fmt.Errorf("failed to apply certification changes: %w", err)
	}

	return nil
}

// applyExperienceChanges applies experience changes to the config.
func applyExperienceChanges(diff EntityDiff[models.Experience], config *models.ConfigPortfolio) error {
	currentMap := config.GetExperienceMap()

	for _, exp := range diff.Added {
		currentMap[exp.ID()] = exp
	}
	for _, pair := range diff.Modified {
		currentMap[pair.New.ID()] = mergeExperience(pair.Old, pair.New)
	}
	for _, exp := range diff.Removed {
		delete(currentMap, exp.ID())
	}

	config.Content.Experiences = make([]models.Experience, 0, len(currentMap))
	for _, exp := range currentMap {
		config.Content.Experiences = append(config.Content.Experiences, exp)
	}

	sort.Slice(config.Content.Experiences, func(i, j int) bool {
		return config.Content.Experiences[i].StartDate > config.Content.Experiences[j].StartDate
	})

	return nil
}

// applyEducationChanges applies education changes to the config.
func applyEducationChanges(diff EntityDiff[models.Education], config *models.ConfigPortfolio) error {
	currentMap := config.GetEducationMap()

	for _, edu := range diff.Added {
		currentMap[edu.ID()] = edu
	}
	for _, pair := range diff.Modified {
		currentMap[pair.New.ID()] = mergeEducation(pair.Old, pair.New)
	}
	for _, edu := range diff.Removed {
		delete(currentMap, edu.ID())
	}

	config.Content.Education = make([]models.Education, 0, len(currentMap))
	for _, edu := range currentMap {
		config.Content.Education = append(config.Content.Education, edu)
	}

	sort.Slice(config.Content.Education, func(i, j int) bool {
		return config.Content.Education[i].StartDate > config.Content.Education[j].StartDate
	})

	return nil
}

// applyCertificationChanges applies certification changes to the config.
func applyCertificationChanges(diff EntityDiff[models.Certification], config *models.ConfigPortfolio) error {
	currentMap := config.GetCertificationMap()

	for _, cert := range diff.Added {
		currentMap[cert.ID()] = cert
	}
	for _, pair := range diff.Modified {
		currentMap[pair.New.ID()] = pair.New
	}
	for _, cert := range diff.Removed {
		delete(currentMap, cert.ID())
	}

	config.Content.Certifications = make([]models.Certification, 0, len(currentMap))
	for _, cert := range currentMap {
		config.Content.Certifications = append(config.Content.Certifications, cert)
	}

	sort.Slice(config.Content.Certifications, func(i, j int) bool {
		return config.Content.Certifications[i].IssueDate > config.Content.Certifications[j].IssueDate
	})

	return nil
}

// mergeExperience merges a modified experience from LinkedIn (new) into the
// curated config entry (old). LinkedIn data only carries PT fields, so curated
// EN fields, tech stack and location are preserved from old whenever new does
// not provide them, and a curated PT description wins over the LinkedIn one.
// Dates come from new, with the EN variant derived from the PT date.
func mergeExperience(old, new models.Experience) models.Experience {
	merged := new
	if merged.TitleEN == "" {
		merged.TitleEN = old.TitleEN
	}
	if len(merged.DescriptionEN) == 0 {
		merged.DescriptionEN = old.DescriptionEN
	}
	if merged.TechStack == "" {
		merged.TechStack = old.TechStack
	}
	if merged.Location == "" {
		merged.Location = old.Location
	}
	if len(old.Description) > 0 {
		merged.Description = old.Description
	}
	merged.StartDateEN = mergedDateEN(old.StartDate, old.StartDateEN, new.StartDate)
	merged.EndDateEN = mergedDateEN(old.EndDate, old.EndDateEN, new.EndDate)
	return merged
}

// mergeEducation merges a modified education entry from LinkedIn (new) into
// the curated config entry (old), preserving the curated degree translation
// and description. Dates come from new, with the EN variant derived.
func mergeEducation(old, new models.Education) models.Education {
	merged := new
	if merged.DegreeEN == "" {
		merged.DegreeEN = old.DegreeEN
	}
	if len(old.Description) > 0 {
		merged.Description = old.Description
	}
	merged.StartDateEN = mergedDateEN(old.StartDate, old.StartDateEN, new.StartDate)
	merged.EndDateEN = mergedDateEN(old.EndDate, old.EndDateEN, new.EndDate)
	return merged
}

// mergedDateEN returns the EN variant of a merged date: the curated EN value
// when the PT date did not change, otherwise the EN translation of the new
// PT date.
func mergedDateEN(oldPT, oldEN, newPT string) string {
	if newPT == oldPT {
		return oldEN
	}
	return ptDateToEN(newPT)
}

// ptMonthToEN maps Portuguese month abbreviations that differ from English
// back to English. Abbreviations not listed (Jan, Mar, Jun, Jul, Nov) are
// identical in both languages and pass through unchanged.
var ptMonthToEN = map[string]string{
	"Fev": "Feb",
	"Abr": "Apr",
	"Mai": "May",
	"Ago": "Aug",
	"Set": "Sep",
	"Out": "Oct",
	"Dez": "Dec",
}

// ptDateToEN translates a Portuguese date ("Fev 2025", "Presente") to its
// English variant ("Feb 2025", "Present"). Year-only and empty dates are
// returned unchanged.
func ptDateToEN(date string) string {
	trimmed := strings.TrimSpace(date)
	if trimmed == "" {
		return date
	}
	if strings.EqualFold(trimmed, "Presente") {
		return "Present"
	}
	parts := strings.Fields(trimmed)
	if len(parts) == 2 {
		if enMonth, ok := ptMonthToEN[parts[0]]; ok {
			return enMonth + " " + parts[1]
		}
	}
	return date
}

// MergeConfigs merges LinkedIn data with existing config.
func MergeConfigs(linkedinData *models.ConfigPortfolio, existingConfig *models.ConfigPortfolio) *models.ConfigPortfolio {
	result := *existingConfig

	if len(linkedinData.Content.Experiences) > 0 {
		result.Content.Experiences = linkedinData.Content.Experiences
	}
	if len(linkedinData.Content.Education) > 0 {
		result.Content.Education = linkedinData.Content.Education
	}
	if len(linkedinData.Content.Certifications) > 0 {
		result.Content.Certifications = linkedinData.Content.Certifications
	}

	return &result
}

// ImportResult represents the result of an import operation.
type ImportResult struct {
	ExperiencesAdded       int
	ExperiencesModified    int
	ExperiencesRemoved     int
	EducationAdded         int
	EducationModified      int
	EducationRemoved       int
	CertificationsAdded    int
	CertificationsModified int
	CertificationsRemoved  int
}

// GetImportResult returns a summary of the import operation.
func GetImportResult(diff *Diff) ImportResult {
	return ImportResult{
		ExperiencesAdded:       len(diff.Experiences.Added),
		ExperiencesModified:    len(diff.Experiences.Modified),
		ExperiencesRemoved:     len(diff.Experiences.Removed),
		EducationAdded:         len(diff.Education.Added),
		EducationModified:      len(diff.Education.Modified),
		EducationRemoved:       len(diff.Education.Removed),
		CertificationsAdded:    len(diff.Certifications.Added),
		CertificationsModified: len(diff.Certifications.Modified),
		CertificationsRemoved:  len(diff.Certifications.Removed),
	}
}

// PrintImportResult prints a summary of the import operation.
func PrintImportResult(result ImportResult) {
	totalAdded := result.ExperiencesAdded + result.EducationAdded + result.CertificationsAdded
	totalModified := result.ExperiencesModified + result.EducationModified + result.CertificationsModified
	totalRemoved := result.ExperiencesRemoved + result.EducationRemoved + result.CertificationsRemoved

	fmt.Printf("\n✓ Importação concluída:\n")
	fmt.Printf("  %d adições, %d modificações, %d remoções\n",
		totalAdded, totalModified, totalRemoved)

	if result.ExperiencesAdded > 0 || result.ExperiencesModified > 0 || result.ExperiencesRemoved > 0 {
		fmt.Printf("  Experiências: %d adições, %d modificações, %d remoções\n",
			result.ExperiencesAdded, result.ExperiencesModified, result.ExperiencesRemoved)
	}

	if result.EducationAdded > 0 || result.EducationModified > 0 || result.EducationRemoved > 0 {
		fmt.Printf("  Educação: %d adições, %d modificações, %d remoções\n",
			result.EducationAdded, result.EducationModified, result.EducationRemoved)
	}

	if result.CertificationsAdded > 0 || result.CertificationsModified > 0 || result.CertificationsRemoved > 0 {
		fmt.Printf("  Certificações: %d adições, %d modificações, %d remoções\n",
			result.CertificationsAdded, result.CertificationsModified, result.CertificationsRemoved)
	}
}
