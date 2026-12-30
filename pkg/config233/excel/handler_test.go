package excel

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/neko233-com/config233-go/pkg/config233/dto"
	"github.com/xuri/excelize/v2"
)

func TestConvertValueTrimsTypedWhitespace(t *testing.T) {
	handler := &ExcelConfigHandler{}
	tests := []struct {
		value string
		kind  string
		want  interface{}
	}{
		{" 1446050 ", "int", 1446050},
		{" 1234.0000000000002 ", "int", 1234},
		{"2345.9999999999995", "long", int64(2346)},
		{"42.5", "long", "42.5"},
		{"42.0", "string", "42.0"},
		{"\t9223372036854775807 ", "long", int64(9223372036854775807)},
		{" 1.5 ", "float", float32(1.5)},
		{" 2.5 ", "double", float64(2.5)},
		{" true ", "bool", true},
		{" \t ", "int", ""},
		{" 1 2 ", "int", "1 2"},
		{" text ", "string", " text "},
	}
	for _, test := range tests {
		if got := handler.convertValue(test.value, test.kind); !reflect.DeepEqual(got, test.want) {
			t.Errorf("convertValue(%q, %q) = %#v, want %#v", test.value, test.kind, got, test.want)
		}
	}
}

func TestReadExcelTrimsFormattedNumericWhitespace(t *testing.T) {
	book := excelize.NewFile()
	t.Cleanup(func() { _ = book.Close() })
	for cell, value := range map[string]interface{}{
		"B3": "id", "C3": "weight", "B4": "int", "C4": "int",
		"B5": "id", "C5": "weight", "B6": 241, "C6": 1446050,
	} {
		if err := book.SetCellValue("Sheet1", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	format := `0" "`
	style, err := book.NewStyle(&excelize.Style{CustomNumFmt: &format})
	if err != nil {
		t.Fatal(err)
	}
	if err := book.SetCellStyle("Sheet1", "C6", "C6", style); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "ExampleConfig.xlsx")
	if err := book.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	if display, err := book.GetCellValue("Sheet1", "C6"); err != nil || display != "1446050 " {
		t.Fatalf("fixture must expose formatted trailing space: %q, %v", display, err)
	}
	handler := &ExcelConfigHandler{}
	result := handler.ReadToFrontEndDataList("ExampleConfig", path).(*dto.FrontEndConfigDto)
	if len(result.DataList) != 1 || result.DataList[0]["weight"] != 1446050 {
		t.Fatalf("formatted numeric value was not loaded as an integer: %#v", result.DataList)
	}
	var weight int
	handler.setFieldValue(reflect.ValueOf(&weight).Elem(), "1446050 ")
	if weight != 1446050 {
		t.Fatalf("typed field conversion did not trim formatted value: %d", weight)
	}
}
