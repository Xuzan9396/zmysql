package zmysql_test

import (
	"encoding/json"
	"fmt"
	"github.com/Xuzan9396/zmysql"
	"log"
	"math/rand"
	"testing"
	"time"
)

//	go test -list=".*" . 查询所有测试函数
//	go test -run="TestQuery" . 运行指定测试函数
//	go test -run="TestQuery" -v . 运行指定测试函数并显示详细信息
//
// 运行所有test函数
//
//	go test -v . 运行所有测试函数并显示详细信息
type MyTime struct {
	time.Time
}

// Custom MarshalJSON method to format time without timezone
func (t *MyTime) MarshalJSON() ([]byte, error) {
	// Format as "2006-01-02 15:04:05"
	return json.Marshal(t.Time.Format("2006-01-02 15:04:05"))
}

func (t *MyTime) ToString() string {
	// Format as "2006-01-02 15:04:05"
	return t.Time.Format("2006-01-02 15:04:05")
}

// 实现 sql.Scanner 接口，允许从数据库读取时间字段
func (t *MyTime) Scan(value interface{}) error {
	// 将数据库的值转化为 time.Time 类型
	v, ok := value.(time.Time)
	if !ok {
		return fmt.Errorf("failed to scan MyTime: %v", value)
	}
	t.Time = v
	return nil
}

type CityInfo struct {
	Name       string  `db:"city_name"`
	ID         int     `db:"id"`
	Latitude   float64 `db:"latitude"`
	Longitude  float64 `db:"longitude"`
	WikiDataId string  `db:"wikiDataId"`
	CreatedAt  MyTime  `json:"create_at" db:"created_at"`
}

// CityTest 对应cities_test表的结构体
type CityTest struct {
	ID          uint    `json:"id" db:"id"`
	Name        string  `json:"name" db:"name"`
	StateID     uint    `json:"state_id" db:"state_id"`
	StateCode   string  `json:"state_code" db:"state_code"`
	CountryID   uint    `json:"country_id" db:"country_id"`
	CountryCode string  `json:"country_code" db:"country_code"`
	Latitude    float64 `json:"latitude" db:"latitude"`
	Longitude   float64 `json:"longitude" db:"longitude"`
	Flag        int     `json:"flag" db:"flag"`
	WikiDataID  string  `json:"wikiDataId" db:"wikiDataId"`
}

// LastIDResult 用于接收last_id结果的结构体
type LastIDResult struct {
	LastID int64 `json:"last_id" db:"last_id"`
}

func TestQuery(t *testing.T) {
	// 创建 MySQL 客户端
	// 美国时区 America/New_York
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather", zmysql.WithLoc("America/New_York"), zmysql.WithDebug())
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	// 查询数据
	var cities []CityInfo
	err = zmysql.Find(&cities, "SELECT  name as city_name, latitude, longitude,created_at FROM cities WHERE id = ? limit 5", 7)
	if err != nil {
		log.Fatalf("error querying cities: %v", err)
	}
	// 输出每个城市的信息，时间格式化为 "2019-10-05 23:58:06" 格式
	for i, city := range cities {
		t.Log(i, city, city.WikiDataId == "")
	}

	resByte, _ := json.Marshal(cities)
	t.Log(string(resByte))
	t.Log("-----------------\n")
	var cityList []CityInfo
	err = findTest(&cityList)
	if err != nil {
		log.Fatalf("error querying cities: %v", err)
	}
	t.Log("长度", len(cityList))

}

func findTest(dest *[]CityInfo) error {
	return zmysql.Find(dest, "SELECT  name as city_name, latitude, longitude,created_at FROM cities WHERE id = ? limit 5", 1)
}

func TestFirst(t *testing.T) {
	// 创建 MySQL 客户端
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather")
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	type CityInfo struct {
		Name     string  `db:"city_name"`
		ID       int     `db:"id"`
		Latitude float64 `db:"latitude"`
		//Longitude  float64 `db:"longitude"`
		WikiDataId string `db:"wikiDataId"`
	}
	// 查询数据
	var cities CityInfo
	bools, err := zmysql.First(&cities, "SELECT  name as city_name,flag, latitude, longitude FROM cities WHERE id = ? limit 1", 7)
	if err != nil {
		log.Fatalf("error querying cities: %v", err)
	}

	if !bools {
		t.Log("没有数据")
		return
	}

	t.Log(cities.ID, cities.Name, cities.Latitude, cities.WikiDataId == "")
	resByte, _ := json.Marshal(cities)
	t.Log(string(resByte))
}

