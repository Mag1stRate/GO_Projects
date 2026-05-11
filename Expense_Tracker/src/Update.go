package src

import (
	"encoding/json"

	"io"
	"log"
	"os"

	"github.com/Mag1stRate/Expense_Tracker/stc"
)

func Update(Exp stc.Expense, filepath string) {

	//打开文件做读写
	file, err := os.OpenFile(filepath, os.O_RDWR, 0666)
	if err != nil {
		log.Println("打开失败")
		panic(err)
	}
	//为解决在选取存储时的失误,在这里我们要取出json文件中存的最后一个ID然后为新数据附上一个新的ID
	data01, err := io.ReadAll(file)
	if err != nil {
		log.Println("读取出错")
		panic(err)
	}
	if len(data01) > 0 {
		var cacheSlice []stc.Expense
		err = json.Unmarshal(data01, &cacheSlice)
		if err != nil {
			log.Println("反序列化失败")
			panic(err)
		}
		Exp.ID = cacheSlice[len(cacheSlice)-1].ID + 1

	}
	//先将json文件中的数组取出
	data, err := io.ReadAll(file)
	if err != nil {
		log.Println("读取失败")
		panic(err)
	}

	var Cache []stc.Expense

	if len(data) > 0 {
		err = json.Unmarshal(data, &Cache)
		if err != nil {
			log.Println("反序列化失败")
			panic(err)
		}
	}

	Cache = append(Cache, Exp)

	//将导入的Expense结构体序列化
	dataM, err := json.Marshal(Cache)
	if err != nil {
		log.Println("序列化失败")
		panic(err)
	}

	//创建写入，将数据写入传入的file内
	os.WriteFile(filepath, dataM, 0644)

}
