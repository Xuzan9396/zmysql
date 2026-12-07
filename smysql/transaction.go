package smysql

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"strings"
)

// Tx 封装单个MySQL事务，并复用MySQLClient的结构体字段映射规则。
type Tx struct {
	tx     *sql.Tx
	client *MySQLClient
	ctx    context.Context
}

// Transaction 在一个事务中执行callback；成功自动提交，返回错误或panic时自动回滚。
func (client *MySQLClient) Transaction(ctx context.Context, callback func(*Tx) error) (err error) {
	if client == nil || client.DB == nil {
		return fmt.Errorf("zmysql事务客户端未初始化")
	}
	if callback == nil {
		return fmt.Errorf("zmysql事务回调不能为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	sqlTx, err := client.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开启zmysql事务失败: %w", err)
	}
	tx := &Tx{tx: sqlTx, client: client, ctx: ctx}

	defer func() {
		if panicValue := recover(); panicValue != nil {
			// panic场景必须先回滚再转换为error；panic本身是error时保留错误链，方便业务继续errors.Is/As排障。
			rollbackErr := sqlTx.Rollback()
			panicErr, isError := panicValue.(error)
			if rollbackErr != nil && rollbackErr != sql.ErrTxDone {
				if isError {
					err = fmt.Errorf("zmysql事务回调panic: %w；回滚失败: %v", panicErr, rollbackErr)
				} else {
					err = fmt.Errorf("zmysql事务回调panic: %v；回滚失败: %w", panicValue, rollbackErr)
				}
				return
			}
			if isError {
				err = fmt.Errorf("zmysql事务回调panic: %w", panicErr)
				return
			}
			err = fmt.Errorf("zmysql事务回调panic: %v", panicValue)
		}
	}()

	if callbackErr := callback(tx); callbackErr != nil {
		// 回调错误必须原样保留为错误链，业务层才能继续使用errors.Is判断具体原因。
		if rollbackErr := sqlTx.Rollback(); rollbackErr != nil && rollbackErr != sql.ErrTxDone {
			return fmt.Errorf("zmysql事务执行失败: %w；回滚失败: %v", callbackErr, rollbackErr)
		}
		return fmt.Errorf("zmysql事务执行失败: %w", callbackErr)
	}
	if err = sqlTx.Commit(); err != nil {
		return fmt.Errorf("提交zmysql事务失败: %w", err)
	}
	return nil
}

// Exec 在当前事务内执行增删改，并返回是否影响至少一行数据。
func (tx *Tx) Exec(query string, args ...any) (bool, error) {
	tx.client.debugLog(query, args...)
	result, err := tx.tx.ExecContext(tx.ctx, query, args...)
	if err != nil {
		return false, fmt.Errorf("执行zmysql事务SQL失败: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("读取zmysql事务影响行数失败: %w", err)
	}
	return rowsAffected > 0, nil
}

// Find 在当前事务内查询多行并映射到结构体切片。
func (tx *Tx) Find(dest any, query string, args ...any) error {
	tx.client.debugLog(query, args...)
	destValue := reflect.ValueOf(dest)
	if destValue.Kind() != reflect.Ptr || destValue.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("dest must be a pointer to a slice")
	}
	rows, err := tx.tx.QueryContext(tx.ctx, query, args...)
	if err != nil {
		return fmt.Errorf("执行zmysql事务查询失败: %w", err)
	}
	defer rows.Close()
	return tx.client.scanRows(rows, destValue, destValue.Elem().Type().Elem())
}

// FindProc 在当前事务内调用存储过程并映射多行结果。
func (tx *Tx) FindProc(dest any, procName string, args ...any) error {
	return tx.Find(dest, buildProcQuery(procName, len(args)), args...)
}