func TestMySQLClient_FindMultiple(t *testing.T) {
	// 创建 MySQL 客户端
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather")
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	type CityInfo struct {
		Name       string  `db:"name"`
		ID         int     `db:"id"`
		Haha       float64 `db:"haha"`
		Haha2      string  `db:"haha2"`
		Latitude   float64 `db:"latitude"`
		Longitude  float64 `db:"longitude"`
		WikiDataId string  `db:"wikiDataId"`
	}
	type Ming struct {
		Mingzi string `db:"mingzi"`
	}

	type Total struct {
		Total int `db:"total"`
	}
	// 查询数据
	var cities []CityInfo
	var mings Ming
	var total Total
	err = zmysql.FindMultipleProc([]any{
		&cities,
		&total,
		&mings,
	}, "Proc_FindMultiple")
	if err != nil {
		log.Fatalf("error querying cities: %v", err)
	}

	t.Log("长度", len(cities))

	for i, city := range cities {
		t.Log(i, city.ID, city.Name, city.WikiDataId == "", "haha:", city.Haha, "haha2:", city.Haha2)
	}
	t.Log(mings.Mingzi, total.Total)
}

func TestUpdate(t *testing.T) {
	// 创建 MySQL 客户端
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather", zmysql.WithDebug())
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	bools, err := zmysql.Exec("UPDATE cities SET created_at = ?,wikiDataId = ? WHERE id = ?", "2025-02-13 11:49:36", nil, 5)
	if err != nil {
		log.Fatalf("error updating cities: %v", err)
	}
	t.Log(bools)

	bools, err = zmysql.Exec("insert into cities (name, latitude, longitude, created_at,state_id,state_code,country_id,country_code) values (?, ?, ?, ?,?,?,?,?)", "test", 1.1, 1.1, "2025-02-13 11:49:36", 1, "223", 1, "zh")
	if err != nil {
		log.Fatalf("error updating cities: %v", err)
	}
	t.Log(bools)

}

func TestFindCol(t *testing.T) {
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather", zmysql.WithDebug())
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()
	var cityName string
	bools, err := zmysql.FirstCol(&cityName, "SELECT  name as city_name FROM cities WHERE id = ? limit 1", 7)
	if err != nil {
		log.Fatalf("error querying cities: %v", err)
	}
	if bools != true {
		t.Log("没有数据")
		return
	}
	t.Log(cityName)
}

func TestExecByte(t *testing.T) {
	// 创建 MySQL 客户端
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather", zmysql.WithLoc("America/New_York"), zmysql.WithDebug())
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	// 查询数据
	res, err := zmysql.ExecByte("SELECT  name as city_name,state_id, latitude, longitude,created_at FROM cities WHERE id = ? limit 2", zmysql.HAS_LIST, 10)
	if err != nil {
		log.Fatalf("error querying cities: %v", err)
	}

	t.Log(string(res))

	res, err = zmysql.ExecByte("SELECT  name as city_name,state_id, latitude, longitude,created_at FROM cities WHERE id = ? limit 2", zmysql.HAS_ONE, 10)
	if err != nil {
		log.Fatalf("error querying cities: %v", err)
	}

	t.Log(string(res))
}

func TestProcByte(t *testing.T) {
	// 创建 MySQL 客户端
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather", zmysql.WithLoc("America/New_York"), zmysql.WithDebug())
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	// 查询数据
	res, err := zmysql.ExecProcByte("Proc_ProcByte", zmysql.HAS_ONE, 5)
	if err != nil {
		log.Fatalf("error querying cities: %v", err)
	}

	t.Log(string(res))

	res, err = zmysql.ExecProcByte("Proc_ProcByte", zmysql.HAS_LIST, 5)
	if err != nil {
		log.Fatalf("error querying cities: %v", err)
	}

	t.Log(string(res))
}

