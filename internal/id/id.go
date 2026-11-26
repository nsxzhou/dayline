// Package id 生成与校验 Entry / Attachment 的 UUIDv7。
//
// UUIDv7 同时具备唯一性与时间有序：同样按时间写入的两条记录，
// 主键顺序与创建顺序一致，为将来的同步留门。
package id

import (
	"fmt"

	"github.com/google/uuid"
)

// New 返回一个新的 UUIDv7 字符串。
func New() (string, error) {
	u, err := uuid.NewV7()
	if err != nil {
		return "", fmt.Errorf("id: 生成 UUIDv7: %w", err)
	}
	return u.String(), nil
}

// Valid 报告 s 是否是 UUIDv7。v4 等其他版本不算。
func Valid(s string) bool {
	u, err := uuid.Parse(s)
	return err == nil && u.Version() == 7
}
