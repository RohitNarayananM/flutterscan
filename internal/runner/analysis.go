package runner

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"flutterscan/internal/types"

	"gopkg.in/yaml.v3"
)

type AnalysisRunner struct {
	rulesDir       string
	inputPath      string
	ignoreComments bool
	scanYaml       bool
	scanXml        bool
}

func NewAnalysisRunner(rulesDir, inputPath string, ignoreComments, scanYaml, scanXml bool) *AnalysisRunner {
	return &AnalysisRunner{
		rulesDir:       rulesDir,
		inputPath:      inputPath,
		ignoreComments: ignoreComments,
		scanYaml:       scanYaml,
		scanXml:        scanXml,
	}
}

func (sr *AnalysisRunner) Execute() (*types.AnalysisResult, error) {
	if err := sr.validateEnvironment(); err != nil {
		return nil, err
	}

	output, err := sr.runAnalysis()
	if err != nil {
		return nil, err
	}

	result, err := sr.parseResults(output)
	if err != nil {
		return nil, err
	}

	if sr.ignoreComments {
		result.Results = sr.filterIgnoredFindings(result.Results)
	}

	if sr.scanYaml {
		yamlFindings, err := sr.scanYamlFiles()
		if err != nil {
			fmt.Fprintf(os.Stderr, "⚠️  Warning: YAML scanning failed: %v\n", err)
		} else {
			result.Results = append(result.Results, yamlFindings...)
		}
	}

	if sr.scanXml {
		manifestFindings, err := sr.scanAndroidManifests()
		if err != nil {
			fmt.Fprintf(os.Stderr, "⚠️  Warning: Android manifest scanning failed: %v\n", err)
		} else {
			result.Results = append(result.Results, manifestFindings...)
		}
	}

	return result, nil
}

func (sr *AnalysisRunner) validateEnvironment() error {
    if _, err := exec.LookPath("opengrep"); err != nil {
		return fmt.Errorf("static analysis engine is not installed or not in PATH")
	}

	if _, err := os.Stat(sr.rulesDir); os.IsNotExist(err) {
		return fmt.Errorf("rules directory '%s' does not exist", sr.rulesDir)
	}

	if _, err := os.Stat(sr.inputPath); os.IsNotExist(err) {
		return fmt.Errorf("input path '%s' does not exist", sr.inputPath)
	}

	return nil
}

func (sr *AnalysisRunner) runAnalysis() ([]byte, error) {
    args := []string{
		"scan",
		"-f", sr.rulesDir,
		"--json",
		"--quiet",
		sr.inputPath,
	}

    cmd := exec.Command("opengrep", args...)
	output, err := cmd.Output()

	if err != nil && len(output) == 0 {
		return nil, fmt.Errorf("static analysis execution failed: %v", err)
	}

	return output, nil
}

func (sr *AnalysisRunner) parseResults(output []byte) (*types.AnalysisResult, error) {
	var result types.AnalysisResult
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("failed to parse analysis output: %v", err)
	}

	return &result, nil
}

func (sr *AnalysisRunner) filterIgnoredFindings(findings []types.Finding) []types.Finding {
	var filtered []types.Finding

	for _, finding := range findings {
		if !sr.shouldIgnoreFinding(finding) {
			filtered = append(filtered, finding)
		}
	}

	return filtered
}

func (sr *AnalysisRunner) shouldIgnoreFinding(finding types.Finding) bool {
	lines := finding.Extra.Lines

	return strings.Contains(lines, "flutterscan_ignore")
}

func (sr *AnalysisRunner) scanYamlFiles() ([]types.Finding, error) {
	var findings []types.Finding

	err := filepath.Walk(sr.inputPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".yml" || ext == ".yaml" {
			yamlFindings, err := sr.analyzeYamlFile(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "⚠️  Warning: Failed to analyze %s: %v\n", path, err)
				return nil
			}
			findings = append(findings, yamlFindings...)
		}

		return nil
	})

	return findings, err
}

func (sr *AnalysisRunner) scanAndroidManifests() ([]types.Finding, error) {
	var findings []types.Finding

	err := filepath.Walk(sr.inputPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		fileName := strings.ToLower(info.Name())
		if fileName == "androidmanifest.xml" || (strings.Contains(fileName, "manifest") && strings.HasSuffix(fileName, ".xml")) {
			manifestFindings, err := sr.analyzeAndroidManifestXML(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "⚠️  Warning: Failed to analyze %s: %v\n", path, err)
				return nil
			}
			findings = append(findings, manifestFindings...)
		}

		return nil
	})

	return findings, err
}

