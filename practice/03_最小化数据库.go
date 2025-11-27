package main

import (
	"bitcask-go/data"
	"bitcask-go/fio"
	"bitcask-go/index"
	"fmt"
	"os"
)

// MiniDB 最小化的数据库实现
// 只包含最核心的 Put 和 Get 功能，帮助你理解数据库的基本原理
type MiniDB struct {
	dataFile *data.DataFile
	index    index.Indexer
}

// NewMiniDB 创建最小化数据库
func NewMiniDB(dir string) (*MiniDB, error) {
	os.MkdirAll(dir, os.ModePerm)

	// 打开数据文件
	dataFile, err := data.OpenDataFile(dir, 0, fio.StandardFIO)
	if err != nil {
		return nil, err
	}

	// 创建BTree索引
	btree := index.NewBTree()

	return &MiniDB{
		dataFile: dataFile,
		index:    btree,
	}, nil
}

// Put 写入数据
func (db *MiniDB) Put(key, value []byte) error {
	// 1. 编码LogRecord
	record := &data.LogRecord{
		Key:   key,
		Value: value,
		Type:  data.LogRecordNormal,
	}
	encBytes, _ := data.EncodeLogRecord(record)

	// 2. 写入文件（追加写入）
	offset := db.dataFile.WriteOff
	err := db.dataFile.Write(encBytes)
	if err != nil {
		return err
	}

	// 3. 更新内存索引
	pos := &data.LogRecordPos{
		Fid:    db.dataFile.FileId,
		Offset: offset,
		Size:   uint32(len(encBytes)),
	}
	db.index.Put(key, pos)

	fmt.Printf("[Put] key=%s, value=%s, 文件位置=%d, 大小=%d\n",
		key, value, offset, len(encBytes))

	return nil
}

// Get 读取数据
func (db *MiniDB) Get(key []byte) ([]byte, error) {
	// 1. 从内存索引查找位置
	pos := db.index.Get(key)
	if pos == nil {
		return nil, fmt.Errorf("key '%s' not found", key)
	}

	// 2. 从数据文件读取
	record, _, err := db.dataFile.ReadLogRecord(pos.Offset)
	if err != nil {
		return nil, err
	}

	fmt.Printf("[Get] key=%s, value=%s, 从位置=%d读取\n",
		key, record.Value, pos.Offset)

	return record.Value, nil
}

// Close 关闭数据库
func (db *MiniDB) Close() error {
	return db.dataFile.Close()
}

// 主函数：测试最小化数据库
func main() {
	fmt.Println("=== 最小化数据库测试 ===")
	fmt.Println()

	dir := "C:\\tmp\\mini-db"
	os.RemoveAll(dir) // 清空旧数据

	// 创建数据库
	db, err := NewMiniDB(dir)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// 测试写入
	fmt.Println("【测试写入】")
	db.Put([]byte("name"), []byte("张三"))
	db.Put([]byte("age"), []byte("25"))
	db.Put([]byte("city"), []byte("北京"))
	fmt.Println()

	// 测试读取
	fmt.Println("【测试读取】")
	name, _ := db.Get([]byte("name"))
	age, _ := db.Get([]byte("age"))
	city, _ := db.Get([]byte("city"))
	fmt.Println()

	// 显示结果
	fmt.Println("【结果】")
	fmt.Printf("name = %s\n", name)
	fmt.Printf("age = %s\n", age)
	fmt.Printf("city = %s\n", city)
	fmt.Println()

	// 测试读取不存在的key
	fmt.Println("【测试读取不存在的key】")
	_, err = db.Get([]byte("not-exist"))
	if err != nil {
		fmt.Printf("  错误（预期）: %v\n", err)
	}
	fmt.Println()

	fmt.Println("✅ 最小化数据库测试完成！")
	fmt.Printf("数据文件位置: %s\n", dir)
}

