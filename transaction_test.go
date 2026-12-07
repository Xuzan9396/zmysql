package zmysql_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Xuzan9396/zmysql"
	"github.com/Xuzan9396/zmysql/smysql"
)

const transactionTestTable = "zmysql_transaction_test_40_19"

func transactionTestConfig(t *testing.T) (string, string, string, string) {
	t.Helper()
	address := os.Getenv("ZMYSQL_TEST_ADDR")
	username := os.Getenv("ZMYSQL_TEST_USER")
	password := os.Getenv("ZMYSQL_TEST_PASSWORD")
	database := os.Getenv("ZMYSQL_TEST_DATABASE")
	if address == "" || username == "" || database == "" {
		t.Fatal("缺少ZMYSQL_TEST_ADDR、ZMYSQL_TEST_USER或ZMYSQL_TEST_DATABASE")
	}
	return address, username, password, database
}

func prepareTransactionTable(t *testing.T, client *smysql.MySQLClient) {
	t.Helper()
	if _, err := client.Exec("DROP TABLE IF EXISTS " + transactionTestTable); err != nil {
		t.Fatalf("清理zmysql事务测试表失败: %v", err)
	}
	if _, err := client.Exec("CREATE TABLE " + transactionTestTable + " (id BIGINT PRIMARY KEY, note VARCHAR(64) NOT NULL) ENGINE=InnoDB"); err != nil {
		t.Fatalf("创建zmysql事务测试表失败: %v", err)
	}
	t.Cleanup(func() {
		if _, err := client.Exec("DROP TABLE IF EXISTS " + transactionTestTable); err != nil {
			t.Errorf("删除zmysql事务测试表失败: %v", err)
		}
	})
}

func rowCount(t *testing.T, client *smysql.MySQLClient, id int64) int64 {
	t.Helper()
	var count int64
	found, err := client.FirstCol(&count, "SELECT COUNT(*) FROM "+transactionTestTable+" WHERE id=?", id)
	if err != nil || !found {
		t.Fatalf("查询zmysql事务测试数据失败: id=%d found=%t err=%v", id, found, err)
	}
	return count
}

func TestTransactionCommitRollbackAndPanic(t *testing.T) {
	address, username, password, database := transactionTestConfig(t)
	client, err := smysql.Conn(username, password, address, database)
	if err != nil {
		t.Fatalf("连接zmysql事务测试数据库失败: %v", err)
	}
	// 先注册连接关闭，再注册测试表清理；Cleanup按后进先出执行，确保删表时连接仍然可用。
	t.Cleanup(func() {
		if closeErr := client.Close(); closeErr != nil {
			t.Errorf("关闭zmysql事务测试数据库失败: %v", closeErr)
		}
	})
	prepareTransactionTable(t, client)

	if err = client.Transaction(context.Background(), func(tx *smysql.Tx) error {
		_, execErr := tx.Exec("INSERT INTO "+transactionTestTable+"(id,note) VALUES(?,?)", 1, "commit")
		return execErr
	}); err != nil {
		t.Fatalf("提交事务失败: %v", err)
	}
	if count := rowCount(t, client, 1); count != 1 {
		t.Fatalf("提交事务未写入数据: count=%d", count)
	}

	expectedErr := errors.New("模拟业务失败")
	err = client.Transaction(context.Background(), func(tx *smysql.Tx) error {
		if _, execErr := tx.Exec("INSERT INTO "+transactionTestTable+"(id,note) VALUES(?,?)", 2, "rollback"); execErr != nil {
			return execErr
		}
		return expectedErr
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("事务回滚未保留原始错误: %v", err)
	}
	if count := rowCount(t, client, 2); count != 0 {
		t.Fatalf("返回error后事务未回滚: count=%d", count)
	}

	panicErr := errors.New("模拟事务panic")
	err = client.Transaction(context.Background(), func(tx *smysql.Tx) error {
		if _, execErr := tx.Exec("INSERT INTO "+transactionTestTable+"(id,note) VALUES(?,?)", 3, "panic"); execErr != nil {
			return execErr
		}
		panic(panicErr)
	})
	if err == nil || !strings.Contains(err.Error(), "模拟事务panic") || !errors.Is(err, panicErr) {
		t.Fatalf("事务panic未转换为保留错误链的error: %v", err)
	}
	if count := rowCount(t, client, 3); count != 0 {
		t.Fatalf("panic后事务未回滚: count=%d", count)
	}
}

func TestTransactionGlobalClient(t *testing.T) {
	address, username, password, database := transactionTestConfig(t)
	if err := zmysql.Conn(username, password, address, database); err != nil {
		t.Fatalf("初始化zmysql全局事务客户端失败: %v", err)
	}
	// 全局连接同样最后关闭，避免清理测试表时客户端已经被置空。
	t.Cleanup(func() {
		if closeErr := zmysql.Close(); closeErr != nil {
			t.Errorf("关闭zmysql全局事务客户端失败: %v", closeErr)
		}
	})

	id := int64(40_190_004)
	if _, err := zmysql.Exec("CREATE TABLE IF NOT EXISTS " + transactionTestTable + " (id BIGINT PRIMARY KEY, note VARCHAR(64) NOT NULL) ENGINE=InnoDB"); err != nil {
		t.Fatalf("创建zmysql全局事务测试表失败: %v", err)
	}
	t.Cleanup(func() {
		if _, err := zmysql.Exec("DROP TABLE IF EXISTS " + transactionTestTable); err != nil {
			t.Errorf("删除zmysql全局事务测试表失败: %v", err)
		}
	})
	if err := zmysql.Transaction(context.Background(), func(tx *zmysql.Tx) error {
		ok, execErr := tx.Exec("INSERT INTO "+transactionTestTable+"(id,note) VALUES(?,?)", id, fmt.Sprintf("v%d", id))
		if execErr != nil {
			return execErr
		}
		if !ok {
			return errors.New("全局事务写入未影响数据")
		}
		return nil
	}); err != nil {
		t.Fatalf("zmysql全局事务执行失败: %v", err)
	}
}