func (sr *AnalysisRunner) analyzeYamlFile(filePath string) ([]types.Finding, error) {
	var findings []types.Finding

	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var yamlContent interface{}
	if err := yaml.Unmarshal(content, &yamlContent); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %v", err)
	}

	fileName := strings.ToLower(filepath.Base(filePath))

	switch {
	case strings.Contains(fileName, "build") || strings.Contains(fileName, "gradle"):
		findings = append(findings, sr.analyzeBuildConfig(filePath, yamlContent)...)
	case strings.Contains(fileName, "firebase"):
		findings = append(findings, sr.analyzeFirebaseConfig(filePath, yamlContent)...)
	case strings.Contains(fileName, "docker") || strings.Contains(fileName, "compose"):
		findings = append(findings, sr.analyzeDockerConfig(filePath, yamlContent)...)
	default:
		findings = append(findings, sr.analyzeGenericYaml(filePath, yamlContent)...)
	}

	return findings, nil
}

type AndroidManifest struct {
	XMLName         xml.Name         `xml:"manifest"`
	Package         string           `xml:"package,attr"`
	Application     Application      `xml:"application"`
	UsesPermissions []UsesPermission `xml:"uses-permission"`
}

type Application struct {
	Name                  string     `xml:"name,attr"`
	Label                 string     `xml:"label,attr"`
	Icon                  string     `xml:"icon,attr"`
	Theme                 string     `xml:"theme,attr"`
	Debuggable            string     `xml:"debuggable,attr"`
	AllowBackup           string     `xml:"allowBackup,attr"`
	UsesCleartextTraffic  string     `xml:"usesCleartextTraffic,attr"`
	NetworkSecurityConfig string     `xml:"networkSecurityConfig,attr"`
	Activities            []Activity `xml:"activity"`
	Services              []Service  `xml:"service"`
	Receivers             []Receiver `xml:"receiver"`
	Providers             []Provider `xml:"provider"`
}

type UsesPermission struct {
	Name string `xml:"name,attr"`
}

type Activity struct {
	Name          string         `xml:"name,attr"`
	Exported      string         `xml:"exported,attr"`
	IntentFilters []IntentFilter `xml:"intent-filter"`
}

type Service struct {
	Name     string `xml:"name,attr"`
	Exported string `xml:"exported,attr"`
}

type Receiver struct {
	Name     string `xml:"name,attr"`
	Exported string `xml:"exported,attr"`
}

type Provider struct {
	Name        string `xml:"name,attr"`
	Exported    string `xml:"exported,attr"`
	Authorities string `xml:"authorities,attr"`
}

type IntentFilter struct {
	Actions    []Action   `xml:"action"`
	Categories []Category `xml:"category"`
	Data       []Data     `xml:"data"`
}

type Action struct {
	Name string `xml:"name,attr"`
}

type Category struct {
	Name string `xml:"name,attr"`
}

type Data struct {
	Scheme string `xml:"scheme,attr"`
	Host   string `xml:"host,attr"`
}

