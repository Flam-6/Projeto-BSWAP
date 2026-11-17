package main

import "fmt"

// Bus representa os barramentos de endereço, dados e controle do simulador.
type Bus struct {
	Endereco uint32
	Dados    uint32
	Leitura  bool
	Escrita  bool
	Memoria  *Memory

	Interrupcao         bool // sinal de interrupcao ativo no barramento
	interrupcaoPendente bool
	vetorInterrupcao    uint32
	IntervaloVideo      uint64
	AoAtualizarVideo    func(*Memory)
}

func NovoBus(memoria *Memory) *Bus { return &Bus{Memoria: memoria} }

func (b *Bus) LerComErro(endereco uint32) (uint32, error) {
	if b == nil || b.Memoria == nil {
		return 0, fmt.Errorf("barramento ou memoria nao inicializados")
	}
	b.Endereco, b.Leitura, b.Escrita = endereco, true, false
	defer func() { b.Leitura = false }()
	v, err := b.Memoria.LerComErro(endereco)
	if err != nil {
		return 0, err
	}
	b.Dados = v
	return v, nil
}

func (b *Bus) EscreverComErro(endereco, valor uint32) error {
	if b == nil || b.Memoria == nil {
		return fmt.Errorf("barramento ou memoria nao inicializados")
	}
	b.Endereco, b.Dados, b.Leitura, b.Escrita = endereco, valor, false, true
	defer func() { b.Escrita = false }()
	return b.Memoria.EscreverComErro(endereco, valor)
}

// Os métodos sem erro mantêm compatibilidade com chamadas simples.
func (b *Bus) Ler(endereco uint32) uint32      { v, _ := b.LerComErro(endereco); return v }
func (b *Bus) Escrever(endereco, valor uint32) { _ = b.EscreverComErro(endereco, valor) }

// RequestInterrupt sinaliza uma interrupção externa para a CPU.
func (b *Bus) RequestInterrupt(vetor uint32) {
	if b == nil {
		return
	}
	b.interrupcaoPendente, b.Interrupcao, b.vetorInterrupcao = true, true, vetor
}

func (b *Bus) consumirInterrupcao() (uint32, bool) {
	if b == nil || !b.interrupcaoPendente {
		return 0, false
	}
	b.interrupcaoPendente = false
	b.Interrupcao = false
	return b.vetorInterrupcao, true
}

func (b *Bus) notificarInstrucao(total uint64) {
	if b != nil && b.IntervaloVideo > 0 && total%b.IntervaloVideo == 0 && b.AoAtualizarVideo != nil {
		b.AoAtualizarVideo(b.Memoria)
	}
}
