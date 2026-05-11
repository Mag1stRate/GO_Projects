package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	url := "https://space.bilibili.com/2"

	req, _ := http.NewRequest("GET", url, nil)

	req.Header.Set("User-Agent",
		"Mozilla/5.0")

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	file, err := os.Create("github_event.json")
	if err != nil {
		fmt.Println("创建失败", err)
		return
	}
	defer file.Close()

	_, err = file.Write(body)
	if err != nil {
		fmt.Println("写入出错", err)
		return
	}
}