func (sr *AnalysisRunner) analyzeAndroidManifestXML(filePath string) ([]types.Finding, error) {
	var findings []types.Finding

	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var manifest AndroidManifest
	if err := xml.Unmarshal(content, &manifest); err != nil {
		return nil, fmt.Errorf("failed to parse Android manifest XML: %v", err)
	}

	lineFinder := sr.createXMLLineFinder(string(content))

	for _, permission := range manifest.UsesPermissions {
		if sr.isDangerousPermission(permission.Name) {
			line := lineFinder.findPermissionLine(permission.Name)
			lineContent := lineFinder.getLineContent(line)
			findings = append(findings, types.Finding{
				CheckID: "android-dangerous-permission",
				Path:    filePath,
				Start:   types.Position{Line: line, Col: 1, Offset: 0},
				End:     types.Position{Line: line, Col: 1, Offset: 0},
				Extra: types.Extra{
					Message:  fmt.Sprintf("Dangerous Android permission: %s", permission.Name),
					Severity: "WARNING",
					Lines:    lineContent,

					Metadata: types.Meta{
						Category:   "security",
						Subcat:     "permissions",
						Tech:       "android",
						Confidence: "high",
						Impact:     "medium",
						Source:     "flutterscan-android",
						Refs: []string{
							"https://developer.android.com/guide/topics/permissions/overview",
							"https://developer.android.com/training/permissions/requesting",
						},
					},
				},
			})
		}
	}

	app := manifest.Application

	if app.Debuggable == "true" {
		line := lineFinder.findAttributeLine("debuggable")
		lineContent := lineFinder.getLineContent(line)
		findings = append(findings, types.Finding{
			CheckID: "android-debug-enabled",
			Path:    filePath,
			Start:   types.Position{Line: line, Col: 1, Offset: 0},
			End:     types.Position{Line: line, Col: 1, Offset: 0},
			Extra: types.Extra{
				Message:  "Debug mode is enabled which can expose sensitive information in production",
				Severity: "ERROR",
				Lines:    lineContent,

				Metadata: types.Meta{
					Category:   "security",
					Subcat:     "configuration",
					Tech:       "android",
					Confidence: "high",
					Impact:     "high",
					Source:     "flutterscan-android",
					Refs: []string{
						"https://developer.android.com/guide/topics/manifest/application-element#debug",
						"https://owasp.org/www-project-mobile-top-10/2016-risks/m7-client-code-quality",
					},
				},
			},
		})
	}

	if app.AllowBackup == "true" {
		line := lineFinder.findAttributeLine("allowBackup")
		lineContent := lineFinder.getLineContent(line)
		findings = append(findings, types.Finding{
			CheckID: "android-allow-backup",
			Path:    filePath,
			Start:   types.Position{Line: line, Col: 1, Offset: 0},
			End:     types.Position{Line: line, Col: 1, Offset: 0},
			Extra: types.Extra{
				Message:  "Application backup is enabled which may expose sensitive data",
				Severity: "WARNING",
				Lines:    lineContent,

				Metadata: types.Meta{
					Category:   "security",
					Subcat:     "data-protection",
					Tech:       "android",
					Confidence: "high",
					Impact:     "medium",
					Source:     "flutterscan-android",
					Refs: []string{
						"https://developer.android.com/guide/topics/manifest/application-element#allowbackup",
						"https://owasp.org/www-project-mobile-top-10/2016-risks/m2-insecure-data-storage",
					},
				},
			},
		})
	}

	if app.UsesCleartextTraffic == "true" {
		line := lineFinder.findAttributeLine("usesCleartextTraffic")
		lineContent := lineFinder.getLineContent(line)
		findings = append(findings, types.Finding{
			CheckID: "android-cleartext-traffic",
			Path:    filePath,
			Start:   types.Position{Line: line, Col: 1, Offset: 0},
			End:     types.Position{Line: line, Col: 1, Offset: 0},
			Extra: types.Extra{
				Message:  "Cleartext HTTP traffic is allowed which can expose data in transit",
				Severity: "ERROR",
				Lines:    lineContent,
				Metadata: types.Meta{
					Category:   "security",
					Subcat:     "network-security",
					Tech:       "android",
					Confidence: "high",
					Impact:     "high",
					Source:     "flutterscan-android",
					Refs: []string{
						"https://developer.android.com/guide/topics/manifest/application-element#usesCleartextTraffic",
						"https://developer.android.com/training/articles/security-ssl",
					},
				},
			},
		})
	}

	for _, activity := range app.Activities {
		if activity.Exported == "true" && len(activity.IntentFilters) == 0 {
			line := lineFinder.findActivityLine(activity.Name)
			lineContent := lineFinder.getLineContent(line)
			findings = append(findings, types.Finding{
				CheckID: "android-exported-activity-no-intent-filter",
				Path:    filePath,
				Start:   types.Position{Line: line, Col: 1, Offset: 0},
				End:     types.Position{Line: line, Col: 1, Offset: 0},
				Extra: types.Extra{
					Message:  fmt.Sprintf("Activity %s is exported but has no intent filters", activity.Name),
					Severity: "WARNING",
					Lines:    lineContent,
					Metadata: types.Meta{
						Category:   "security",
						Subcat:     "component-exposure",
						Tech:       "android",
						Confidence: "medium",
						Impact:     "medium",
						Source:     "flutterscan-android",
						Refs: []string{
							"https://developer.android.com/guide/components/activities/intro-activities",
							"https://owasp.org/www-project-mobile-top-10/2016-risks/m6-insecure-authorization",
						},
					},
				},
			})
		}
	}

	for _, service := range app.Services {
		if service.Exported == "true" {
			line := lineFinder.findServiceLine(service.Name)
			lineContent := lineFinder.getLineContent(line)
			findings = append(findings, types.Finding{
				CheckID: "android-exported-service",
				Path:    filePath,
				Start:   types.Position{Line: line, Col: 1, Offset: 0},
				End:     types.Position{Line: line, Col: 1, Offset: 0},
				Extra: types.Extra{
					Message:  fmt.Sprintf("Service %s is exported and accessible to other apps", service.Name),
					Severity: "WARNING",
					Lines:    lineContent,
					Metadata: types.Meta{
						Category:   "security",
						Subcat:     "component-exposure",
						Tech:       "android",
						Confidence: "high",
						Impact:     "medium",
						Source:     "flutterscan-android",
						Refs: []string{
							"https://developer.android.com/guide/components/services",
							"https://owasp.org/www-project-mobile-top-10/2016-risks/m6-insecure-authorization",
						},
					},
				},
			})
		}
	}

	for _, receiver := range app.Receivers {
		if receiver.Exported == "true" {
			line := lineFinder.findReceiverLine(receiver.Name)
			lineContent := lineFinder.getLineContent(line)
			findings = append(findings, types.Finding{
				CheckID: "android-exported-receiver",
				Path:    filePath,
				Start:   types.Position{Line: line, Col: 1, Offset: 0},
				End:     types.Position{Line: line, Col: 1, Offset: 0},
				Extra: types.Extra{
					Message:  fmt.Sprintf("Broadcast receiver %s is exported and accessible to other apps", receiver.Name),
					Severity: "WARNING",
					Lines:    lineContent,
					Metadata: types.Meta{
						Category:   "security",
						Subcat:     "component-exposure",
						Tech:       "android",
						Confidence: "high",
						Impact:     "medium",
						Source:     "flutterscan-android",
						Refs: []string{
							"https://developer.android.com/guide/components/broadcasts",
							"https://owasp.org/www-project-mobile-top-10/2016-risks/m6-insecure-authorization",
						},
					},
				},
			})
		}
	}

	for _, provider := range app.Providers {
		if provider.Exported == "true" {
			line := lineFinder.findProviderLine(provider.Name)
			lineContent := lineFinder.getLineContent(line)
			findings = append(findings, types.Finding{
				CheckID: "android-exported-provider",
				Path:    filePath,
				Start:   types.Position{Line: line, Col: 1, Offset: 0},
				End:     types.Position{Line: line, Col: 1, Offset: 0},
				Extra: types.Extra{
					Message:  fmt.Sprintf("Content provider %s is exported and accessible to other apps", provider.Name),
					Severity: "ERROR",
					Lines:    lineContent,
					Metadata: types.Meta{
						Category:   "security",
						Subcat:     "component-exposure",
						Tech:       "android",
						Confidence: "high",
						Impact:     "high",
						Source:     "flutterscan-android",
						Refs: []string{
							"https://developer.android.com/guide/topics/providers/content-providers",
							"https://owasp.org/www-project-mobile-top-10/2016-risks/m6-insecure-authorization",
						},
					},
				},
			})
		}
	}

	return findings, nil
}

