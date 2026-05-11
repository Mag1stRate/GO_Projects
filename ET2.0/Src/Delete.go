/*
本包主要实现对支出账单的删除功能
实现方法如下
1.获得json文件地址后打开该地址全部读取后存到一个临时的byte切片中
2.将byte切片反序列化为一个结构体切片然后读取结构体切片并打印
3.等待用户输入要删除的id
4.因为id就是其在切片内的位置,将所选的id之前与之后的切片重新组合成新的切片并进行写入
*/
package src

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"

	"ET2.0/Stc"
)

func Delete(FilePath string) {
	file, err := os.OpenFile(FilePath, os.O_RDWR, 0666)
	if err != nil {
		log.Println("打开文件失败")
		panic(err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.Println("读取文件失败")
		panic(err)
	}

	var CacheSlice []Stc.Expense
	err = json.Unmarshal(data, &CacheSlice)
	if err != nil {
		log.Println("反序列化失败")
		panic(err)
	}
	fmt.Println("请选择您要删除的账单的ID")
	View(FilePath)
	var sel int
	for {
		fmt.Scanln(&sel)
		if sel >= len(CacheSlice) || sel < 0 {
			fmt.Println("输入有误,请重新输入")
		} else {
			break
		}
	}

	CacheSlice = append(CacheSlice[:sel], CacheSlice[sel+1:]...)

	dataBack, err := json.Marshal(CacheSlice)
	if err != nil {
		log.Println("序列化失败")
		panic(err)
	}
	os.WriteFile(FilePath, dataBack, 0666)
	IDUpper(FilePath)

}
