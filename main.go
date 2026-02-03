package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"time"
)

type BrasilAPIResponse struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
}

type ViaCEPResponse struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	DDD         string `json:"ddd"`
	Siafi       string `json:"siafi"`
}

type APIResult struct {
	API      string
	Response interface{}
	Error    error
	Duration time.Duration
}

func fetchBrasilAPI(cep string, ch chan<- APIResult) {
	start := time.Now()
	fmt.Println("  → BrasilAPI: goroutine iniciada")
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)
	resp, err := http.Get(url)
	if err != nil {
		ch <- APIResult{API: "BrasilAPI", Error: err, Duration: time.Since(start)}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		ch <- APIResult{API: "BrasilAPI", Error: fmt.Errorf("status code: %d", resp.StatusCode), Duration: time.Since(start)}
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		ch <- APIResult{API: "BrasilAPI", Error: err, Duration: time.Since(start)}
		return
	}

	var result BrasilAPIResponse
	if err := json.Unmarshal(body, &result); err != nil {
		ch <- APIResult{API: "BrasilAPI", Error: err, Duration: time.Since(start)}
		return
	}

	ch <- APIResult{API: "BrasilAPI", Response: result, Duration: time.Since(start)}
}

func fetchViaCEP(cep string, ch chan<- APIResult) {
	start := time.Now()
	fmt.Println("  → ViaCEP: goroutine iniciada")
	url := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)
	resp, err := http.Get(url)
	if err != nil {
		ch <- APIResult{API: "ViaCEP", Error: err, Duration: time.Since(start)}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		ch <- APIResult{API: "ViaCEP", Error: fmt.Errorf("status code: %d", resp.StatusCode), Duration: time.Since(start)}
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		ch <- APIResult{API: "ViaCEP", Error: err, Duration: time.Since(start)}
		return
	}

	var result ViaCEPResponse
	if err := json.Unmarshal(body, &result); err != nil {
		ch <- APIResult{API: "ViaCEP", Error: err, Duration: time.Since(start)}
		return
	}

	ch <- APIResult{API: "ViaCEP", Response: result, Duration: time.Since(start)}
}

func printBrasilAPIResult(result BrasilAPIResponse) {
	fmt.Println("CEP:", result.Cep)
	fmt.Println("Estado:", result.State)
	fmt.Println("Cidade:", result.City)
	fmt.Println("Bairro:", result.Neighborhood)
	fmt.Println("Rua:", result.Street)
}

func printViaCEPResult(result ViaCEPResponse) {
	fmt.Println("CEP:", result.Cep)
	fmt.Println("Logradouro:", result.Logradouro)
	fmt.Println("Complemento:", result.Complemento)
	fmt.Println("Bairro:", result.Bairro)
	fmt.Println("Localidade:", result.Localidade)
	fmt.Println("UF:", result.Uf)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: go run main.go <CEP>")
		fmt.Println("Exemplo: go run main.go 01153000")
		os.Exit(1)
	}

	cep := os.Args[1]

	fmt.Printf("🔧 Configuração: %d CPUs | GOMAXPROCS=%d (execução paralela habilitada)\n", runtime.NumCPU(), runtime.GOMAXPROCS(0))
	fmt.Println("🚀 Iniciando requisições simultâneas para ambas as APIs...")
	fmt.Println()

	ch := make(chan APIResult, 2)
	startTime := time.Now()

	go fetchBrasilAPI(cep, ch)
	go fetchViaCEP(cep, ch)

	var results []APIResult
	timeout := time.After(1 * time.Second)

	for i := 0; i < 2; i++ {
		select {
		case result := <-ch:
			results = append(results, result)
		case <-timeout:
			if len(results) == 0 {
				fmt.Println("Erro: timeout de 1 segundo excedido")
				os.Exit(1)
			}
			goto processResults
		}
	}

processResults:
	if len(results) == 0 {
		fmt.Println("Erro: timeout de 1 segundo excedido")
		os.Exit(1)
	}

	var winner APIResult
	var hasValidResponse bool

	for _, result := range results {
		if result.Error == nil {
			if !hasValidResponse || result.Duration < winner.Duration {
				winner = result
				hasValidResponse = true
			}
		}
	}

	if !hasValidResponse {
		fmt.Println("Ambas as APIs falharam:")
		for _, result := range results {
			fmt.Printf("- %s: %v (tempo: %v)\n", result.API, result.Error, result.Duration)
		}
		os.Exit(1)
	}

	fmt.Printf("Resposta mais rápida: %s (tempo: %v)\n", winner.API, winner.Duration)
	fmt.Println("----------------------------------------")
	if winner.API == "BrasilAPI" {
		printBrasilAPIResult(winner.Response.(BrasilAPIResponse))
	} else {
		printViaCEPResult(winner.Response.(ViaCEPResponse))
	}

	fmt.Println("----------------------------------------")
	fmt.Printf("Tempo total decorrido: %v\n\n", time.Since(startTime))

	fmt.Println("Tempos de resposta:")
	for _, result := range results {
		status := "✓"
		if result.Error != nil {
			status = "✗"
		}
		fmt.Printf("%s %s: %v\n", status, result.API, result.Duration)
	}

	if len(results) == 2 {
		var first, second APIResult
		if results[0].Duration < results[1].Duration {
			first = results[0]
			second = results[1]
		} else {
			first = results[1]
			second = results[0]
		}

		if first.Error == nil && second.Error == nil {
			diff := second.Duration - first.Duration
			fmt.Printf("\nDiferença: %v\n", diff)
		}
	}
}
