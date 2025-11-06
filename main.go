package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

func GetMarkets() GetSeriesList {
	res, err := http.Get("https://api.elections.kalshi.com/trade-api/v2/series?category=Politics")
	if err != nil {
		log.Fatalln(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		log.Fatalf("API request failed with status code %d", res.StatusCode)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatalln(err)
	}
	data := GetSeriesList{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		log.Fatalln(err)
	}
	return data
}
func main() {

	// Entry point of the application
	fmt.Println("Hello, World!")
	var result = GetMarkets()
	for _, market := range result.Series {
		fmt.Println("Ticker:", market.Ticker, "Title:", market.Title)
	}
}
