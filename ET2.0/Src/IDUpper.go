/*
为确保在接下来的删除检索或其他功能中选中特定支出
本功能用于重置存储切片中所有结构体的ID
*/

package src

import (
	"encoding/json"
	"io"
	"log"
	"os"

	"ET2.0/Stc"
)

func IDUpper(filePath string) {
	file, err := os.OpenFile(filePath, os.O_RDWR, 0666)

	if err != nil {
		log.Println("打开失败")
		panic(err)
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		log.Println("读取失败")
		panic(err)
	}

	var EMPSlice []Stc.Expense

	err = json.Unmarshal(data, &EMPSlice)
	if err != nil {
		log.Println("反序列化失败")
		panic(err)
	}

	for i, _ := range EMPSlice {
		EMPSlice[i].ID = i
	}

	dataBack, err := json.Marshal(EMPSlice)
	if err != nil {
		log.Println("序列化失败")
		panic(err)
	}

	os.WriteFile(filePath, dataBack, 0666)

}
