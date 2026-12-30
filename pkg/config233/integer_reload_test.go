package config233

import (
	"github.com/xuri/excelize/v2"
	"math"
	"path/filepath"
	"reflect"
	"testing"
)

func TestTypedNumericConversions(t *testing.T) {
	for _, value := range []any{float64(12.5), float32(1.25), math.Inf(1), math.NaN(), float64(0x1p64)} {
		if _, err := toInt64(value); err == nil {
			t.Errorf("invalid signed: %v", value)
		}
		if _, err := toUint64(value); err == nil {
			t.Errorf("invalid unsigned: %v", value)
		}
	}
	if _, err := toInt64(uint64(math.MaxUint64)); err == nil {
		t.Error("uint64 overflow wrapped to int64")
	}
	if _, err := toInt64(float64(0x1p63)); err == nil {
		t.Error("float overflow wrapped to int64")
	}
	for _, value := range []any{int(-1), int8(-1), int16(-1), int32(-1), int64(-1), float64(-1)} {
		if _, err := toUint64(value); err == nil {
			t.Errorf("negative value wrapped: %v", value)
		}
	}
	if n, err := toInt64(math.Nextafter(16080, 0)); err != nil || n != 16080 {
		t.Fatalf("noise: %d %v", n, err)
	}
	if n, err := toInt64(float64(-0x1p63)); err != nil || n != math.MinInt64 {
		t.Fatalf("minimum: %d %v", n, err)
	}
	if n, err := toUint64(float64(0x1p63)); err != nil || n != 1<<63 {
		t.Fatalf("unsigned: %d %v", n, err)
	}
}

type IntegerSheet struct {
	Id       int
	Amount   int64
	Column   int32
	Unsigned uint16
	Label    string
}

func TestExcelIntegerSnapshotAndRollback(t *testing.T) {
	dir := t.TempDir()
	save := func(amount, column, unsigned string) {
		t.Helper()
		book := excelize.NewFile()
		defer book.Close()
		for cell, value := range map[string]string{
			"B4": "int", "C4": "long", "D4": "int", "E4": "long", "F4": "string",
			"B5": "id", "C5": "amount", "D5": "column", "E5": "unsigned", "F5": "label",
			"B6": "1.0", "C6": amount, "D6": column, "E6": unsigned, "F6": "001.00",
		} {
			if err := book.SetCellStr("Sheet1", cell, value); err != nil {
				t.Fatal(err)
			}
		}
		if err := book.SaveAs(filepath.Join(dir, "IntegerSheet.xlsx")); err != nil {
			t.Fatal(err)
		}
	}
	manager := NewIndependentConfigManager233(dir)
	manager.RegisterType(reflect.TypeOf(IntegerSheet{}))
	check := func(amount int64) {
		t.Helper()
		item, ok := manager.GetConfigById[IntegerSheet](1)
		if !ok || item.Amount != amount || item.Column != 16080 || item.Unsigned != 42 || item.Label != "001.00" {
			t.Fatalf("unexpected live row: %+v", item)
		}
	}
	save("4080.0000000000005", "16079.999999999998", "4.2e1")
	if err := manager.LoadAllConfigs(); err != nil {
		t.Fatal(err)
	}
	check(4080)
	save("9007199254740993.0", "16080", "42")
	change, err := manager.PrepareConfigChanges(dir, []string{"IntegerSheet"})
	if err != nil {
		t.Fatal(err)
	}
	check(4080)
	if err := manager.CommitConfigSnapshot(change); err != nil {
		t.Fatal(err)
	}
	check(9007199254740993)
	for _, bad := range [][3]string{{"12.5", "1", "1"}, {"9223372036854775808.0", "1", "1"}, {"1", "2147483648", "1"}, {"1", "1", "-1"}, {"1", "1", "65536"}} {
		save(bad[0], bad[1], bad[2])
		if _, err := manager.PrepareConfigChanges(dir, []string{"IntegerSheet"}); err == nil {
			t.Errorf("invalid update accepted: %v", bad)
		}
		check(9007199254740993)
	}
}
