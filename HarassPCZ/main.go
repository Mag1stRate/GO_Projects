package main

import (
	"fmt"
	"net/http"
	"sync"
)

var wg sync.WaitGroup

func getIN(url string) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("请求出错", err)
		return
	}
	resp.Body.Close()
	wg.Done()
}

func main() {
	url := "http://www.bilibili.com"

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go getIN(url)
		fmt.Println(i)
	}
	wg.Wait()
	fmt.Println("done")

}