// First 在当前事务内查询第一行并映射到结构体。
func (tx *Tx) First(dest any, query string, args ...any) (bool, error) {
	tx.client.debugLog(query, args...)
	destValue := reflect.ValueOf(dest)
	if destValue.Kind() != reflect.Ptr || destValue.Elem().Kind() != reflect.Struct {
		return false, fmt.Errorf("dest must be a pointer to a struct")
	}
	rows, err := tx.tx.QueryContext(tx.ctx, query, args...)
	if err != nil {
		return false, fmt.Errorf("执行zmysql事务查询失败: %w", err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return false, fmt.Errorf("读取zmysql事务查询列失败: %w", err)
	}
	if !rows.Next() {
		return false, rows.Err()
	}
	return true, tx.scanStructRow(destValue.Elem(), columns, rows)
}

// FirstProc 在当前事务内调用存储过程并映射第一行结果。
func (tx *Tx) FirstProc(dest any, procName string, args ...any) (bool, error) {
	return tx.First(dest, buildProcQuery(procName, len(args)), args...)
}

// FirstCol 在当前事务内查询单列第一行并写入基础类型指针。
func (tx *Tx) FirstCol(dest any, query string, args ...any) (bool, error) {
	tx.client.debugLog(query, args...)
	destValue := reflect.ValueOf(dest)
	if destValue.Kind() != reflect.Ptr {
		return false, fmt.Errorf("dest must be a pointer to a basic type")
	}
	rows, err := tx.tx.QueryContext(tx.ctx, query, args...)
	if err != nil {
		return false, fmt.Errorf("执行zmysql事务单列查询失败: %w", err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return false, fmt.Errorf("读取zmysql事务单列失败: %w", err)
	}
	if len(columns) != 1 {
		return false, fmt.Errorf("expected a single column result, but got %d columns", len(columns))
	}
	if !rows.Next() {
		return false, rows.Err()
	}
	scanner := tx.client.createNullScanner(destValue.Elem().Type())
	if err = rows.Scan(scanner); err != nil {
		return false, fmt.Errorf("扫描zmysql事务单列失败: %w", err)
	}
	if err = tx.client.setFieldFromNullScanner(destValue.Elem(), scanner, destValue.Elem().Type()); err != nil {
		return false, fmt.Errorf("设置zmysql事务单列失败: %w", err)
	}
	return true, nil
}

// FirstColProc 在当前事务内调用存储过程并读取单列第一行。
func (tx *Tx) FirstColProc(dest any, procName string, args ...any) (bool, error) {
	return tx.FirstCol(dest, buildProcQuery(procName, len(args)), args...)
}

// scanStructRow 将当前结果行按db标签映射到结构体，确保事务内外字段规则一致。
func (tx *Tx) scanStructRow(destValue reflect.Value, columns []string, rows *sql.Rows) error {
	fieldsMapping := tx.client.getFieldsMapping(destValue.Type())
	scanDest := make([]any, len(columns))
	for index, column := range columns {
		if fieldIndex, ok := fieldsMapping[column]; ok {
			scanDest[index] = tx.client.createNullScanner(destValue.Type().Field(fieldIndex).Type)
		} else {
			scanDest[index] = &sql.NullString{}
		}
	}
	if err := rows.Scan(scanDest...); err != nil {
		return fmt.Errorf("扫描zmysql事务结果失败: %w", err)
	}
	for index, column := range columns {
		fieldIndex, ok := fieldsMapping[column]
		if !ok {
			continue
		}
		field := destValue.Field(fieldIndex)
		fieldType := destValue.Type().Field(fieldIndex).Type
		if err := tx.client.setFieldFromNullScanner(field, scanDest[index], fieldType); err != nil {
			return fmt.Errorf("设置zmysql事务字段%s失败: %w", column, err)
		}
	}
	return nil
}

// buildProcQuery 统一生成参数化CALL语句，过程名由代码常量提供，业务参数继续使用占位符。
func buildProcQuery(procName string, argCount int) string {
	placeholders := strings.TrimSuffix(strings.Repeat("?,", argCount), ",")
	return fmt.Sprintf("CALL `%s`(%s)", procName, placeholders)
}
