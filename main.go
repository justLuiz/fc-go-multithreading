package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type AddressResult struct {
	Source string
	Data   map[string]interface{}
}

func fetchBrasilAPI(cepArgument string, resultChannel chan<- AddressResult) {
	brasilAPIBaseURL := os.Getenv("BRASIL_API_BASE_URL")
	if brasilAPIBaseURL == "" {
		brasilAPIBaseURL = "https://brasilapi.com.br"
	}
	brasilAPIURL := fmt.Sprintf("%s/api/cep/v1/%s", brasilAPIBaseURL, cepArgument)
	httpResponse, err := http.Get(brasilAPIURL)
	if err != nil {
		return
	}
	defer httpResponse.Body.Close()

	var decodedData map[string]interface{}
	if err := json.NewDecoder(httpResponse.Body).Decode(&decodedData); err != nil {
		return
	}

	resultChannel <- AddressResult{Source: "BrasilAPI", Data: decodedData}
}

func fetchViaCEP(cepArgument string, resultChannel chan<- AddressResult) {
	viaCEPBaseURL := os.Getenv("VIA_CEP_BASE_URL")
	if viaCEPBaseURL == "" {
		viaCEPBaseURL = "http://viacep.com.br"
	}
	viaCEPURL := fmt.Sprintf("%s/ws/%s/json/", viaCEPBaseURL, cepArgument)
	httpResponse, err := http.Get(viaCEPURL)
	if err != nil {
		return
	}
	defer httpResponse.Body.Close()

	var decodedData map[string]interface{}
	if err := json.NewDecoder(httpResponse.Body).Decode(&decodedData); err != nil {
		return
	}

	resultChannel <- AddressResult{Source: "ViaCEP", Data: decodedData}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: multithreading <cep>")
		os.Exit(1)
	}

	cepArgument := os.Args[1]
	resultChannel := make(chan AddressResult, 2)

	go fetchBrasilAPI(cepArgument, resultChannel)
	go fetchViaCEP(cepArgument, resultChannel)

	select {
	case addressResult := <-resultChannel:
		fmt.Printf("API: %s\n", addressResult.Source)
		for key, value := range addressResult.Data {
			fmt.Printf("%s: %v\n", key, value)
		}
	case <-time.After(1 * time.Second):
		fmt.Println("timeout: no API responded within 1 second")
		os.Exit(1)
	}
}
