/*
本功能主要涉及实现对存储的json文件的查看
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

/*
实现方法如下
接收到的文件路径打开后进行读取操作
对读取到的byte切片进行反序列化成结构体切片
对结构体切片进行for range的访问
*/

/*
这里进行了一些优化,将根据月份筛选和查看总支出和根据类别筛选集合进该包中
*/
func View(FilePath string) {
	var slc int
	for {
		fmt.Println("----------\n1.查看所有支出\n2.筛选具体月份\n3.筛选具体类别")

		fmt.Scanln(&slc)
		if slc == 1 || slc == 2 || slc == 3 {
			break
		} else {
			fmt.Println("输入有误")
		}
	}
	switch slc {
	case 1:
		file, err := os.OpenFile(FilePath, os.O_RDONLY, 0666)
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

		var cacheslice []Stc.Expense

		err = json.Unmarshal(data, &cacheslice)
		if err != nil {
			log.Println("反序列化失败")
			panic(err)
		}

		for _, v := range cacheslice {
			fmt.Printf("ID%v,花费%v,时间%v,类型%v,内容%v\n", v.ID, v.Cost, v.Date.Format("2006/01/02"), v.Type, v.Note)
		}
	case 2:
		ScreenMonth(FilePath)
	case 3:
		ScreenType(FilePath)
	}

}
