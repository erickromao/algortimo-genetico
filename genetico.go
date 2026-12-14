package main

import (
	"cmp"
	"math/rand/v2"
	"slices"
)

type item struct {
	peso  int
	valor int
}

// nota de uma mochila
func fitness(individuo []int, itens []item, pesoMax int) int {
	pesoTotal := 0
	valorTotal := 0

	for i := range individuo {
		if individuo[i] == 1 {
			pesoTotal += itens[i].peso
			valorTotal += itens[i].valor
		}
	}

	if pesoTotal > pesoMax {
		return -1
	}

	return valorTotal
}

// cria uma mochila
func individuo(qtdItens int) []int {
	mochila := make([]int, qtdItens)

	for i := range qtdItens {
		mochila[i] = rand.IntN(2)
	}

	return mochila
}

// cria a primeira geracao
func populacaoIncial(tamanhoPopulacao int, qtdItens int) [][]int {
	geracao := make([][]int, tamanhoPopulacao)

	for i := range geracao {
		geracao[i] = individuo(qtdItens)
	}

	return geracao
}

// sorteia um pai
func roleta(notasPais []int) int {
	somaNotas := 0
	aux := 0
	posicao := -1
	var sorteado int

	for i := range notasPais {
		somaNotas += notasPais[i]
	}

	if somaNotas == 0 {
		return -1
	}

	sorteado = rand.IntN(somaNotas)

	for i := range notasPais {
		aux += notasPais[i]

		if aux > sorteado {
			posicao = i
			break
		}
	}

	return posicao
}

// mistura duas mochilas
func cruzar(pai1 []int, pai2 []int) ([]int, []int) {
	tamanho := len(pai1)

	corte := rand.IntN(tamanho-1) + 1
	filho1 := make([]int, tamanho)
	filho2 := make([]int, tamanho)

	for i := range tamanho {
		if i < corte {
			filho1[i] = pai1[i]
			filho2[i] = pai2[i]
		} else {
			filho2[i] = pai1[i]
			filho1[i] = pai2[i]
		}
	}

	return filho1, filho2
}

// inverte um gene (as vezes)
func mutar(individuo []int) {
	sorteio := rand.Float64()

	if sorteio < taxaDeMutacao {
		i := rand.IntN(len(individuo))
		individuo[i] = 1 - individuo[i]
	}
}

// evolucao da populacao
func novaGeracao(populacao [][]int, itens []item, pesoMax int) [][]int {
	var pais [][]int
	var notas []int
	var filhos [][]int

	for i := range populacao {
		aux := fitness(populacao[i], itens, pesoMax)
		if aux > 0 {
			notas = append(notas, aux)
			pais = append(pais, populacao[i])
		}
	}

	if len(pais) < 2 {
		resultado := populacaoIncial(len(populacao), len(populacao[0]))
		return resultado
	}

	for len(filhos) < len(populacao) {
		pai1Posicao := roleta(notas)
		pai2Posicao := roleta(notas)

		if pai1Posicao != pai2Posicao {
			filho1, filho2 := cruzar(pais[pai1Posicao], pais[pai2Posicao])
			mutar(filho1)
			mutar(filho2)

			filhos = append(filhos, filho1, filho2)
		}
	}

	todos := slices.Concat(populacao, filhos)

	slices.SortFunc(todos, func(a, b []int) int {
		return cmp.Compare(fitness(b, itens, pesoMax), fitness(a, itens, pesoMax))
	})

	return todos[:len(populacao)]
}
