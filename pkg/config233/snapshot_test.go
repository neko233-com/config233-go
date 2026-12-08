package config233

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type SnapshotFixture struct {
	Id    int `json:"id"`
	Value int `json:"value"`
}

func writeSnapshotFixture(t *testing.T, directory, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, name), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotFailurePreservesAllTablesAndTimestamp(t *testing.T) {
	directory := t.TempDir()
	cm := NewIndependentConfigManager233(directory)
	cm.RegisterType(reflect.TypeOf(SnapshotFixture{}))
	writeSnapshotFixture(t, directory, "SnapshotFixture.json", `[{"id":1,"value":10}]`)
	if err := cm.LoadAllConfigs(); err != nil {
		t.Fatal(err)
	}
	oldTime := cm.GetLastLoadTimeMs()
	writeSnapshotFixture(t, directory, "SnapshotFixture.json", `[{"id":1,"value":20}]`)
	writeSnapshotFixture(t, directory, "Broken.json", `{broken`)
	if err := cm.LoadAllConfigs(); err == nil {
		t.Fatal("broken snapshot accepted")
	}
	item, ok := cm.GetConfigById[SnapshotFixture](1)
	if !ok || item.Value != 10 || cm.GetLastLoadTimeMs() != oldTime {
		t.Fatal("failed reload changed live state")
	}
}

func TestSnapshotPrepareIsIsolatedAndCommitRemovesDeletedTables(t *testing.T) {
	one, two := t.TempDir(), t.TempDir()
	cm := NewIndependentConfigManager233(one)
	cm.RegisterType(reflect.TypeOf(SnapshotFixture{}))
	writeSnapshotFixture(t, one, "SnapshotFixture.json", `[{"id":1,"value":10}]`)
	writeSnapshotFixture(t, one, "Deleted.json", `[{"id":2}]`)
	writeSnapshotFixture(t, two, "SnapshotFixture.json", `[{"id":1,"value":20}]`)
	if err := cm.LoadAllConfigs(); err != nil {
		t.Fatal(err)
	}
	snapshot, err := cm.PrepareConfigSnapshot(two)
	if err != nil {
		t.Fatal(err)
	}
	old, _ := cm.GetConfigById[SnapshotFixture](1)
	next, _ := snapshot.View().GetConfigById[SnapshotFixture](1)
	if old.Value != 10 || next.Value != 20 {
		t.Fatal("candidate is not isolated")
	}
	if err := cm.CommitConfigSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	if cm.GetConfigCount("Deleted") != 0 {
		t.Fatal("deleted table retained")
	}
	if err := cm.CommitConfigSnapshot(snapshot); err == nil {
		t.Fatal("duplicate commit accepted")
	}
}

func TestSnapshotRejectsTypedConversionAndStaleCandidate(t *testing.T) {
	directory := t.TempDir()
	cm := NewIndependentConfigManager233(directory)
	cm.RegisterType(reflect.TypeOf(SnapshotFixture{}))
	writeSnapshotFixture(t, directory, "SnapshotFixture.json", `[{"id":1,"value":"invalid"}]`)
	if _, err := cm.PrepareConfigSnapshot(directory); err == nil {
		t.Fatal("invalid integer accepted")
	}
	writeSnapshotFixture(t, directory, "SnapshotFixture.json", `[{"id":1,"value":1}]`)
	one, err := cm.PrepareConfigSnapshot(directory)
	if err != nil {
		t.Fatal(err)
	}
	two, err := cm.PrepareConfigSnapshot(directory)
	if err != nil {
		t.Fatal(err)
	}
	if err := cm.CommitConfigSnapshot(one); err != nil {
		t.Fatal(err)
	}
	if err := cm.CommitConfigSnapshot(two); err == nil {
		t.Fatal("stale snapshot accepted")
	}
}

func TestSnapshotCorruptExcelDoesNotPanicOrCommit(t *testing.T) {
	directory := t.TempDir()
	cm := NewIndependentConfigManager233(directory)
	writeSnapshotFixture(t, directory, "Broken.xlsx", "not excel")
	if err := cm.LoadAllConfigs(); err == nil {
		t.Fatal("corrupt Excel accepted")
	}
	if cm.GetLastLoadTimeMs() != 0 {
		t.Fatal("failed first load recorded success")
	}
}

