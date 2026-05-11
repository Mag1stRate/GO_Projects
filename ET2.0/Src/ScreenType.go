/*
本包目的实现对账单的类型筛选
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

func ScreenType(FilePath string) {
	file, err := os.OpenFile(FilePath, os.O_RDONLY, 0666)
	if err != nil {
		log.Println("打开文件有误")
		panic(err)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		log.Println("读取文件有误")
		panic(err)
	}
	var cacheSlice []Stc.Expense
	err = json.Unmarshal(data, &cacheSlice)
	if err != nil {
		log.Println("反序列化文件有误")
		panic(err)
	}
	var Type string
	for {

		loop := false
		fmt.Println("1.转账红包\n2.数码电器\n3.商业服务\n4.美食餐饮\n5.教育培训\n6.文化休闲\n7.其他\n8.日用百货\n9.生活服务\n10.交通出行")
		var sel int
		fmt.Scanln(&sel)
		switch sel {
		case 1:
			Type = "转账红包"
			loop = true
		case 2:
			Type = "数码电器"
			loop = true
		case 3:
			Type = "商业服务"
			loop = true
		case 4:
			Type = "美食餐饮"
			loop = true
		case 5:
			Type = "教育培训"
			loop = true
		case 6:
			Type = "文化休闲"
			loop = true
		case 7:
			Type = "其他"
			loop = true
		case 8:
			Type = "日用百货"
			loop = true
		case 9:
			Type = "生活服务"
			loop = true
		case 10:
			Type = "交通出行"
			loop = true
		default:
			fmt.Println("输入有误,请重新输入")
		}
		if loop {
			break
		}
	}
	for _, v := range cacheSlice {
		if v.Type == Type {
			fmt.Printf("ID%v,花费%v,时间%v,类型%v,内容%v\n", v.ID, v.Cost, v.Date.Format("2006/01/02"), v.Type, v.Note)
		}
	}
}
