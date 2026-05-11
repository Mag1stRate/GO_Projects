/*
本包实现的功能是传入文件地址返回支出总金额
实现方法如下
1.接收到的文件路径打开后进行读取操作
2.创建一个结构体只含有cost
3.将结构体的cost加和返回
*/

package src

import (
	"encoding/json"
	"io"
	"log"
	"os"
)

type cost struct {
	Money float64 `json:"Cost"`
}

func SumViwe(FilePath string) float64 {
	file, err := os.OpenFile(FilePath, os.O_RDONLY, 0666)
	if err != nil {
		log.Println("打开文件失败")
		panic(err)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		log.Println("读取文件失败")
		panic(err)
	}
	var CacheSlice []cost
	err = json.Unmarshal(data, &CacheSlice)
	if err != nil {
		log.Println("反序列化失败")
		panic(err)
	}
	var sum float64
	for _, v := range CacheSlice {
		sum += v.Money
	}
	return sum

}
