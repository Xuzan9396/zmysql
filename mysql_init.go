package zmysql

import (
	"fmt"
	"log"
	"time"

	"github.com/Xuzan9396/zmysql/smysql"
	//_ "github.com/go-sql-driver/mysql"
	// 引入 MySQL 驱动
)

var mysql_client *smysql.MySQLClient

// Conn 创建并初始化全局MySQL客户端；为兼容旧程序，连接失败继续保持直接终止进程的历史语义。
func Conn(username, password, addr, dbName string, opts ...func(*smysql.MySQLClient)) error {
	if err := ConnWithError(username, password, addr, dbName, opts...); err != nil {
		log.Fatalf("数据库连接失败:%v", err)
		return err
	}
	return nil
}

// ConnWithError 创建并初始化全局MySQL客户端，并把连接失败交给调用方显式处理。
func ConnWithError(username, password, addr, dbName string, opts ...func(*smysql.MySQLClient)) error {
	client, err := smysql.Conn(username, password, addr, dbName, opts...)
	if err != nil {
		return err
	}
	mysql_client = client
	return nil
}

// 设置连接最大生命周期
func WithConnMaxLifetime(d time.Duration) func(*smysql.MySQLClient) {
	return smysql.WithConnMaxLifetime(d)
}

// 设置最大连接数
func WithMaxOpenConns(n int) func(*smysql.MySQLClient) {
	return smysql.WithMaxOpenConns(n)
}

// 设置最大空闲连接数
func WithMaxIdleConns(n int) func(*smysql.MySQLClient) {
	return smysql.WithMaxIdleConns(n)
}

// 设置时区
func WithLoc(loc string) func(*smysql.MySQLClient) {
	return smysql.WithLoc(loc)
}

// WithDebug 启用调试模式，打印 SQL 语句和参数
func WithDebug() func(*smysql.MySQLClient) {
	return smysql.WithDebug()
}

// Close 关闭数据库连接
func Close() error {
	if mysql_client == nil {
		return fmt.Errorf("zmysql全局客户端未初始化")
	}
	err := mysql_client.Close()
	if err == nil {
		mysql_client = nil
	}
	return err
}
