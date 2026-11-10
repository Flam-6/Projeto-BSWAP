
package main

import (
	"encoding/binary"
	"fmt"
)

const (
	RAMInicio uint32 = 0x00000
	RAMFim    uint32 = 0x7FFFF

	VRAMInicio uint32 = 0x80000
	VRAMFim    uint32 = 0x8FFFF

	ReservadoInicio uint32 = 0x90000
	ReservadoFim    uint32 = 0x9FBFF

	PerifericosInicio uint32 = 0x9FC00
	PerifericosFim    uint32 = 0x9FFFF
)

type Memory struct {
	RAM         []byte
	VRAM        []byte
	Perifericos []byte
}

func NovaMemoria() *Memory {
	return &Memory{
		RAM:         make([]byte, RAMFim-RAMInicio+1),
		VRAM:        make([]byte, VRAMFim-VRAMInicio+1),
		Perifericos: make([]byte, PerifericosFim-PerifericosInicio+1),
	}
}

func (m *Memory) LerComErro(endereco uint32) (uint32, error) {
	if m == nil {
		return 0, fmt.Errorf("memoria nao inicializada")
	}

	if endereco%4 != 0 {
		return 0, fmt.Errorf("endereco desalinhado: 0x%08X", endereco)
	}

	if endereco >= RAMInicio && endereco <= RAMFim-3 {
		pos := int(endereco - RAMInicio)
		if len(m.RAM) < pos+4 {
			return 0, fmt.Errorf("RAM menor que o esperado")
		}
		return binary.LittleEndian.Uint32(m.RAM[pos : pos+4]), nil
	}

	if endereco >= VRAMInicio && endereco <= VRAMFim-3 {
		pos := int(endereco - VRAMInicio)
		if len(m.VRAM) < pos+4 {
			return 0, fmt.Errorf("VRAM menor que o esperado")
		}
		return binary.LittleEndian.Uint32(m.VRAM[pos : pos+4]), nil
	}

	if endereco >= PerifericosInicio && endereco <= PerifericosFim-3 {
		pos := int(endereco - PerifericosInicio)
		if len(m.Perifericos) < pos+4 {
			return 0, fmt.Errorf("memoria de perifericos menor que o esperado")
		}
		return binary.LittleEndian.Uint32(m.Perifericos[pos : pos+4]), nil
	}

	return 0, fmt.Errorf("endereco fora das regioes implementadas: 0x%08X", endereco)
}

func (m *Memory) EscreverComErro(endereco uint32, valor uint32) error {
	if m == nil {
		return fmt.Errorf("memoria nao inicializada")
	}

	if endereco%4 != 0 {
		return fmt.Errorf("endereco desalinhado: 0x%08X", endereco)
	}

	if endereco >= RAMInicio && endereco <= RAMFim-3 {
		pos := int(endereco - RAMInicio)
		if len(m.RAM) < pos+4 {
			return fmt.Errorf("RAM menor que o esperado")
		}
		binary.LittleEndian.PutUint32(m.RAM[pos:pos+4], valor)
		return nil
	}

	if endereco >= VRAMInicio && endereco <= VRAMFim-3 {
		pos := int(endereco - VRAMInicio)
		if len(m.VRAM) < pos+4 {
			return fmt.Errorf("VRAM menor que o esperado")
		}
		binary.LittleEndian.PutUint32(m.VRAM[pos:pos+4], valor)
		return nil
	}

	if endereco >= PerifericosInicio && endereco <= PerifericosFim-3 {
		pos := int(endereco - PerifericosInicio)
		if len(m.Perifericos) < pos+4 {
			return fmt.Errorf("memoria de perifericos menor que o esperado")
		}
		binary.LittleEndian.PutUint32(m.Perifericos[pos:pos+4], valor)
		return nil
	}

	return fmt.Errorf("endereco fora das regioes implementadas: 0x%08X", endereco)
}

// Mantém compatibilidade com o restante do simulador.
func (m *Memory) Ler(endereco uint32) uint32 {
	valor, err := m.LerComErro(endereco)
	if err != nil {
		return 0
	}
	return valor
}

func (m *Memory) Escrever(endereco uint32, valor uint32) {
	_ = m.EscreverComErro(endereco, valor)
}
