package detector

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"dasm-honeypot/pkg/models"
)

var patterns []models.AttackPattern

func init() {
	loadPatterns()
}

func loadPatterns() {
	// Try multiple paths
	paths := []string{
		filepath.Join("data", "attack_patterns.json"),
		filepath.Join("/app", "data", "attack_patterns.json"),
		"attack_patterns.json",
	}
	
	var data []byte
	var err error
	for _, path := range paths {
		data, err = os.ReadFile(path)
		if err == nil {
			break
		}
	}
	
	if err != nil {
		// Fallback to hardcoded patterns if file not found
		patterns = getDefaultPatterns()
		return
	}

	var dataStruct struct {
		SQLInjectionPatterns []models.AttackPattern `json:"sql_injection_patterns"`
	}
	if err := json.Unmarshal(data, &dataStruct); err == nil {
		patterns = dataStruct.SQLInjectionPatterns
	} else {
		patterns = getDefaultPatterns()
	}
}

func DetectSQLInjection(input string) *models.AttackPattern {
	input = strings.ToUpper(input)
	
	for _, pattern := range patterns {
		for _, keyword := range pattern.Keywords {
			if strings.Contains(input, strings.ToUpper(keyword)) {
				// Additional validation with regex for common patterns
				if matchesPattern(input, pattern) {
					return &pattern
				}
			}
		}
	}

	// Check for common SQL injection patterns
	if matchesCommonPatterns(input) {
		return &models.AttackPattern{
			Name:     "Generic SQL Injection",
			Category: "generic",
		}
	}

	return nil
}

func matchesPattern(input string, pattern models.AttackPattern) bool {
	// UNION-based
	if pattern.Category == "union" {
		matched, _ := regexp.MatchString(`(?i)UNION.*SELECT`, input)
		return matched
	}
	
	// Boolean-based
	if pattern.Category == "boolean" {
		matched, _ := regexp.MatchString(`(?i)(OR|AND).*['"]?1['"]?\s*=\s*['"]?1`, input)
		return matched
	}
	
	// Time-based
	if pattern.Category == "time" {
		matched, _ := regexp.MatchString(`(?i)(SLEEP|WAITFOR|DELAY|BENCHMARK|pg_sleep)`, input)
		return matched
	}
	
	// Error-based
	if pattern.Category == "error" {
		matched, _ := regexp.MatchString(`(?i)(extractvalue|updatexml|CONCAT|FLOOR|RAND)`, input)
		return matched
	}
	
	// Stacked queries
	if pattern.Category == "stacked" {
		matched, _ := regexp.MatchString(`(?i);\s*(DROP|INSERT|DELETE|UPDATE)`, input)
		return matched
	}
	
	// Comment-based
	if pattern.Category == "comment" {
		matched, _ := regexp.MatchString(`(?i)(/\*|\*/|--|#)`, input)
		return matched
	}
	
	return true
}

func matchesCommonPatterns(input string) bool {
	commonPatterns := []string{
		`(?i)['"]\s*(OR|AND)\s*['"]?1['"]?\s*=\s*['"]?1`,
		`(?i)UNION.*SELECT`,
		`(?i);\s*(DROP|INSERT|DELETE|UPDATE)`,
		`(?i)(SLEEP|WAITFOR|DELAY)`,
		`(?i)(/\*|\*/|--|#)`,
		`(?i)CHAR\(`,
		`(?i)0x[0-9A-F]+`,
	}
	
	for _, pattern := range commonPatterns {
		matched, _ := regexp.MatchString(pattern, input)
		if matched {
			return true
		}
	}
	
	return false
}

func getDefaultPatterns() []models.AttackPattern {
	return []models.AttackPattern{
		{
			ID:       1,
			Name:     "UNION-Based Injection",
			Category: "union",
			Keywords: []string{"UNION", "SELECT", "FROM"},
		},
		{
			ID:       2,
			Name:     "Boolean-Based Blind",
			Category: "boolean",
			Keywords: []string{"OR", "1=1", "'1'='1"},
		},
		{
			ID:       3,
			Name:     "Time-Based Blind",
			Category: "time",
			Keywords: []string{"SLEEP", "WAITFOR", "DELAY"},
		},
		{
			ID:       4,
			Name:     "Error-Based",
			Category: "error",
			Keywords: []string{"extractvalue", "updatexml"},
		},
		{
			ID:       5,
			Name:     "Stacked Queries",
			Category: "stacked",
			Keywords: []string{";", "DROP", "INSERT"},
		},
	}
}
