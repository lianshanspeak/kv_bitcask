package main

import (
	"bitcask-go/data"
	"bitcask-go/fio"
	"fmt"
	"os"
)

// 这个程序帮助你理解数据文件的读写操作
func main() {
	// 创建临时目录
	dir := "C:\\tmp\\practice-fileio"
	os.MkdirAll(dir, os.ModePerm)
	defer os.RemoveAll(dir)

	fmt.Println("=== 理解文件读写 ===")
	fmt.Println()

	// 1. 打开数据文件
	fmt.Println("步骤1: 打开数据文件")
	dataFile, err := data.OpenDataFile(dir, 0, fio.StandardFIO)
	if err != nil {
		panic(err)
	}
	defer dataFile.Close()
	fmt.Printf("  文件ID: %d\n", dataFile.FileId)
	fmt.Printf("  当前写入位置: %d 字节\n", dataFile.WriteOff)
	fmt.Println()

	// 2. 写入第一条记录
	fmt.Println("步骤2: 写入第一条记录")
	rec1 := &data.LogRecord{
		Key:   []byte("name"),
		Value: []byte("张三"),
		Type:  data.LogRecordNormal,
	}
	enc1, size1 := data.EncodeLogRecord(rec1)
	err = dataFile.Write(enc1)
	if err != nil {
		panic(err)
	}
	fmt.Printf("  写入位置: %d 字节\n", 0)
	fmt.Printf("  数据大小: %d 字节\n", size1)
	fmt.Printf("  当前写入位置: %d 字节\n", dataFile.WriteOff)
	fmt.Println()

	// 3. 写入第二条记录
	fmt.Println("步骤3: 写入第二条记录")
	rec2 := &data.LogRecord{
		Key:   []byte("age"),
		Value: []byte("25"),
		Type:  data.LogRecordNormal,
	}
	enc2, size2 := data.EncodeLogRecord(rec2)
	err = dataFile.Write(enc2)
	if err != nil {
		panic(err)
	}
	fmt.Printf("  写入位置: %d 字节\n", size1)
	fmt.Printf("  数据大小: %d 字节\n", size2)
	fmt.Printf("  当前写入位置: %d 字节\n", dataFile.WriteOff)
	fmt.Println()

	// 4. 读取第一条记录
	fmt.Println("步骤4: 从位置0读取第一条记录")
	readRec1, readSize1, err := dataFile.ReadLogRecord(0)
	if err != nil {
		panic(err)
	}
	fmt.Printf("  读取到的Key: %s\n", readRec1.Key)
	fmt.Printf("  读取到的Value: %s\n", readRec1.Value)
	fmt.Printf("  读取的数据大小: %d 字节\n", readSize1)
	fmt.Printf("  是否与原始数据一致: %v\n", string(readRec1.Key) == "name" && string(readRec1.Value) == "张三")
	fmt.Println()

	// 5. 读取第二条记录
	fmt.Println("步骤5: 从位置", size1, "读取第二条记录")
	readRec2, readSize2, err := dataFile.ReadLogRecord(size1)
	if err != nil {
		panic(err)
	}
	fmt.Printf("  读取到的Key: %s\n", readRec2.Key)
	fmt.Printf("  读取到的Value: %s\n", readRec2.Value)
	fmt.Printf("  读取的数据大小: %d 字节\n", readSize2)
	fmt.Printf("  是否与原始数据一致: %v\n", string(readRec2.Key) == "age" && string(readRec2.Value) == "25")
	fmt.Println()

	// 6. 同步到磁盘
	fmt.Println("步骤6: 同步数据到磁盘")
	err = dataFile.Sync()
	if err != nil {
		panic(err)
	}
	fmt.Println("  数据已持久化到磁盘")
	fmt.Println()

	fmt.Printf("数据文件位置: %s\\0.data\n", dir)
	fmt.Println("你可以用十六进制编辑器打开查看实际存储的内容")
}

