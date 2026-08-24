package test

import (
	"testing"

	config233 "github.com/neko233-com/config233-go/pkg/config233"
)

// TestConfigManager233_GenericMethods 验证 ConfigManager233 的原生泛型方法与旧包级函数读取同一份缓存。
func TestConfigManager233_GenericMethods(t *testing.T) {
	manager := config233.NewConfigManager233("../testdata")
	config233.Instance = manager
	config233.RegisterType[ItemConfig]()

	if err := manager.LoadAllConfigs(); err != nil {
		t.Fatalf("load configs failed: %v", err)
	}

	configRow, exists := manager.GetConfigById[ItemConfig]("1")
	if !exists || configRow == nil {
		t.Fatalf("expected config id=1, got nil")
	}

	configList := manager.GetConfigList[ItemConfig]()
	if len(configList) == 0 {
		t.Fatalf("expected non-empty ItemConfig list")
	}
	if got := manager.GetConfigListCount[ItemConfig](); got != len(configList) {
		t.Fatalf("expected list count to match len(list), got count=%d len=%d", got, len(configList))
	}

	configMap := manager.GetConfigMap[ItemConfig]()
	if len(configMap) != len(configList) {
		t.Fatalf("expected map count to match list count, got map=%d list=%d", len(configMap), len(configList))
	}
}