func TestSnapshotRejectsDuplicateNamesAcrossDirectories(t *testing.T) {
	directory := t.TempDir()
	if err := os.Mkdir(filepath.Join(directory, "other"), 0700); err != nil {
		t.Fatal(err)
	}
	writeSnapshotFixture(t, directory, "Same.json", `[]`)
	writeSnapshotFixture(t, filepath.Join(directory, "other"), "Same.json", `[]`)
	cm := NewIndependentConfigManager233(directory)
	if err := cm.LoadAllConfigs(); err == nil {
		t.Fatal("duplicate table name accepted")
	}
}

func TestReloadDoesNotHoldReadLockDuringCommit(t *testing.T) {
	cm := NewIndependentConfigManager233(t.TempDir())
	if err := cm.Reload(); err != nil {
		t.Fatal(err)
	}
}

func TestConfigChangesAreAtomicAndOnlyNotifyChangedTables(t *testing.T) {
	dir := t.TempDir()
	writeSnapshotFixture(t, dir, "SnapshotFixture.json", `[{"id":1,"value":10}]`)
	writeSnapshotFixture(t, dir, "Other.json", `[{"id":2}]`)
	cm := NewIndependentConfigManager233(dir)
	cm.RegisterType(reflect.TypeOf(SnapshotFixture{}))
	if err := cm.LoadAllConfigs(); err != nil {
		t.Fatal(err)
	}
	observer := newMockBusinessManager()
	cm.RegisterBusinessManager(observer)
	writeSnapshotFixture(t, dir, "SnapshotFixture.json", `[{"id":1,"value":20}]`)
	writeSnapshotFixture(t, dir, "Other.json", `{broken`)
	candidate, err := cm.PrepareConfigChanges(dir, []string{"SnapshotFixture"})
	if err != nil {
		t.Fatal(err)
	}
	if err = cm.CommitConfigSnapshot(candidate); err != nil {
		t.Fatal(err)
	}
	item, _ := cm.GetConfigById[SnapshotFixture](1)
	if item.Value != 20 || cm.GetConfigCount("Other") != 1 {
		t.Fatal("changed or unchanged table has wrong state")
	}
	if !reflect.DeepEqual(observer.receivedConfigNames, [][]string{{"SnapshotFixture"}}) {
		t.Fatalf("unexpected notifications: %v", observer.receivedConfigNames)
	}
	writeSnapshotFixture(t, dir, "SnapshotFixture.json", `[{"id":1,"value":30}]`)
	if _, err := cm.PrepareConfigChanges(dir, []string{"SnapshotFixture", "Other"}); err == nil {
		t.Fatal("invalid batch accepted")
	}
	item, _ = cm.GetConfigById[SnapshotFixture](1)
	if item.Value != 20 {
		t.Fatal("failed batch changed live configuration")
	}
	if err := os.Remove(filepath.Join(dir, "Other.json")); err != nil {
		t.Fatal(err)
	}
	candidate, err = cm.PrepareConfigChanges(dir, []string{"Other"})
	if err != nil {
		t.Fatal(err)
	}
	if err = cm.CommitConfigSnapshot(candidate); err != nil {
		t.Fatal(err)
	}
	if cm.GetConfigCount("Other") != 0 {
		t.Fatal("deleted table retained")
	}
}

func TestConfigChangesRejectStaleCandidates(t *testing.T) {
	dir := t.TempDir()
	writeSnapshotFixture(t, dir, "SnapshotFixture.json", `[{"id":1,"value":10}]`)
	cm := NewIndependentConfigManager233(dir)
	cm.RegisterType(reflect.TypeOf(SnapshotFixture{}))
	if err := cm.LoadAllConfigs(); err != nil {
		t.Fatal(err)
	}
	one, err := cm.PrepareConfigChanges(dir, []string{"SnapshotFixture"})
	if err != nil {
		t.Fatal(err)
	}
	two, err := cm.PrepareConfigChanges(dir, []string{"SnapshotFixture"})
	if err != nil {
		t.Fatal(err)
	}
	if err = cm.CommitConfigSnapshot(one); err != nil {
		t.Fatal(err)
	}
	if err = cm.CommitConfigSnapshot(two); err == nil {
		t.Fatal("stale incremental snapshot accepted")
	}
}
