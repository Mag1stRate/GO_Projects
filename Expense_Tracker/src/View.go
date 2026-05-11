/*
该功能涉及查看所有支出
*/

package src

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/Mag1stRate/Expense_Tracker/stc"
)

func Viwe(filePath string) {

	//打开文件
	file, err := os.OpenFile(filePath, os.O_RDONLY, 0666)
	if err != nil {
		log.Println("文件打开失败")
		panic(err)
	}
	defer file.Close()

	//读取json数据
	data, err := io.ReadAll(file)
	if err != nil {
		log.Println("读取出错")
		panic(err)
	}

	//创建一个切片用于存储json内数据
	var cacheSlice []stc.Expense

	//反序列化json数据存入切片
	err = json.Unmarshal(data, &cacheSlice)
	if err != nil {
		log.Println("反序列化失败")
		panic(err)
	}
	for _, v := range cacheSlice {
		fmt.Printf("支出时间%v,支出项目%v,支出类别%v,支出金额%v,支出ID%v\n", v.Date.Format("2006/02/16"), v.Note, v.Type, v.Cost, v.ID)
	}
}