func (sr *AnalysisRunner) analyzeBuildConfig(filePath string, content interface{}) []types.Finding {
	var findings []types.Finding

	if config, ok := content.(map[string]interface{}); ok {
		if buildType, exists := config["buildTypes"]; exists {
			if buildTypes, ok := buildType.(map[string]interface{}); ok {
				if release, exists := buildTypes["release"]; exists {
					if releaseConfig, ok := release.(map[string]interface{}); ok {
						if debuggable, exists := releaseConfig["debuggable"]; exists {
							if debug, ok := debuggable.(bool); ok && debug {
								findings = append(findings, types.Finding{
									CheckID: "android-debug-in-release",
									Path:    filePath,
									Start:   types.Position{Line: 1, Col: 1, Offset: 0},
									End:     types.Position{Line: 1, Col: 1, Offset: 0},
									Extra: types.Extra{
										Message:  "Debug mode is enabled in release build",
										Severity: "ERROR",
										Lines:    "release:\n  debuggable: true",
									},
								})
							}
						}
					}
				}
			}
		}
	}

	return findings
}

func (sr *AnalysisRunner) analyzeGenericYaml(filePath string, content interface{}) []types.Finding {
	var findings []types.Finding

	yamlBytes, err := yaml.Marshal(content)
	if err != nil {
		return findings
	}

	yamlStr := string(yamlBytes)

	if strings.Contains(yamlStr, "password:") {
		findings = append(findings, types.Finding{
			CheckID: "yaml-hardcoded-secret",
			Path:    filePath,
			Start:   types.Position{Line: 1, Col: 1, Offset: 0},
			End:     types.Position{Line: 1, Col: 1, Offset: 0},
			Extra: types.Extra{
				Message:  "Potential hardcoded secret detected in YAML file",
				Severity: "WARNING",
				Lines:    "Sensitive data found in configuration",
			},
		})
	}

	return findings
}

