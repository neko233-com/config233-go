package number

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestIntegerBoundariesAndNoise(t *testing.T) {
	for _, bits := range []int{8, 16, 32, 64} {
		limit := uint64(1) << (bits - 1)
		for _, v := range []int64{-int64(limit), int64(limit - 1)} {
			for _, suffix := range []string{"", ".0", "e0"} {
				text := strconv.FormatInt(v, 10) + suffix
				if got, err := ParseInt(text, bits); err != nil || got != v {
					t.Fatalf("int%d %q: %d %v", bits, text, got, err)
				}
			}
		}
		for _, text := range []string{strconv.FormatUint(limit, 10) + ".0", "-" + strconv.FormatUint(limit+1, 10) + "e0"} {
			if _, err := ParseInt(text, bits); err == nil {
				t.Fatalf("int%d accepted %s", bits, text)
			}
		}
	}
	for _, n := range []int64{-430150440, -16080, -1, 1, 4080, 197450, 430150440} {
		for _, direction := range []float64{math.Inf(-1), math.Inf(1)} {
			text := strconv.FormatFloat(math.Nextafter(float64(n), direction), 'g', -1, 64)
			if got, err := ParseInt(text, 64); err != nil || got != n {
				t.Errorf("noise %q: %d %v", text, got, err)
			}
		}
	}
	for _, text := range []string{"1e1000", "-0.000000000000000001", "1.0.0", "NaN", "∞", "1/1", "1_0.0", "0x10", "1" + strings.Repeat("0", 200) + ".0", "9007199254740992.00000001"} {
		if _, err := ParseInt(text, 64); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

func FuzzIntegerCell(f *testing.F) {
	for _, s := range []string{"0", "-1", "4.0800000000000005e3", "1e-999", "-9223372036854775808.0", "18446744073709551615", "1/2", "\x00"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		if n, err := ParseInt(text, 64); err == nil {
			if again, e := ParseInt(strconv.FormatInt(n, 10), 64); e != nil || again != n {
				t.Fatal("signed result failed round trip")
			}
			if u, e := ParseUint(text, 64); e == nil && (n < 0 || uint64(n) != u) {
				t.Fatal("inconsistent signed and unsigned result")
			}
		}
	})
}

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
