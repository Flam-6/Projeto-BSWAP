package main

import "fmt"

const (
	OpcodeBSWAP   uint32 = 0x0B
	InstrucaoMRET uint32 = 0x30200073 // Retorno de interrupcao (mecanismo didatico)
)

type CPU struct {
	Registradores              [32]uint32
	PC                         uint32
	InstrucoesExecutadas       uint64
	EmInterrupcao              bool
	enderecoRetornoInterrupcao uint32
}

func NovaCPU() *CPU { return &CPU{} }
func (cpu *CPU) LerRegistrador(reg uint8) uint32 {
	if reg == 0 || reg >= 32 {
		return 0
	}
	return cpu.Registradores[reg]
}
func (cpu *CPU) EscreverRegistrador(reg uint8, valor uint32) {
	if reg > 0 && reg < 32 {
		cpu.Registradores[reg] = valor
	}
}

func sinal12(v uint32) int32 { return int32(v<<20) >> 20 }
func imediatoB(inst uint32) int32 {
	v := ((inst>>31)&1)<<12 | ((inst>>7)&1)<<11 | ((inst>>25)&0x3F)<<5 | ((inst>>8)&0xF)<<1
	return int32(v<<19) >> 19
}
func imediatoS(inst uint32) int32 { v := ((inst >> 25) << 5) | ((inst >> 7) & 0x1F); return sinal12(v) }

// Executar executa instruções aritméticas/lógicas dos formatos R e I.
func (cpu *CPU) Executar(inst uint32) {
	if err := cpu.executarRI(inst); err == nil {
		cpu.PC += 4
	}
}

func (cpu *CPU) executarRI(inst uint32) error {
	opcode := inst & 0x7F
	rd := uint8((inst >> 7) & 31)
	f3 := (inst >> 12) & 7
	rs1 := uint8((inst >> 15) & 31)
	rs2 := uint8((inst >> 20) & 31)
	f7 := (inst >> 25) & 0x7F
	a, b := cpu.LerRegistrador(rs1), cpu.LerRegistrador(rs2)
	var resultado uint32
	switch opcode {
	case 0x33:
		shamt := b & 31
		switch f3 {
		case 0:
			if f7 == 0 {
				resultado = a + b
			} else if f7 == 0x20 {
				resultado = a - b
			} else {
				return fmt.Errorf("funct7 invalido para operacao R")
			}
		case 1:
			if f7 != 0 {
				return fmt.Errorf("SLL com funct7 invalido")
			}
			resultado = a << shamt
		case 2:
			if f7 != 0 {
				return fmt.Errorf("SLT com funct7 invalido")
			}
			if int32(a) < int32(b) {
				resultado = 1
			}
		case 3:
			if f7 != 0 {
				return fmt.Errorf("SLTU com funct7 invalido")
			}
			if a < b {
				resultado = 1
			}
		case 4:
			if f7 != 0 {
				return fmt.Errorf("XOR com funct7 invalido")
			}
			resultado = a ^ b
		case 5:
			if f7 == 0 {
				resultado = a >> shamt
			} else if f7 == 0x20 {
				resultado = uint32(int32(a) >> shamt)
			} else {
				return fmt.Errorf("funct7 invalido para deslocamento")
			}
		case 6:
			if f7 != 0 {
				return fmt.Errorf("OR com funct7 invalido")
			}
			resultado = a | b
		case 7:
			if f7 != 0 {
				return fmt.Errorf("AND com funct7 invalido")
			}
			resultado = a & b
		}
	case 0x13:
		imm := uint32(sinal12(inst >> 20))
		shamt := (inst >> 20) & 31
		switch f3 {
		case 0:
			resultado = a + imm
		case 2:
			if int32(a) < int32(imm) {
				resultado = 1
			}
		case 3:
			if a < imm {
				resultado = 1
			}
		case 4:
			resultado = a ^ imm
		case 6:
			resultado = a | imm
		case 7:
			resultado = a & imm
		case 1:
			if f7 != 0 {
				return fmt.Errorf("SLLI com funct7 invalido")
			}
			resultado = a << shamt
		case 5:
			if f7 == 0 {
				resultado = a >> shamt
			} else if f7 == 0x20 {
				resultado = uint32(int32(a) >> shamt)
			} else {
				return fmt.Errorf("funct7 invalido para SRLI/SRAI")
			}
		}
	default:
		return fmt.Errorf("opcode nao e R/I")
	}
	cpu.EscreverRegistrador(rd, resultado)
	return nil
}