func (sr *AnalysisRunner) analyzeFirebaseConfig(filePath string, content interface{}) []types.Finding {
	var findings []types.Finding

	if config, ok := content.(map[string]interface{}); ok {
		if rules, exists := config["rules"]; exists {
			if rulesMap, ok := rules.(map[string]interface{}); ok {
				if read, exists := rulesMap["read"]; exists {
					if readVal, ok := read.(bool); ok && readVal {
						findings = append(findings, types.Finding{
							CheckID: "firebase-insecure-read-rules",
							Path:    filePath,
							Start:   types.Position{Line: 1, Col: 1, Offset: 0},
							End:     types.Position{Line: 1, Col: 1, Offset: 0},
							Extra: types.Extra{
								Message:  "Firebase rules allow unrestricted read access",
								Severity: "ERROR",
								Lines:    "rules:\n  read: true",
							},
						})
					}
				}
				if write, exists := rulesMap["write"]; exists {
					if writeVal, ok := write.(bool); ok && writeVal {
						findings = append(findings, types.Finding{
							CheckID: "firebase-insecure-write-rules",
							Path:    filePath,
							Start:   types.Position{Line: 1, Col: 1, Offset: 0},
							End:     types.Position{Line: 1, Col: 1, Offset: 0},
							Extra: types.Extra{
								Message:  "Firebase rules allow unrestricted write access",
								Severity: "ERROR",
								Lines:    "rules:\n  write: true",
							},
						})
					}
				}
			}
		}

		if projectId, exists := config["project_id"]; exists {
			if projectStr, ok := projectId.(string); ok && len(projectStr) > 0 {
				findings = append(findings, types.Finding{
					CheckID: "firebase-hardcoded-project-id",
					Path:    filePath,
					Start:   types.Position{Line: 1, Col: 1, Offset: 0},
					End:     types.Position{Line: 1, Col: 1, Offset: 0},
					Extra: types.Extra{
						Message:  "Firebase project ID is hardcoded in configuration",
						Severity: "INFO",
						Lines:    fmt.Sprintf("project_id: %s", projectStr),
					},
				})
			}
		}
	}

	return findings
}

func (sr *AnalysisRunner) analyzeDockerConfig(filePath string, content interface{}) []types.Finding {
	var findings []types.Finding

	if config, ok := content.(map[string]interface{}); ok {
		if services, exists := config["services"]; exists {
			if servicesMap, ok := services.(map[string]interface{}); ok {
				for serviceName, service := range servicesMap {
					if serviceConfig, ok := service.(map[string]interface{}); ok {
						if privileged, exists := serviceConfig["privileged"]; exists {
							if privVal, ok := privileged.(bool); ok && privVal {
								findings = append(findings, types.Finding{
									CheckID: "docker-privileged-container",
									Path:    filePath,
									Start:   types.Position{Line: 1, Col: 1, Offset: 0},
									End:     types.Position{Line: 1, Col: 1, Offset: 0},
									Extra: types.Extra{
										Message:  fmt.Sprintf("Container '%s' runs in privileged mode", serviceName),
										Severity: "ERROR",
										Lines:    fmt.Sprintf("services:\n  %s:\n    privileged: true", serviceName),
									},
								})
							}
						}

						if user, exists := serviceConfig["user"]; exists {
							if userStr, ok := user.(string); ok && (userStr == "root" || userStr == "0") {
								findings = append(findings, types.Finding{
									CheckID: "docker-root-user",
									Path:    filePath,
									Start:   types.Position{Line: 1, Col: 1, Offset: 0},
									End:     types.Position{Line: 1, Col: 1, Offset: 0},
									Extra: types.Extra{
										Message:  fmt.Sprintf("Container '%s' runs as root user", serviceName),
										Severity: "WARNING",
										Lines:    fmt.Sprintf("services:\n  %s:\n    user: %s", serviceName, userStr),
									},
								})
							}
						}
					}
				}
			}
		}
	}

	return findings
}

