package main

import "fmt"

const (
	pesoMax                = 3000
	tamPopulacao           = 10
	numGeracao             = 3
	taxaReproducao         = 1
	taxaDeMutacao  float64 = 0.05
)

var itens = []item{
	{400, 200},
	{500, 200},
	{700, 300},
	{900, 400},
	{600, 100},
	{100, 100},
	{600, 5000},
	{1000, 300},
}

func main() {
	populacao := populacaoIncial(tamPopulacao, len(itens))

	for i := range numGeracao {

		populacao = novaGeracao(populacao, itens, pesoMax)
		fmt.Println(i+1, populacao[0], fitness(populacao[0], itens, pesoMax))
	}

}
