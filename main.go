package main

import (
	"encoding/binary"
	"fmt"
)

const (
	RAMInicio         uint32 = 0x00000
	RAMFim            uint32 = 0x7FFFF
	VRAMInicio        uint32 = 0x80000
	VRAMFim           uint32 = 0x8FFFF
	ReservadoInicio   uint32 = 0x90000
	ReservadoFim      uint32 = 0x9FBFF
	PerifericosInicio uint32 = 0x9FC00
	PerifericosFim    uint32 = 0x9FFFF
)

type Memory struct{ RAM, VRAM, Perifericos []byte }

func NovaMemoria() *Memory {
	return &Memory{
		RAM:         make([]byte, RAMFim-RAMInicio+1),
		VRAM:        make([]byte, VRAMFim-VRAMInicio+1),
		Perifericos: make([]byte, PerifericosFim-PerifericosInicio+1),
	}
}

func (m *Memory) regiao(endereco uint32) ([]byte, int, error) {
	if m == nil {
		return nil, 0, fmt.Errorf("memoria nao inicializada")
	}
	if endereco%4 != 0 {
		return nil, 0, fmt.Errorf("endereco desalinhado: 0x%08X", endereco)
	}
	var dados []byte
	var base, fim uint32
	switch {
	case endereco >= RAMInicio && endereco <= RAMFim:
		dados, base, fim = m.RAM, RAMInicio, RAMFim
	case endereco >= VRAMInicio && endereco <= VRAMFim:
		dados, base, fim = m.VRAM, VRAMInicio, VRAMFim
	case endereco >= PerifericosInicio && endereco <= PerifericosFim:
		dados, base, fim = m.Perifericos, PerifericosInicio, PerifericosFim
	default:
		return nil, 0, fmt.Errorf("endereco fora das regioes implementadas: 0x%08X", endereco)
	}
	if endereco > fim-3 {
		return nil, 0, fmt.Errorf("palavra ultrapassa limite da regiao: 0x%08X", endereco)
	}
	pos := int(endereco - base)
	if len(dados) < pos+4 {
		return nil, 0, fmt.Errorf("regiao de memoria menor que o esperado")
	}
	return dados, pos, nil
}

func (m *Memory) LerComErro(endereco uint32) (uint32, error) {
	dados, pos, err := m.regiao(endereco)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(dados[pos : pos+4]), nil
}
func (m *Memory) EscreverComErro(endereco, valor uint32) error {
	dados, pos, err := m.regiao(endereco)
	if err != nil {
		return err
	}
	binary.LittleEndian.PutUint32(dados[pos:pos+4], valor)
	return nil
}
func (m *Memory) Ler(endereco uint32) uint32      { v, _ := m.LerComErro(endereco); return v }
func (m *Memory) Escrever(endereco, valor uint32) { _ = m.EscreverComErro(endereco, valor) }
