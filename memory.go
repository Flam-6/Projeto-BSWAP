
package main

const (
	RAMInicio       uint32 = 0x00000
	RAMFim          uint32 = 0x7FFFF

	VRAMInicio      uint32 = 0x80000
	VRAMFim         uint32 = 0x8FFFF

	ReservadoInicio uint32 = 0x90000
	ReservadoFim    uint32 = 0x9FBFF

	PerifericosInicio uint32 = 0x9FC00
	PerifericosFim    uint32 = 0x9FFFF
)

type Memory struct {
	RAM  []byte
	VRAM []byte
}

func NovaMemoria() *Memory {
	return &Memory{
		RAM:  make([]byte, RAMFim-RAMInicio+1),
		VRAM: make([]byte, VRAMFim-VRAMInicio+1),
	}
}

func (m *Memory) Ler(endereco uint32) uint32 {
	if endereco >= RAMInicio && endereco+3 <= RAMFim {
		pos := endereco - RAMInicio
		return uint32(m.RAM[pos]) |
			uint32(m.RAM[pos+1])<<8 |
			uint32(m.RAM[pos+2])<<16 |
			uint32(m.RAM[pos+3])<<24
	}

	if endereco >= VRAMInicio && endereco+3 <= VRAMFim {
		pos := endereco - VRAMInicio
		return uint32(m.VRAM[pos]) |
			uint32(m.VRAM[pos+1])<<8 |
			uint32(m.VRAM[pos+2])<<16 |
			uint32(m.VRAM[pos+3])<<24
	}

	return 0
}

func (m *Memory) Escrever(endereco uint32, valor uint32) {
	if endereco >= RAMInicio && endereco+3 <= RAMFim {
		pos := endereco - RAMInicio
		m.RAM[pos] = byte(valor)
		m.RAM[pos+1] = byte(valor >> 8)
		m.RAM[pos+2] = byte(valor >> 16)
		m.RAM[pos+3] = byte(valor >> 24)
		return
	}

	if endereco >= VRAMInicio && endereco+3 <= VRAMFim {
		pos := endereco - VRAMInicio
		m.VRAM[pos] = byte(valor)
		m.VRAM[pos+1] = byte(valor >> 8)
		m.VRAM[pos+2] = byte(valor >> 16)
		m.VRAM[pos+3] = byte(valor >> 24)
	}
}

