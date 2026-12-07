package zmysql

import (
	"context"
	"fmt"

	"github.com/Xuzan9396/zmysql/smysql"
)

// Tx 是全局客户端事务回调使用的事务对象。
type Tx = smysql.Tx

// Transaction 使用全局客户端执行回调式事务；客户端未初始化时返回明确错误。
func Transaction(ctx context.Context, callback func(*Tx) error) error {
	if mysql_client == nil {
		return fmt.Errorf("zmysql全局客户端未初始化")
	}
	return mysql_client.Transaction(ctx, callback)
}
