package main

import (
	"fmt"
	"os"
	"strings"
)

func codificarI(imm int32, rs1, funct3, rd uint32, opcode uint32) uint32 {
	return (uint32(imm)&0xFFF)<<20 | rs1<<15 | funct3<<12 | rd<<7 | opcode
}
func codificarR(funct7, rs2, rs1, funct3, rd uint32) uint32 {
	return funct7<<25 | rs2<<20 | rs1<<15 | funct3<<12 | rd<<7 | 0x33
}
func codificarS(imm int32, rs2, rs1 uint32) uint32 {
	u := uint32(imm) & 0xFFF
	return ((u >> 5) << 25) | rs2<<20 | rs1<<15 | 2<<12 | (u&0x1F)<<7 | 0x23
}

func codificarB(imm int32, rs2, rs1, funct3 uint32) uint32 {
	u := uint32(imm) & 0x1FFF
	return ((u>>12)&1)<<31 | ((u>>5)&0x3F)<<25 | rs2<<20 | rs1<<15 | funct3<<12 | ((u>>1)&0xF)<<8 | ((u>>11)&1)<<7 | 0x63
}

func palavraASCII(texto string) uint32 {
	var b [4]byte
	copy(b[:], []byte(texto))
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "teclado" {
		ExecutarDemoTeclado(os.Stdin, os.Stdout)
		return
	}
	fmt.Println("====================================")
	fmt.Println("       SIMULADOR RISC-V RV32I")
	fmt.Println("====================================")

	memoria := NovaMemoria()
	bus := NovoBus(memoria)
	cpu := NovaCPU()
	// A demonstracao carrega os registradores fonte e executa SW para preencher a VRAM.
	cpu.EscreverRegistrador(7, VRAMInicio)
	palavras := []string{"RISC", "-V R", "V32I", " + B", "SWAP", "!"}
	for i, p := range palavras {
		cpu.EscreverRegistrador(uint8(8+i), palavraASCII(p))
	}

	programa := make([]uint32, 0, 16)
	for i := range palavras {
		programa = append(programa, codificarS(int32(i*4), uint32(8+i), 7))
	}
	// ADDI x1, x0, 20; ADDI x2, x0, 22; ADD x3, x1, x2.
	programa = append(programa, codificarI(20, 0, 0, 1, 0x13), codificarI(22, 0, 0, 2, 0x13), codificarR(0, 2, 1, 0, 3))
	// BSWAP x5,x6; SW x5,256(x0); LW x4,256(x0).
	programa = append(programa, 0x0003028B, codificarS(256, 5, 0), codificarI(256, 0, 2, 4, 0x03))
	// BEQ x1,x1,+8 desvia sobre uma instrução e demonstra o fluxo condicional.
	programa = append(programa, codificarB(8, 1, 1, 0), codificarI(99, 0, 0, 14, 0x13), codificarI(7, 0, 0, 14, 0x13))
	cpu.EscreverRegistrador(6, 0x12345678)
	for i, inst := range programa {
		if err := memoria.EscreverComErro(uint32(i*4), inst); err != nil {
			panic(err)
		}
	}

	fmt.Println("\n[1] E/S PROGRAMADA: SW PARA VRAM")
	fmt.Println("A CPU exibira a VRAM a cada 6 instrucoes executadas.")
	bus.IntervaloVideo = 6
	bus.AoAtualizarVideo = func(m *Memory) { ExibirVRAM(m) }
	limitePrograma := uint32(len(programa) * 4)
	for cpu.PC < limitePrograma {
		if err := cpu.CicloComErro(bus); err != nil {
			fmt.Println("Falha na demonstracao:", err)
			return
		}
	}

	fmt.Println("\n[2] CPU E INSTRUCAO PERSONALIZADA BSWAP")
	fmt.Printf("ADD: x3 = %d + %d = %d\n", cpu.LerRegistrador(1), cpu.LerRegistrador(2), cpu.LerRegistrador(3))
	fmt.Printf("BSWAP: x6 = 0x%08X -> x5 = 0x%08X\n", cpu.LerRegistrador(6), cpu.LerRegistrador(5))
	fmt.Printf("LW: x4 = 0x%08X\n", cpu.LerRegistrador(4))
	fmt.Printf("BEQ: x14 = %d (a instrucao intermediaria foi ignorada)\n", cpu.LerRegistrador(14))
	fmt.Printf("Instrucoes executadas: %d | PC: 0x%08X\n", cpu.InstrucoesExecutadas, cpu.PC)

	fmt.Println("\n[3] CONFERENCIA DA VRAM")
	var saida strings.Builder
	ExibirVRAMEm(memoria, &saida)
	fmt.Print(saida.String())
	fmt.Printf("\n[4] TESTES AUTOMATIZADOS: go test -v\n")
}