func TestExecFindLastId(t *testing.T) {
	// 创建 MySQL 客户端
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather", zmysql.WithDebug())
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	// 测试插入数据并获取LastInsertId
	lastId, err := zmysql.ExecFindLastId("INSERT INTO cities_test (name, latitude, longitude, created_at, state_id, state_code, country_id, country_code) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		"test_city", 12.34, 56.78, "2025-02-13 12:00:00", 1, "TEST", 1, "TC")
	if err != nil {
		log.Fatalf("error inserting city: %v", err)
	}

	t.Logf("插入成功，LastInsertId: %d", lastId)

	// 验证插入的数据
	var city CityInfo
	found, err := zmysql.First(&city, "SELECT id, name as city_name, latitude, longitude, created_at FROM cities WHERE id = ?", lastId)
	if err != nil {
		log.Fatalf("error querying inserted city: %v", err)
	}

	if !found {
		t.Error("插入的数据未找到")
		return
	}

	t.Logf("验证数据: ID=%d, Name=%s, Latitude=%f, Longitude=%f", city.ID, city.Name, city.Latitude, city.Longitude)

}

// TestFirstColInt64 测试FirstColInt64方法
func TestFirstColInt64(t *testing.T) {
	// 创建 MySQL 客户端
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather", zmysql.WithDebug())
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	// 测试有数据的情况
	id, hasData, err := zmysql.FirstColInt64("SELECT id FROM cities WHERE id = ? LIMIT 1", 5)
	if err != nil {
		log.Fatalf("error querying city id: %v", err)
	}
	t.Logf("有数据测试 - id: %d, hasData: %t", id, hasData)

	// 测试无数据的情况
	id, hasData, err = zmysql.FirstColInt64("SELECT id FROM cities WHERE id = ? LIMIT 1", 999999)
	if err != nil {
		log.Fatalf("error querying non-existent city id: %v", err)
	}
	t.Logf("无数据测试 - id: %d, hasData: %t", id, hasData)

	// 测试NULL值的情况
	id, hasData, err = zmysql.FirstColInt64("SELECT NULL as id LIMIT 1")
	if err != nil {
		log.Fatalf("error querying null id: %v", err)
	}
	t.Logf("NULL值测试 - id: %d, hasData: %t", id, hasData)

	// 测试聚合函数
	count, hasData, err := zmysql.FirstColInt64("SELECT COUNT(*) FROM cities")
	if err != nil {
		log.Fatalf("error querying count: %v", err)
	}
	t.Logf("聚合函数测试 - count: %d, hasData: %t", count, hasData)
}

// TestFirstColString 测试FirstColString方法
func TestFirstColString(t *testing.T) {
	// 创建 MySQL 客户端
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather", zmysql.WithDebug())
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	// 测试有数据的情况
	name, hasData, err := zmysql.FirstColString("SELECT name FROM cities WHERE id = ? LIMIT 1", 5)
	if err != nil {
		log.Fatalf("error querying city name: %v", err)
	}
	t.Logf("有数据测试 - name: %s, hasData: %t", name, hasData)

	// 测试无数据的情况
	name, hasData, err = zmysql.FirstColString("SELECT name FROM cities WHERE id = ? LIMIT 1", 999999)
	if err != nil {
		log.Fatalf("error querying non-existent city name: %v", err)
	}
	t.Logf("无数据测试 - name: %s, hasData: %t", name, hasData)

	// 测试NULL值的情况
	name, hasData, err = zmysql.FirstColString("SELECT NULL as name LIMIT 1")
	if err != nil {
		log.Fatalf("error querying null name: %v", err)
	}
	t.Logf("NULL值测试 - name: %s, hasData: %t", name, hasData)

	// 测试空字符串
	name, hasData, err = zmysql.FirstColString("SELECT '' as name LIMIT 1")
	if err != nil {
		log.Fatalf("error querying empty string: %v", err)
	}
	t.Logf("空字符串测试 - name: '%s', hasData: %t", name, hasData)
}

// TestFirstColProcInt64 测试FirstColProcInt64方法
func TestFirstColProcInt64(t *testing.T) {
	// 创建 MySQL 客户端
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather", zmysql.WithDebug())
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	// 测试有数据的情况 - 假设存在名为 Proc_GetCityId 的存储过程
	id, hasData, err := zmysql.FirstColProcInt64("Proc_GetCityId", 6)
	if err != nil {
		t.Logf("存储过程不存在或执行失败: %v", err)
	} else {
		t.Logf("存储过程有数据测试 - id: %d, hasData: %t", id, hasData)
	}

	// 测试无数据的情况
	id, hasData, err = zmysql.FirstColProcInt64("Proc_GetCityId", 999999)
	if err != nil {
		t.Logf("存储过程不存在或执行失败: %v", err)
	} else {
		t.Logf("存储过程无数据测试 - id: %d, hasData: %t", id, hasData)
	}

	// 测试NULL值的情况 - 假设存在返回NULL的存储过程
	id, hasData, err = zmysql.FirstColProcInt64("Proc_GetNull")
	if err != nil {
		t.Logf("存储过程不存在或执行失败: %v", err)
	} else {
		t.Logf("存储过程NULL值测试 - id: %d, hasData: %t", id, hasData)
	}
}

// TestFirstColProcString 测试FirstColProcString方法
func TestFirstColProcString(t *testing.T) {
	// 创建 MySQL 客户端
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather", zmysql.WithDebug())
	if err != nil {
		log.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	// 测试有数据的情况 - 假设存在名为 Proc_GetCityName 的存储过程
	name, hasData, err := zmysql.FirstColProcString("Proc_GetCityName", 5)
	if err != nil {
		t.Logf("存储过程不存在或执行失败: %v", err)
	} else {
		t.Logf("存储过程有数据测试 - name: %s, hasData: %t", name, hasData)
	}

	// 测试无数据的情况
	name, hasData, err = zmysql.FirstColProcString("Proc_GetCityName", 999999)
	if err != nil {
		t.Logf("存储过程不存在或执行失败: %v", err)
	} else {
		t.Logf("存储过程无数据测试 - name: %s, hasData: %t", name, hasData)
	}

	// 测试NULL值的情况 - 假设存在返回NULL的存储过程
	name, hasData, err = zmysql.FirstColProcString("Proc_GetNullString")
	if err != nil {
		t.Logf("存储过程不存在或执行失败: %v", err)
	} else {
		t.Logf("存储过程NULL值测试 - name: %s, hasData: %t", name, hasData)
	}

	// 测试空字符串 - 假设存在返回空字符串的存储过程
	name, hasData, err = zmysql.FirstColProcString("Proc_GetEmptyString")
	if err != nil {
		t.Logf("存储过程不存在或执行失败: %v", err)
	} else {
		t.Logf("存储过程空字符串测试 - name: '%s', hasData: %t", name, hasData)
	}
}

// generateRandomCityData 生成随机城市数据用于性能测试
func generateRandomCityData() (string, uint, string, uint, string, float64, float64, string) {
	timestamp := time.Now().UnixNano()
	name := fmt.Sprintf("BenchCity_%d", timestamp%100000) // 限制名称长度
	stateID := uint(rand.Intn(100) + 1)
	stateCode := fmt.Sprintf("S%d", stateID%100) // 确保不会太长
	countryID := uint(rand.Intn(50) + 1)
	countryCode := fmt.Sprintf("C%d", countryID)[0:2]  // 确保只有2个字符
	latitude := rand.Float64()*180 - 90                // -90 to 90
	longitude := rand.Float64()*360 - 180              // -180 to 180
	wikiDataID := fmt.Sprintf("Q%d", timestamp%100000) // 限制长度

	return name, stateID, stateCode, countryID, countryCode, latitude, longitude, wikiDataID
}

// Benchmark_StoredProcInsert 测试使用存储过程插入数据的性能
func Benchmark_StoredProcInsert(b *testing.B) {
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather")
	if err != nil {
		b.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		name, stateID, stateCode, countryID, countryCode, latitude, longitude, wikiDataID := generateRandomCityData()

		insertSQL := fmt.Sprintf(`INSERT INTO cities_test (name, state_id, state_code, country_id, country_code, latitude, longitude, flag, wikiDataId) 
			VALUES ('%s', %d, '%s', %d, '%s', %f, %f, 1, '%s')`,
			name, stateID, stateCode, countryID, countryCode, latitude, longitude, wikiDataID)

		// 使用存储过程执行插入并获取last_id
		resBytes, err := zmysql.ExecProcByte("Proc_Select_set_all_sql_last_id", zmysql.HAS_LIST, insertSQL)
		if err != nil {
			b.Errorf("Call Proc_Select_set_all_sql_last_id error: %v", err)
			return
		}

		var results []LastIDResult
		err = json.Unmarshal(resBytes, &results)
		if err != nil {
			b.Errorf("json.Unmarshal error: %v", err)
			return
		}
	}
}

// Benchmark_ZmysqlExecFindLastId 测试zmysql.ExecFindLastId方法的性能
func Benchmark_ZmysqlExecFindLastId(b *testing.B) {
	err := zmysql.Conn("root", "123456", "127.0.0.1:3326", "weather")
	if err != nil {
		b.Fatalf("failed to create MySQL client: %v", err)
	}
	defer zmysql.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		name, stateID, stateCode, countryID, countryCode, latitude, longitude, wikiDataID := generateRandomCityData()

		insertSQL := `INSERT INTO cities_test (name, state_id, state_code, country_id, country_code, latitude, longitude, flag, wikiDataId) 
			VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?)`

		_, err := zmysql.ExecFindLastId(insertSQL, name, stateID, stateCode, countryID, countryCode, latitude, longitude, wikiDataID)
		if err != nil {
			b.Errorf("ExecFindLastId error: %v", err)
			return
		}
	}
}
