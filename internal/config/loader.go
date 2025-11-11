package config

import (
	_ "embed"
	"fmt"
	"os"

	"flutterscan/internal/types"

	"gopkg.in/yaml.v3"
)

var defaultConfig string

type SecurityConfigLoader struct {
	config *types.SecurityRulesConfig
}

func NewSecurityConfigLoader() *SecurityConfigLoader {
	return &SecurityConfigLoader{}
}

func (loader *SecurityConfigLoader) LoadConfig(configPath string) error {
	var data []byte
	var err error

	if configPath != "" && fileExists(configPath) {
		data, err = os.ReadFile(configPath)
		if err != nil {
			return fmt.Errorf("failed to read config file %s: %w", configPath, err)
		}
	} else {
		data = []byte(defaultConfig)
	}

	var config types.SecurityRulesConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse config YAML: %w", err)
	}

	loader.config = &config
	return nil
}

func (loader *SecurityConfigLoader) GetSecurityRule(ruleID string) (*types.SecurityRule, error) {
	if loader.config == nil {
		return nil, fmt.Errorf("configuration not loaded")
	}

	if mappedID, exists := loader.config.RuleMappings[ruleID]; exists {
		ruleID = mappedID
	}

	rule := loader.findRuleByID(ruleID)
	if rule == nil {
		return nil, fmt.Errorf("rule not found: %s", ruleID)
	}

	return rule, nil
}

func (loader *SecurityConfigLoader) PopulateRuleMetadata(ruleID string, metadata types.Meta) {
	rule, err := loader.GetSecurityRule(ruleID)
	if err != nil {
		return
	}

	if rule.CVSSScore > 0 {
		metadata.CVSSScore = fmt.Sprintf("%.1f", rule.CVSSScore)
	}
	if rule.CWEID != "" {
		metadata.CWEID = rule.CWEID
	}
	if rule.OWASP != "" {
		metadata.OWASP = rule.OWASP
	}
	if rule.Remediation != "" {
		metadata.Remediation = rule.Remediation
	}
}

func (loader *SecurityConfigLoader) findRuleByID(ruleID string) *types.SecurityRule {
	config := loader.config

	componentRules := []types.SecurityRule{
		config.Android.Components.ExportedActivity,
		config.Android.Components.ExportedService,
		config.Android.Components.ExportedReceiver,
		config.Android.Components.ExportedProvider,
	}
	for _, rule := range componentRules {
		if rule.ID == ruleID {
			return &rule
		}
	}

	androidConfigRules := []types.SecurityRule{
		config.Android.Configuration.DebugEnabled,
		config.Android.Configuration.AllowBackup,
		config.Android.Configuration.CleartextTraffic,
	}
	for _, rule := range androidConfigRules {
		if rule.ID == ruleID {
			return &rule
		}
	}

	flutterRules := []types.SecurityRule{
		config.Flutter.HardcodedSecrets.APIKey,
		config.Flutter.HardcodedSecrets.Password,
		config.Flutter.HardcodedSecrets.PrivateKey,
		config.Flutter.Crypto.WeakEncryption,
		config.Flutter.Crypto.HardcodedCryptoKey,
	}
	for _, rule := range flutterRules {
		if rule.ID == ruleID {
			return &rule
		}
	}

	configRules := []types.SecurityRule{
		config.Config.YAMLSecrets.APIKey,
		config.Config.YAMLSecrets.Password,
		config.Config.YAMLSecrets.DatabaseURL,
	}
	for _, rule := range configRules {
		if rule.ID == ruleID {
			return &rule
		}
	}

	networkRules := []types.SecurityRule{
		config.Network.InsecureProtocols.HTTPURL,
	}
	for _, rule := range networkRules {
		if rule.ID == ruleID {
			return &rule
		}
	}

	return nil
}

func (loader *SecurityConfigLoader) GetCommonMessage(ruleID string) string {
	rule, err := loader.GetSecurityRule(ruleID)
	if err != nil {
		return ""
	}
	return rule.Description
}

func fileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}
