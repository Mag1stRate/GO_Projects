/*
本功能涉及增添新的支出信息
*/
package src

import (
	"encoding/json"
	"io"
	"log"
	"os"

	"ET2.0/Stc"
)

func Update(Expense Stc.Expense, FilePath string) {
	/*
		实现方法
		1.接收到要存入的结构体和文件地址
		2.将文件内容全部读取并存储到临时切片cache1
		3.将新进的结构体append到切片cache1中
		4.将结构体序列化存储到目标地址中
		5.最后运行IDUpper方法对整个数组的ID进行排序
	*/
	var cache1 []Stc.Expense
	file, err := os.OpenFile(FilePath, os.O_RDWR, 0666)
	if err != nil {
		log.Println("打开失败")
		panic(err)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		log.Println("读取失败")
		panic(err)
	}

	if len(data) > 0 {
		err = json.Unmarshal(data, &cache1)
		if err != nil {
			log.Println("反序列化失败")
			panic(err)
		}
	}

	cache1 = append(cache1, Expense)

	writeIn, err := json.Marshal(cache1)
	if err != nil {
		log.Println("序列化失败")
		panic(err)
	}

	os.WriteFile(FilePath, writeIn, 0666)

	IDUpper(FilePath)

}
