package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type ApiResponse struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Time  string `json:"created_at"`
	Actor struct {
		ACID int `json:"id"`
	} `json:"actor"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
}

func main() {
	//访问主页的url
	fmt.Println("请输入您要查看的github账号")
	var username string
	fmt.Scanln(&username)
	url := fmt.Sprintf("https://api.github.com/users/%s/events", username)
	fmt.Println(url)

	//创建请求对象
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("创建请求出错")
		return
	}
	//请求头
	req.Header.Set("User-Agent", "Mag1stRate")

	//使用http.Client发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("请求出错", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("读取失败", err)
		return
	}

	var user []ApiResponse
	err = json.Unmarshal(body, &user)
	if err != nil {
		fmt.Println("反编译失败", err)
		return
	}
	for _, V := range user {
		fmt.Printf("用户在%v对%v仓库进行了%v操作\n", V.Time, V.Repo.Name, V.Type)
	}

	writeIn := string(body)
	jsonIn := strings.ReplaceAll(writeIn, ",", "\n")

	file, err := os.Create("github_event.json")
	if err != nil {
		fmt.Println("创建失败", err)
		return
	}
	defer file.Close()

	_, err = file.Write([]byte(jsonIn))
	if err != nil {
		fmt.Println("写入出错", err)
		return
	}

}
