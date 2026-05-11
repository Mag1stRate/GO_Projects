package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	_ "sync"
	"time"
)

type UserInfo struct {
	Data struct {
		Following int `json:"following"`
		Follower  int `json:"follower"`
	} `json:"data"`
}

func aaa(Uid int) string {
	//访问主页的url
	url := fmt.Sprintf("https://api.bilibili.com/x/relation/stat?vmid=%d", Uid)

	//创建请求对象
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("创建请求出错")
		return ""
	}

	//请求头
	req.Header.Set(
		"User-Agent",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36",
	)
	req.Header.Set(
		"Referer",
		"https://www.bilibili.com",
	)

	//使用http.Client发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("请求出错", err)
		return ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("读取失败", err)
		return ""
	}

	var Infomation UserInfo
	err = json.Unmarshal(body, &Infomation)
	if err != nil {
		fmt.Println("反编译失败", err)
		return ""
	}
	str := fmt.Sprintf("用户%d粉丝数为%d,用户关注%d\n", Uid, Infomation.Data.Follower, Infomation.Data.Following)
	return str

}

func main() {
	file, err := os.Create("UserInfo.txt")
	if err != nil {
		fmt.Println("创建失败", err)
		return
	}
	for i := 1; i <= 1000; i++ {
		str := aaa(i)
		_, err := file.Write([]byte(str))
		if err != nil {
			fmt.Println("写入出错")
			return
		}
	}

	fmt.Println("运行结束,窗口将在5秒钟后关闭")
	time.Sleep(time.Second * 5)
}
