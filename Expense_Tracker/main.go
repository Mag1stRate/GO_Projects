/*
费用追踪器主程序
构建一个简单的支出追踪应用来管理你的财务。
应用应允许用户添加、删除和查看自己的支出。
申请表还应提供费用摘要。
功能如下
用户可以添加带有描述和金额的费用。

用户可以更新支出。

用户可以删除支出。

用户可以查看所有费用。

用户可以查看所有费用的摘要。

用户可以查看特定月份（当年度）的支出摘要。

添加费用类别，并允许用户按类别筛选支出。

允许用户为每个月设定预算，并在用户超出预算时显示警告。
*/

package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Mag1stRate/Expense_Tracker/src"
	"github.com/Mag1stRate/Expense_Tracker/stc"
)

func main() {
	//只用于判断是否存在该json文件,后面便可默认该文件存在
	fileName := "ET.json"
	var file *os.File
	file, err := os.OpenFile(fileName, os.O_CREATE, 0666)
	if err != nil {
		log.Println("打开文件失败")
		panic(err)
	}
	var judge = false

	file.Close()
	//以下是操作菜单
	for {
		if judge {
			break
		}
		fmt.Println("Expense_Tracker 1.0\n1.更新支出\n2.删除支出\n3.查看支出\n4.查看摘要\n5.查看特定月份\n6.退出")
		var sel int
		fmt.Scanln(&sel)
		switch sel {
		case 1:
			//更新文件操作
			var CacheEXP stc.Expense
			fmt.Println("输入支出金额")
			fmt.Scanln(&CacheEXP.Cost)
			fmt.Println("输入支出日期 (格式例如:2024-01-15)")
			//日期输入
			var datestr string
			fmt.Scanln(&datestr)
			CacheEXP.Date, err = time.Parse("2006-01-02", datestr)
			if err != nil {
				log.Println("格式出错")
				panic(err)
			}
			fmt.Println("输入支出类型")
			for {
				loop := false
				fmt.Println("1.转账红包\n2.数码电器\n3.商业服务\n4.美食餐饮\n5.教育培训\n6.文化休闲\n7.其他\n8.日用百货\n9.生活服务\n10.交通出行")
				var sel int
				fmt.Scanln(&sel)
				switch sel {
				case 1:
					CacheEXP.Type = "转账红包"
					loop = true
				case 2:
					CacheEXP.Type = "数码电器"
					loop = true
				case 3:
					CacheEXP.Type = "商业服务"
					loop = true
				case 4:
					CacheEXP.Type = "美食餐饮"
					loop = true
				case 5:
					CacheEXP.Type = "教育培训"
					loop = true
				case 6:
					CacheEXP.Type = "文化休闲"
					loop = true
				case 7:
					CacheEXP.Type = "其他"
					loop = true
				case 8:
					CacheEXP.Type = "日用百货"
					loop = true
				case 9:
					CacheEXP.Type = "生活服务"
					loop = true
				case 10:
					CacheEXP.Type = "交通出行"
					loop = true
				default:
					fmt.Println("输入有误,请重新输入")
				}
				if loop {
					break
				}
			}

			fmt.Println("输入支出摘要")
			fmt.Scanln(&CacheEXP.Note)
			src.Update(CacheEXP, fileName)
		case 2:
			fmt.Println("选择要删除的id")
			src.Viwe(fileName)

		case 3:
			src.Viwe(fileName)
		case 6:
			judge = true
		}
	}

	//更新操作

}
