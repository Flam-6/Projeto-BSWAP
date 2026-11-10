
package main

import "fmt"

type Bus struct {
	Endereco uint32
	Dados    uint32
	Leitura  bool
	Escrita  bool
	Memoria  *Memory
}

func NovoBus(memoria *Memory) *Bus {
	return &Bus{
		Memoria: memoria,
	}
}

func (b *Bus) LerComErro(endereco uint32) (uint32, error) {
	if b == nil || b.Memoria == nil {
		return 0, fmt.Errorf("barramento ou memoria nao inicializados")
	}

	b.Endereco = endereco
	b.Leitura = true
	b.Escrita = false
	defer func() {
		b.Leitura = false
	}()

	valor, err := b.Memoria.LerComErro(endereco)
	if err != nil {
		return 0, err
	}

	b.Dados = valor
	return valor, nil
}

func (b *Bus) EscreverComErro(endereco uint32, valor uint32) error {
	if b == nil || b.Memoria == nil {
		return fmt.Errorf("barramento ou memoria nao inicializados")
	}

	b.Endereco = endereco
	b.Dados = valor
	b.Leitura = false
	b.Escrita = true
	defer func() {
		b.Escrita = false
	}()

	return b.Memoria.EscreverComErro(endereco, valor)
}

// Mantém compatibilidade com o restante do simulador.
func (b *Bus) Ler(endereco uint32) uint32 {
	valor, err := b.LerComErro(endereco)
	if err != nil {
		return 0
	}
	return valor
}

func (b *Bus) Escrever(endereco uint32, valor uint32) {
	_ = b.EscreverComErro(endereco, valor)
}
