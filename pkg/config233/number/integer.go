// Package number 统一表格导出和配置加载的整数解析规则。
package number

import (
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// 十进制和科学计数法允许尾零。限制指数长度，避免异常输入展开超大整数。
var decimal = regexp.MustCompile("^[+-]?([0-9]+[.]?[0-9]*|[.][0-9]+)([eE][+-]?[0-9]{1,3})?$")

// ParseInt 保留普通整数字面量的精度和位宽。只对非整数写法检查 Excel 尾差。
func ParseInt(text string, bits int) (int64, error) {
	s := strings.TrimSpace(text)
	n, err := strconv.ParseInt(s, 10, bits)
	if err == nil {
		return n, nil
	}
	if normalized, ok := normalize(s); ok {
		return strconv.ParseInt(normalized, 10, bits)
	}
	return 0, err
}

// ParseUint 同样检查位宽，不将负值转为无符号数。
func ParseUint(text string, bits int) (uint64, error) {
	s := strings.TrimSpace(text)
	n, err := strconv.ParseUint(s, 10, bits)
	if err == nil {
		return n, nil
	}
	if !strings.HasPrefix(s, "-") {
		if normalized, ok := normalize(s); ok {
			return strconv.ParseUint(normalized, 10, bits)
		}
	}
	return 0, err
}

// 以十进制精确比较距离。允许约 15 位有效数字以后的误差，绝对误差上限 1e-7。
// 两条限制同时满足，防止把真实小数、大整数上的小数或非常小的非零值静默截断。
func normalize(s string) (string, bool) {
	if len(s) > 128 || !strings.ContainsAny(s, ".Ee") || !decimal.MatchString(s) {
		return "", false
	}
	value, ok := new(big.Rat).SetString(s)
	if !ok {
		return "", false
	}
	if value.IsInt() {
		return value.Num().String(), true
	}

	// 大于 2^53 的相邻整数无法用 Excel 浮点数区分，禁止在此范围做近似恢复。
	nearest, _ := new(big.Int).SetString(value.FloatString(0), 10)
	if nearest.BitLen() > 53 || nearest.Sign() == 0 {
		return "", false
	}
	delta := new(big.Rat).Sub(value, new(big.Rat).SetInt(nearest))
	delta.Abs(delta)
	if delta.Cmp(big.NewRat(1, 10_000_000)) > 0 ||
		delta.Cmp(big.NewRat(new(big.Int).Abs(nearest).Int64(), 1_000_000_000_000_000)) > 0 {
		return "", false
	}
	return nearest.String(), true
}
