package config233

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"sync/atomic"
	"time"
)

// managerCache 将 ID 索引和列表作为同一个不可变版本发布。
type managerCache struct {
	idMap    map[string]map[string]interface{}
	sliceMap map[string][]interface{}
}

func newManagerCache() *managerCache {
	return &managerCache{idMap: make(map[string]map[string]interface{}), sliceMap: make(map[string][]interface{})}
}

// ConfigSnapshot 是完成解析、尚未激活的配置集；不启动监听、不修改全局单例。
// View 只用于提交前校验，不能写入配置对象或启动其文件监听。
type ConfigSnapshot struct {
	owner    *ConfigManager233
	base     *managerCache
	view     *ConfigManager233
	consumed atomic.Bool
}

// NewIndependentConfigManager233 创建独立管理器，适合夹具及发布前校验。
// 与废弃的 NewConfigManager233 不同，本函数不会重置全局实例。
func NewIndependentConfigManager233(configDir string) *ConfigManager233 {
	cm := &ConfigManager233{
		configs: make(map[string]interface{}), configMaps: make(map[string]map[string]interface{}),
		configDir: configDir, registeredTypes: make(map[string]reflect.Type),
	}
	cm.cacheState.Store(newManagerCache())
	return cm
}

// View 返回与线上状态隔离的候选视图，供业务使用强类型查询完成校验。
func (s *ConfigSnapshot) View() *ConfigManager233 { return s.view }

// PrepareConfigSnapshot 在隔离管理器中完整解析目录；任一文件失败均不改变线上状态。
func (cm *ConfigManager233) PrepareConfigSnapshot(directory string) (*ConfigSnapshot, error) {
	cm.mutex.RLock()
	if directory == "" {
		directory = cm.configDir
	}
	base := cm.cacheState.Load()
	cm.mutex.RUnlock()
	view := NewIndependentConfigManager233(directory)
	cm.registerTypeMu.RLock()
	for name, typ := range cm.registeredTypes {
		view.registeredTypes[name] = typ
	}
	cm.registerTypeMu.RUnlock()
	if err := view.loadFilesIntoStaging(); err != nil {
		return nil, err
	}
	return &ConfigSnapshot{owner: cm, base: base, view: view}, nil
}

// CommitConfigSnapshot 一次激活全量候选，包括被删除的表；过期候选和重复提交会被拒绝。
// 成功后才通知业务索引重建。生命周期回调应保持确定性且不得 panic。
func (cm *ConfigManager233) CommitConfigSnapshot(s *ConfigSnapshot) error {
	if s == nil || s.owner != cm {
		return errors.New("配置快照不属于当前管理器")
	}
	cm.reloadMu.Lock()
	defer cm.reloadMu.Unlock()
	if s.consumed.Load() || cm.cacheState.Load() != s.base {
		return errors.New("配置快照已提交或在准备后发生了其他更新")
	}
	cm.mutex.Lock()
	nameMap := make(map[string]bool)
	for name := range cm.configMaps {
		nameMap[name] = true
	}
	for name := range s.view.configMaps {
		nameMap[name] = true
	}
	cm.configs = s.view.configs
	cm.configMaps = s.view.configMaps
	cm.configDir = s.view.configDir
	cm.cacheState.Store(s.view.cacheState.Load())
	managers := append([]IBusinessConfigManager(nil), cm.businessManagers...)
	cm.mutex.Unlock()
	s.consumed.Store(true)
	cm.lastLoadTimeMs.Store(time.Now().UnixMilli())
	names := make([]string, 0, len(nameMap))
	for name := range nameMap {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) > 0 {
		for _, manager := range managers {
			manager.OnConfigLoadComplete(append([]string(nil), names...))
		}
	}
	if cm.isFirstLoadDone.CompareAndSwap(false, true) {
		for _, manager := range managers {
			manager.OnFirstAllConfigDone()
		}
	}
	if cm.isOpenWriteTempFile {
		for name, rows := range s.view.cacheState.Load().sliceMap {
			cm.ExportConfigToJSON(name, rows)
		}
	}
	return nil
}

// LoadAllConfigs 完整加载再提交；解析失败时保留全部旧配置及成功时间。
func (cm *ConfigManager233) LoadAllConfigs() error {
	cm.loadMu.Lock()
	defer cm.loadMu.Unlock()
	snapshot, err := cm.PrepareConfigSnapshot("")
	if err != nil {
		return fmt.Errorf("完整配置加载失败: %w", err)
	}
	return cm.CommitConfigSnapshot(snapshot)
}
