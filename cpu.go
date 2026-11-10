package main

import "fmt"

type CPU struct {
	Registradores [32]uint32
	PC            uint32
}

func NovaCPU() *CPU {
	return &CPU{}
}

func (cpu *CPU) LerRegistrador(reg uint8) uint32 {
	if reg == 0 {
		return 0
	}
	return cpu.Registradores[reg]
}

func (cpu *CPU) EscreverRegistrador(reg uint8, valor uint32) {
	if reg == 0 {
		return
	}
	cpu.Registradores[reg] = valor
}

func (cpu *CPU) Executar(instrucao uint32) {
	opcode := instrucao & 0x7F
	rd := uint8((instrucao >> 7) & 0x1F)
	funct3 := (instrucao >> 12) & 0x7
	rs1 := uint8((instrucao >> 15) & 0x1F)
	rs2 := uint8((instrucao >> 20) & 0x1F)
	funct7 := (instrucao >> 25) & 0x7F

	valor1 := cpu.LerRegistrador(rs1)
	valor2 := cpu.LerRegistrador(rs2)

	switch opcode {
	case 0x33:
		deslocamento := valor2 & 0x1F

		switch funct3 {
		case 0:
			if funct7 == 0x20 {
				cpu.EscreverRegistrador(rd, valor1-valor2)
			} else if funct7 == 0 {
				cpu.EscreverRegistrador(rd, valor1+valor2)
			}
		case 1:
			if funct7 == 0 {
				cpu.EscreverRegistrador(rd, valor1<<deslocamento)
			}
		case 2:
			if funct7 == 0 && int32(valor1) < int32(valor2) {
				cpu.EscreverRegistrador(rd, 1)
			} else if funct7 == 0 {
				cpu.EscreverRegistrador(rd, 0)
			}
		case 3:
			if funct7 == 0 && valor1 < valor2 {
				cpu.EscreverRegistrador(rd, 1)
			} else if funct7 == 0 {
				cpu.EscreverRegistrador(rd, 0)
			}
		case 4:
			if funct7 == 0 {
				cpu.EscreverRegistrador(rd, valor1^valor2)
			}
		case 5:
			if funct7 == 0 {
				cpu.EscreverRegistrador(rd, valor1>>deslocamento)
			} else if funct7 == 0x20 {
				cpu.EscreverRegistrador(rd, uint32(int32(valor1)>>deslocamento))
			}
		case 6:
			if funct7 == 0 {
				cpu.EscreverRegistrador(rd, valor1|valor2)
			}
		case 7:
			if funct7 == 0 {
				cpu.EscreverRegistrador(rd, valor1&valor2)
			}
		}

	case 0x13:
		imediato := uint32(int32(instrucao) >> 20)
		deslocamento := (instrucao >> 20) & 0x1F

		switch funct3 {
		case 0:
			cpu.EscreverRegistrador(rd, valor1+imediato)
		case 2:
			if int32(valor1) < int32(imediato) {
				cpu.EscreverRegistrador(rd, 1)
			} else {
				cpu.EscreverRegistrador(rd, 0)
			}
		case 3:
			if valor1 < imediato {
				cpu.EscreverRegistrador(rd, 1)
			} else {
				cpu.EscreverRegistrador(rd, 0)
			}
		case 4:
			cpu.EscreverRegistrador(rd, valor1^imediato)
		case 6:
			cpu.EscreverRegistrador(rd, valor1|imediato)
		case 7:
			cpu.EscreverRegistrador(rd, valor1&imediato)
		case 1:
			if funct7 == 0 {
				cpu.EscreverRegistrador(rd, valor1<<deslocamento)
			}
		case 5:
			if funct7 == 0x20 {
				cpu.EscreverRegistrador(rd, uint32(int32(valor1)>>deslocamento))
			} else if funct7 == 0 {
				cpu.EscreverRegistrador(rd, valor1>>deslocamento)
			}
		}

	default:
		return
	}

	cpu.PC += 4
}

