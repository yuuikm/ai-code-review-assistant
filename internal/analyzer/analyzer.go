package analyzer

import (
	"strings"
)

// CodeChange represents a single code change in a file
type CodeChange struct {
	FilePath    string
	OldPath     string
	NewPath     string
	Diff        string
	AddedLines   []string
	RemovedLines []string
	Language     string
}

// AnalysisResult represents the result of code analysis
type AnalysisResult struct {
	Changes      []CodeChange
	TotalAdded   int
	TotalRemoved int
	FilesChanged int
	Languages    map[string]int
}

// Analyzer performs static code analysis
type Analyzer struct {
	config Config
}

// Config holds analyzer configuration
type Config struct {
	SupportedLanguages []string
	MaxFilesAnalyzed   int
}

// NewAnalyzer creates a new code analyzer
func NewAnalyzer(cfg Config) *Analyzer {
	return &Analyzer{
		config: cfg,
	}
}

// AnalyzeDiff analyzes the diff from a merge request
func (a *Analyzer) AnalyzeDiff(diff string) (*AnalysisResult, error) {
	// TODO: Implement proper diff parsing
	// This is a placeholder implementation
	
	result := &AnalysisResult{
		Changes:   make([]CodeChange, 0),
		Languages: make(map[string]int),
	}

	// Parse diff into individual file changes
	// Count added/removed lines
	// Detect programming languages
	// Extract code snippets

	return result, nil
}

// DetectLanguage attempts to detect the programming language from file extension
func DetectLanguage(filepath string) string {
	ext := filepath[strings.LastIndex(filepath, ".")+1:]
	
	languageMap := map[string]string{
		"go":   "Go",
		"py":   "Python",
		"js":   "JavaScript",
		"ts":   "TypeScript",
		"java": "Java",
		"rb":   "Ruby",
		"php":  "PHP",
		"cs":   "C#",
		"cpp":  "C++",
		"c":    "C",
	}

	if lang, ok := languageMap[ext]; ok {
		return lang
	}
	return "Unknown"
}

// IsSupportedLanguage checks if a language is supported for analysis
func (a *Analyzer) IsSupportedLanguage(language string) bool {
	for _, supported := range a.config.SupportedLanguages {
		if strings.EqualFold(supported, language) {
			return true
		}
	}
	return false
}
