/*
本包主要实现对账单进行某年月份筛选
实现方法如下
1.接收文件地址读取文件内容用结构体接收
2.输入要查看到年-月
*/

package src

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"ET2.0/Stc"
)

func ScreenMonth(FilePath string) {
	file, err := os.OpenFile(FilePath, os.O_RDONLY, 0666)
	if err != nil {
		log.Println("打开文件失败")
		panic(err)
	}

	fmt.Println("请输入您要查看的年份-月份")
	var datestr string
	fmt.Scanln(&datestr)
	Date, err := time.Parse("2006-01", datestr)
	if err != nil {
		log.Println("格式出错")
		panic(err)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		log.Println("读取出错")
		panic(err)
	}
	var cacheSlice []Stc.Expense
	err = json.Unmarshal(data, &cacheSlice)
	if err != nil {
		log.Println("反序列化出错")
		panic(err)
	}
	for _, v := range cacheSlice {
		if v.Date.Format("2006-01") == Date.Format("2006-01") {
			fmt.Printf("ID%v,花费%v,时间%v,类型%v,内容%v\n", v.ID, v.Cost, v.Date.Format("2006/01/02"), v.Type, v.Note)
		}
	}
}
