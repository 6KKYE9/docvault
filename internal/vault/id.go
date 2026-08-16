package vault

import "errors"

// ErrEmptyTitle 是标题为空的错。
var ErrEmptyTitle = errors.New("标题不能为空")

// formatID 把自增序号编成可读 ID，比如 d1 d2。
func formatID(seq int64) string {
	return "d" + itoa(seq)
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
