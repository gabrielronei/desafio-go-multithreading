# Desafio Go - Multithreading com APIs de CEP

Desafio que utiliza multithreading em Go para buscar informações de CEP em duas APIs diferentes simultaneamente e retornar a resposta mais rápida.

## Descrição

O programa faz requisições simultâneas para duas APIs de consulta de CEP:
- **BrasilAPI**: https://brasilapi.com.br/api/cep/v1/{cep}
- **ViaCEP**: http://viacep.com.br/ws/{cep}/json/

### Funcionalidades

- ✅ Requisições simultâneas usando goroutines
- ✅ Aceita a resposta mais rápida e descarta a mais lenta
- ✅ Exibe os dados do endereço e qual API respondeu
- ✅ **Mostra o tempo de resposta de cada API**
- ✅ **Exibe a diferença de tempo entre as APIs**
- ✅ Timeout de 1 segundo
- ✅ Tratamento de erros

## Como usar

### Executar o programa

```bash
go run main.go <CEP>
```

### Exemplo

```bash
go run main.go 01153000
```

Saída esperada:
```
Resposta mais rápida: BrasilAPI (tempo: 125.775583ms)
----------------------------------------
CEP: 20040020
Estado: RJ
Cidade: Rio de Janeiro
Bairro: Centro
Rua: Praça Pio X
----------------------------------------
Tempo total decorrido: 279.814334ms

Tempos de resposta:
✓ BrasilAPI: 125.775583ms
✓ ViaCEP: 279.71125ms

Diferença: 153.935667ms
```

### Compilar o binário

```bash
go build -o cep-lookup main.go
./cep-lookup 01153000
```

## Métricas de Tempo

O programa exibe informações detalhadas sobre o desempenho de cada API:

- **Tempo de resposta individual**: Quanto tempo cada API levou para responder
- **API mais rápida**: Qual API respondeu primeiro
- **Tempo total**: Tempo total até receber ambas as respostas
- **Diferença**: Diferença de tempo entre a API mais rápida e a mais lenta
- **Status**: Símbolo ✓ para sucesso ou ✗ para erro

## Estrutura do Código

- **Structs**: Definem os modelos de resposta de cada API
- **fetchBrasilAPI**: Goroutine para buscar na BrasilAPI (mede tempo de execução)
- **fetchViaCEP**: Goroutine para buscar no ViaCEP (mede tempo de execução)
- **APIResult**: Canal para comunicação entre goroutines (inclui duração)
- **main**: Gerencia as goroutines, timeout e exibição dos resultados

## Requisitos

- Go 1.21 ou superior

## Tratamento de Erros

- Se ambas as APIs falharem, o programa exibe as mensagens de erro
- Se o timeout de 1 segundo for excedido, exibe "Erro: timeout de 1 segundo excedido"
- Se uma API falhar, aguarda a resposta da outra API antes de desistir
