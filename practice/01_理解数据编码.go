package main

import (
	"bitcask-go/data"
	"encoding/hex"
	"fmt"
)

// 这个程序帮助你理解 LogRecord 是如何编码成字节的
func main() {
	fmt.Println("=== 理解数据编码 ===")
	fmt.Println()

	// 创建一个简单的日志记录
	record := &data.LogRecord{
		Key:   []byte("name"),
		Value: []byte("bitcask"),
		Type:  data.LogRecordNormal,
	}

	fmt.Printf("原始数据:\n")
	fmt.Printf("  Key:   %s (长度: %d 字节)\n", record.Key, len(record.Key))
	fmt.Printf("  Value: %s (长度: %d 字节)\n", record.Value, len(record.Value))
	fmt.Printf("  Type:  %d (0=正常, 1=删除)\n", record.Type)
	fmt.Println()

	// 编码
	encBytes, size := data.EncodeLogRecord(record)
	fmt.Printf("编码结果:\n")
	fmt.Printf("  总大小: %d 字节\n", size)
	fmt.Printf("  编码内容（十六进制）:\n")
	fmt.Print(hex.Dump(encBytes))
	fmt.Println()

	// 解释编码结构
	fmt.Println("编码结构说明:")
	fmt.Println("  [0-3字节]:   CRC 校验值 (4字节)")
	fmt.Println("  [4字节]:     记录类型 (1字节)")
	fmt.Println("  [5-?字节]:   Key 长度 (变长编码)")
	fmt.Println("  [?-?字节]:   Value 长度 (变长编码)")
	fmt.Println("  [剩余字节]:  Key 数据 + Value 数据")
	fmt.Println()

	// 测试不同大小的数据
	fmt.Println("=== 测试不同大小的数据 ===")
	testCases := []struct {
		name      string
		key, value string
	}{
		{"短数据", "k", "v"},
		{"中等数据", "name", "bitcask-kv-go"},
		{"长数据", "very-long-key-name", "very-long-value-content"},
	}

	for _, tc := range testCases {
		rec := &data.LogRecord{
			Key:   []byte(tc.key),
			Value: []byte(tc.value),
			Type:  data.LogRecordNormal,
		}
		_, size := data.EncodeLogRecord(rec)
		fmt.Printf("%s: Key=%d字节, Value=%d字节, 编码后=%d字节\n",
			tc.name, len(tc.key), len(tc.value), size)
	}
}