func (sr *AnalysisRunner) isDangerousPermission(permission string) bool {
	dangerousPermissions := map[string]bool{
		"android.permission.WRITE_EXTERNAL_STORAGE": true,
		"android.permission.READ_EXTERNAL_STORAGE":  true,
		"android.permission.CAMERA":                 true,
		"android.permission.RECORD_AUDIO":           true,
		"android.permission.ACCESS_FINE_LOCATION":   true,
		"android.permission.READ_CONTACTS":          true,
		"android.permission.WRITE_CONTACTS":         true,
		"android.permission.READ_SMS":               true,
		"android.permission.SEND_SMS":               true,
		"android.permission.CALL_PHONE":             true,
	}
	return dangerousPermissions[permission]
}

type XMLLineFinder struct {
	lines []string
}

func (sr *AnalysisRunner) createXMLLineFinder(content string) *XMLLineFinder {
	return &XMLLineFinder{
		lines: strings.Split(content, "\n"),
	}
}

func (xlf *XMLLineFinder) findPermissionLine(permissionName string) int {
	searchPattern := fmt.Sprintf("android:name=\"%s\"", permissionName)
	for i, line := range xlf.lines {
		if strings.Contains(line, "uses-permission") && strings.Contains(line, searchPattern) {
			return i + 1
		}
	}
	return 1
}

func (xlf *XMLLineFinder) findAttributeLine(attributeName string) int {
	searchPattern := fmt.Sprintf("android:%s=", attributeName)
	for i, line := range xlf.lines {
		if strings.Contains(line, searchPattern) {
			return i + 1
		}
	}
	return 1
}

func (xlf *XMLLineFinder) getLineContent(lineNum int) string {
	if lineNum <= 0 || lineNum > len(xlf.lines) {
		return ""
	}
	return strings.TrimSpace(xlf.lines[lineNum-1])
}

func (xlf *XMLLineFinder) findActivityLine(activityName string) int {
	searchPattern := fmt.Sprintf("android:name=\"%s\"", activityName)
	for i, line := range xlf.lines {
		if strings.Contains(line, "<activity") && strings.Contains(line, searchPattern) {
			return i + 1
		}
	}
	for i, line := range xlf.lines {
		if strings.Contains(line, "<activity") {
			for j := i; j < len(xlf.lines) && j < i+5; j++ {
				if strings.Contains(xlf.lines[j], searchPattern) {
					return i + 1
				}
			}
		}
	}
	return 1
}

func (xlf *XMLLineFinder) findServiceLine(serviceName string) int {
	searchPattern := fmt.Sprintf("android:name=\"%s\"", serviceName)
	for i, line := range xlf.lines {
		if strings.Contains(line, "<service") && strings.Contains(line, searchPattern) {
			return i + 1
		}
	}
	for i, line := range xlf.lines {
		if strings.Contains(line, "<service") {
			for j := i; j < len(xlf.lines) && j < i+5; j++ {
				if strings.Contains(xlf.lines[j], searchPattern) {
					return i + 1
				}
			}
		}
	}
	return 1
}

func (xlf *XMLLineFinder) findReceiverLine(receiverName string) int {
	searchPattern := fmt.Sprintf("android:name=\"%s\"", receiverName)
	for i, line := range xlf.lines {
		if strings.Contains(line, "<receiver") && strings.Contains(line, searchPattern) {
			return i + 1
		}
	}
	for i, line := range xlf.lines {
		if strings.Contains(line, "<receiver") {
			for j := i; j < len(xlf.lines) && j < i+5; j++ {
				if strings.Contains(xlf.lines[j], searchPattern) {
					return i + 1
				}
			}
		}
	}
	return 1
}

func (xlf *XMLLineFinder) findProviderLine(providerName string) int {
	searchPattern := fmt.Sprintf("android:name=\"%s\"", providerName)
	for i, line := range xlf.lines {
		if strings.Contains(line, "<provider") && strings.Contains(line, searchPattern) {
			return i + 1
		}
	}
	for i, line := range xlf.lines {
		if strings.Contains(line, "<provider") {
			for j := i; j < len(xlf.lines) && j < i+5; j++ {
				if strings.Contains(xlf.lines[j], searchPattern) {
					return i + 1
				}
			}
		}
	}
	return 1
}