func (cpu *CPU) ExecutarMemoria(instrucao uint32, memoria *Memory) {
	opcode := instrucao & 0x7F
	rd := uint8((instrucao >> 7) & 0x1F)
	funct3 := (instrucao >> 12) & 0x7
	rs1 := uint8((instrucao >> 15) & 0x1F)
	rs2 := uint8((instrucao >> 20) & 0x1F)

	switch opcode {
	case 0x03:
		if funct3 != 2 {
			return
		}

		imediato := int32(instrucao) >> 20
		endereco := uint32(int32(cpu.LerRegistrador(rs1)) + imediato)

		cpu.EscreverRegistrador(rd, memoria.Ler(endereco))

	case 0x23:
		if funct3 != 2 {
			return
		}

		imediato := int32(
			((instrucao >> 25) << 5) | ((instrucao >> 7) & 0x1F),
		)

		if imediato&0x800 != 0 {
			imediato |= ^int32(0x7FF)
		}

		endereco := uint32(int32(cpu.LerRegistrador(rs1)) + imediato)
		memoria.Escrever(endereco, cpu.LerRegistrador(rs2))

	default:
		return
	}

	cpu.PC += 4

}
func (cpu *CPU) ExecutarBranch(instrucao uint32) {
	opcode := instrucao & 0x7F

	if opcode != 0x63 {
		return
	}

	funct3 := (instrucao >> 12) & 0x7
	rs1 := uint8((instrucao >> 15) & 0x1F)
	rs2 := uint8((instrucao >> 20) & 0x1F)

	valor1 := cpu.LerRegistrador(rs1)
	valor2 := cpu.LerRegistrador(rs2)

	imediato := int32(
		((instrucao >> 31) & 0x1) << 12 |
			((instrucao >> 7) & 0x1) << 11 |
			((instrucao >> 25) & 0x3F) << 5 |
			((instrucao >> 8) & 0xF) << 1,
	)

	if imediato&0x1000 != 0 {
		imediato |= ^int32(0x1FFF)
	}

	desviar := false

	switch funct3 {
	case 0: // BEQ
		desviar = valor1 == valor2
	case 1: // BNE
		desviar = valor1 != valor2
	case 4: // BLT
		desviar = int32(valor1) < int32(valor2)
	case 5: // BGE
		desviar = int32(valor1) >= int32(valor2)
	case 6: // BLTU
		desviar = valor1 < valor2
	case 7: // BGEU
		desviar = valor1 >= valor2
	default:
		return
	}

	if desviar {
		cpu.PC = uint32(int32(cpu.PC) + imediato)
	} else {
		cpu.PC += 4
	}
}


func (cpu *CPU) ExecutarMemoriaBus(instrucao uint32, bus *Bus) {
	opcode := instrucao & 0x7F
	rd := uint8((instrucao >> 7) & 0x1F)
	funct3 := (instrucao >> 12) & 0x7
	rs1 := uint8((instrucao >> 15) & 0x1F)
	rs2 := uint8((instrucao >> 20) & 0x1F)

	switch opcode {
	case 0x03: // LW
		if funct3 != 2 {
			return
		}

		imediato := int32(instrucao) >> 20
		endereco := uint32(int32(cpu.LerRegistrador(rs1)) + imediato)

		valor := bus.Ler(endereco)
		cpu.EscreverRegistrador(rd, valor)

	case 0x23: // SW
		if funct3 != 2 {
			return
		}

		imediato := int32(
			((instrucao >> 25) << 5) | ((instrucao >> 7) & 0x1F),
		)

		if imediato&0x800 != 0 {
			imediato |= ^int32(0x7FF)
		}

		endereco := uint32(int32(cpu.LerRegistrador(rs1)) + imediato)
		valor := cpu.LerRegistrador(rs2)

		bus.Escrever(endereco, valor)

	default:
		return
	}

	cpu.PC += 4
}



func (cpu *CPU) Ciclo(bus *Bus) {
	// FETCH
	instrucao := bus.Ler(cpu.PC)

	// DECODE
	opcode := instrucao & 0x7F

	// EXECUTE
	switch opcode {
	case 0x33, 0x13:
		cpu.Executar(instrucao)

	case 0x03, 0x23:
		cpu.ExecutarMemoriaBus(instrucao, bus)

	case 0x63:
		cpu.ExecutarBranch(instrucao)

	case 0x0B:
		cpu.ExecutarBSWAP(instrucao)

	default:
		fmt.Printf("Instrucao desconhecida: 0x%08X\n", instrucao)
		cpu.PC += 4
	}
}

func (cpu *CPU) ExecutarBSWAP(instrucao uint32) {
	rd := uint8((instrucao >> 7) & 0x1F)
	rs1 := uint8((instrucao >> 15) & 0x1F)

	valor := cpu.LerRegistrador(rs1)
	resultado := BSWAP(valor)

	cpu.EscreverRegistrador(rd, resultado)
	cpu.PC += 4
}

