package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Temp struct {
	Weather struct {
		Tempper float64 `json:"temperature"`
	} `json:"current_weather"`
}

func main() {
	url := "https://api.open-meteo.com/v1/forecast?latitude=39.9042&longitude=116.4074&current_weather=true"
	req, _ := http.NewRequest("GET", url, nil)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()
	var ToRes Temp

	body, _ := io.ReadAll(resp.Body)
	err = json.Unmarshal(body, &ToRes)
	if err != nil {
		panic(err)
	}

	fmt.Printf("当前北京温度%f\n", ToRes.Weather.Tempper)
}