func (cpu *CPU) executarMemoria(inst uint32, bus *Bus) error {
	opcode := inst & 0x7F
	f3 := (inst >> 12) & 7
	rd := uint8((inst >> 7) & 31)
	rs1 := uint8((inst >> 15) & 31)
	rs2 := uint8((inst >> 20) & 31)
	if f3 != 2 {
		return fmt.Errorf("somente LW e SW (palavra de 32 bits) sao suportadas")
	}
	if opcode == 0x03 {
		endereco := uint32(int64(int32(cpu.LerRegistrador(rs1))) + int64(int32(sinal12(inst>>20))))
		v, err := bus.LerComErro(endereco)
		if err != nil {
			return err
		}
		cpu.EscreverRegistrador(rd, v)
		return nil
	}
	if opcode == 0x23 {
		endereco := uint32(int64(int32(cpu.LerRegistrador(rs1))) + int64(imediatoS(inst)))
		return bus.EscreverComErro(endereco, cpu.LerRegistrador(rs2))
	}
	return fmt.Errorf("opcode de memoria invalido")
}

func (cpu *CPU) executarBranch(inst uint32) error {
	if inst&0x7F != 0x63 {
		return fmt.Errorf("opcode nao e branch")
	}
	f3 := (inst >> 12) & 7
	a := cpu.LerRegistrador(uint8((inst >> 15) & 31))
	b := cpu.LerRegistrador(uint8((inst >> 20) & 31))
	take := false
	switch f3 {
	case 0:
		take = a == b
	case 1:
		take = a != b
	case 4:
		take = int32(a) < int32(b)
	case 5:
		take = int32(a) >= int32(b)
	case 6:
		take = a < b
	case 7:
		take = a >= b
	default:
		return fmt.Errorf("funct3 de branch invalido")
	}
	if take {
		cpu.PC = uint32(int64(cpu.PC) + int64(imediatoB(inst)))
	} else {
		cpu.PC += 4
	}
	return nil
}

func (cpu *CPU) ExecutarBranch(inst uint32) { _ = cpu.executarBranch(inst) }
func (cpu *CPU) ExecutarMemoria(inst uint32, memoria *Memory) {
	bus := NovoBus(memoria)
	_ = cpu.executarMemoria(inst, bus)
	cpu.PC += 4
}
func (cpu *CPU) ExecutarMemoriaBus(inst uint32, bus *Bus) {
	if cpu.executarMemoria(inst, bus) == nil {
		cpu.PC += 4
	}
}
func (cpu *CPU) ExecutarBSWAP(inst uint32) {
	rd := uint8((inst >> 7) & 31)
	rs1 := uint8((inst >> 15) & 31)
	cpu.EscreverRegistrador(rd, BSWAP(cpu.LerRegistrador(rs1)))
	cpu.PC += 4
}

// CicloComErro executa um ciclo completo. Uma interrupcao pendente e atendida antes do fetch.
func (cpu *CPU) CicloComErro(bus *Bus) error {
	if cpu == nil || bus == nil {
		return fmt.Errorf("CPU ou barramento nao inicializado")
	}
	if vetor, ok := bus.consumirInterrupcao(); ok && !cpu.EmInterrupcao {
		cpu.enderecoRetornoInterrupcao = cpu.PC
		cpu.EmInterrupcao = true
		cpu.PC = vetor
	}
	inst, err := bus.LerComErro(cpu.PC)
	if err != nil {
		return fmt.Errorf("fetch no PC 0x%08X: %w", cpu.PC, err)
	}
	pcAntes := cpu.PC
	switch inst & 0x7F {
	case 0x33, 0x13:
		err = cpu.executarRI(inst)
		if err == nil {
			cpu.PC += 4
		}
	case 0x03, 0x23:
		err = cpu.executarMemoria(inst, bus)
		if err == nil {
			cpu.PC += 4
		}
	case 0x63:
		err = cpu.executarBranch(inst)
	case OpcodeBSWAP:
		cpu.ExecutarBSWAP(inst)
	case 0x73:
		if inst != InstrucaoMRET {
			err = fmt.Errorf("instrucao SYSTEM nao suportada: 0x%08X", inst)
		} else {
			err = cpu.RetornarDeInterrupcao()
		}
	default:
		err = fmt.Errorf("instrucao desconhecida: 0x%08X", inst)
	}
	if err != nil {
		cpu.PC = pcAntes
		return fmt.Errorf("instrucao em 0x%08X: %w", pcAntes, err)
	}
	cpu.InstrucoesExecutadas++
	bus.notificarInstrucao(cpu.InstrucoesExecutadas)
	return nil
}

// Ciclo preserva a interface simples usada na demonstracao; erros sao apresentados no terminal.
func (cpu *CPU) Ciclo(bus *Bus) {
	if err := cpu.CicloComErro(bus); err != nil {
		fmt.Println("Erro na CPU:", err)
	}
}

// RetornarDeInterrupcao restaura o PC salvo antes do atendimento da interrupcao.
func (cpu *CPU) RetornarDeInterrupcao() error {
	if cpu == nil || !cpu.EmInterrupcao {
		return fmt.Errorf("nao ha interrupcao em atendimento")
	}
	cpu.PC = cpu.enderecoRetornoInterrupcao
	cpu.EmInterrupcao = false
	return nil
}
