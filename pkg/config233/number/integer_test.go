package number

import "testing"

func TestSignedIntegers(t *testing.T) {
	for text, want := range map[string]int64{
		" 1234.0000000000002 ": 1234, "2345.9999999999995": 2346,
		"-12.000000000000002": -12, "1.50E+3": 1500, "012.00": 12, "0e-3": 0,
		"9007199254740993.0": 9007199254740993, "9223372036854775807": 9223372036854775807,
		"-9.223372036854775808e18": -9223372036854775808,
	} {
		if got, err := ParseInt(text, 64); err != nil || got != want {
			t.Errorf("%s: got %d, %v; want %d", text, got, err, want)
		}
	}
	for _, text := range []string{"-3.1", "1e-20", "0.99", "1.000001", "1.000000000000005", "10000000000000.01", "9007199254740993.1", "1e9999", "9223372036854775808.0", "NaN", "Inf", "1/2", "1_000.0", "0x1p2", ""} {
		if n, err := ParseInt(text, 64); err == nil {
			t.Errorf("unexpected conversion %s to %d", text, n)
		}
	}
	if _, err := ParseInt("2147483648.0", 32); err == nil {
		t.Error("int32 overflow")
	}
}

func TestUnsignedIntegers(t *testing.T) {
	if got, err := ParseUint("18446744073709551615.0", 64); err != nil || got != ^uint64(0) {
		t.Fatalf("uint64 max: %d %v", got, err)
	}
	for _, s := range []string{"-1.0", "256.0", "12.5"} {
		if _, err := ParseUint(s, 8); err == nil {
			t.Errorf("invalid uint8: %s", s)
		}
	}
}
