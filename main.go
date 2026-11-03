package main

import "fmt"

func main() {
	// TESTE BSWAP
	fmt.Println("===== TESTE BSWAP =====")

	valor := uint32(0x12345678)
	resultado := BSWAP(valor)

	fmt.Printf("Original:  0x%08X\n", valor)
	fmt.Printf("Resultado: 0x%08X\n", resultado)

	// TESTE CPU
	fmt.Println("\n===== TESTE CPU =====")

	testes := []struct {
		nome string
		cod  uint32
	}{
		{"ADD", 0x002081B3},
		{"SUB", 0x402081B3},
		{"SLL", 0x002091B3},
		{"SLT", 0x0020A1B3},
		{"SLTU", 0x0020B1B3},
		{"XOR", 0x0020C1B3},
		{"SRL", 0x0020D1B3},
		{"SRA", 0x4020D1B3},
		{"OR", 0x0020E1B3},
		{"AND", 0x0020F1B3},
	}

	for _, teste := range testes {
		cpu := NovaCPU()

		cpu.EscreverRegistrador(1, 20)
		cpu.EscreverRegistrador(2, 2)

		cpu.Executar(teste.cod)

		rd := uint8((teste.cod >> 7) & 0x1F)

		fmt.Printf("%s: %d\n", teste.nome, cpu.LerRegistrador(rd))
	}
    fmt.Println("\n===== TESTE TIPO I =====")

testesI := []struct {
	nome string
	cod  uint32
	rd   uint8
}{
	{"ADDI", 0x00508193, 3},
	{"SLTI", 0x0050A193, 3},
	{"SLTIU", 0x0050B193, 3},
	{"XORI", 0x0050C193, 3},
	{"ORI", 0x0050E193, 3},
	{"ANDI", 0x0050F193, 3},
	{"SLLI", 0x00209193, 3},
	{"SRLI", 0x0020D193, 3},
	{"SRAI", 0x4020D193, 3},
}

    for _, teste := range testesI {
        cpu := NovaCPU()
        cpu.EscreverRegistrador(1, 20)

        cpu.Executar(teste.cod)

        fmt.Printf("%s: %d\n", teste.nome, cpu.LerRegistrador(teste.rd))
    }

    fmt.Println("\n===== TESTE MEMORIA =====")

memoria := NovaMemoria()
cpu := NovaCPU()

cpu.EscreverRegistrador(1, 100)
cpu.EscreverRegistrador(2, 1234)

// SW x2, 0(x1)
instrucaoSW := uint32(0x0020A023)
cpu.ExecutarMemoria(instrucaoSW, memoria)

fmt.Println("Valor armazenado:", memoria.Ler(100))

// LW x3, 0(x1)
instrucaoLW := uint32(0x0000A183)
cpu.ExecutarMemoria(instrucaoLW, memoria)

fmt.Println("Valor carregado:", cpu.LerRegistrador(3))

fmt.Println("\n===== TESTE BRANCH =====")

testesBranch := []struct {
	nome string
	cod  uint32
}{
	{"BEQ", 0x00208463},
	{"BNE", 0x00209463},
	{"BLT", 0x0020C463},
	{"BGE", 0x0020D463},
	{"BLTU", 0x0020E463},
	{"BGEU", 0x0020F463},
}

for _, teste := range testesBranch {
	cpu := NovaCPU()
	cpu.EscreverRegistrador(1, 10)
	cpu.EscreverRegistrador(2, 10)

	cpu.ExecutarBranch(teste.cod)

	fmt.Printf("%s - PC: %d\n", teste.nome, cpu.PC)
}
fmt.Println("\n===== TESTE MAPA DE MEMORIA =====")

memoriaMapa := NovaMemoria()

// Teste RAM
memoriaMapa.Escrever(0x00000, 1234)
fmt.Println("RAM:", memoriaMapa.Ler(0x00000))

// Teste VRAM
memoriaMapa.Escrever(0x80000, 5678)
fmt.Println("VRAM:", memoriaMapa.Ler(0x80000))

// Teste endereço reservado
memoriaMapa.Escrever(0x90000, 9999)
fmt.Println("Reservado:", memoriaMapa.Ler(0x90000))
}
