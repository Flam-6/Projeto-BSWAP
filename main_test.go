package main

import "testing"

func TestBSWAP(t *testing.T) {
	resultado := BSWAP(0x12345678)

	if resultado != 0x78563412 {
		t.Errorf("BSWAP incorreto: esperado 0x78563412, recebido 0x%08X", resultado)
	}
}

func TestInstrucoesR(t *testing.T) {
	testes := []struct {
		nome     string
		cod      uint32
		esperado uint32
	}{
		{"ADD", 0x002081B3, 22},
		{"SUB", 0x402081B3, 18},
		{"SLL", 0x002091B3, 80},
		{"SLT", 0x0020A1B3, 0},
		{"SLTU", 0x0020B1B3, 0},
		{"XOR", 0x0020C1B3, 22},
		{"SRL", 0x0020D1B3, 5},
		{"SRA", 0x4020D1B3, 5},
		{"OR", 0x0020E1B3, 22},
		{"AND", 0x0020F1B3, 0},
	}

	for _, teste := range testes {
		t.Run(teste.nome, func(t *testing.T) {
			cpu := NovaCPU()
			cpu.EscreverRegistrador(1, 20)
			cpu.EscreverRegistrador(2, 2)

			cpu.Executar(teste.cod)

			resultado := cpu.LerRegistrador(3)

			if resultado != teste.esperado {
				t.Errorf("esperado %d, recebido %d", teste.esperado, resultado)
			}
		})
	}
}

func TestInstrucoesI(t *testing.T) {
	testes := []struct {
		nome     string
		cod      uint32
		esperado uint32
	}{
		{"ADDI", 0x00508193, 25},
		{"SLTI", 0x0050A193, 0},
		{"SLTIU", 0x0050B193, 0},
		{"XORI", 0x0050C193, 17},
		{"ORI", 0x0050E193, 21},
		{"ANDI", 0x0050F193, 4},
		{"SLLI", 0x00209193, 80},
		{"SRLI", 0x0020D193, 5},
		{"SRAI", 0x4020D193, 5},
	}

	for _, teste := range testes {
		t.Run(teste.nome, func(t *testing.T) {
			cpu := NovaCPU()
			cpu.EscreverRegistrador(1, 20)

			cpu.Executar(teste.cod)

			resultado := cpu.LerRegistrador(3)

			if resultado != teste.esperado {
				t.Errorf("esperado %d, recebido %d", teste.esperado, resultado)
			}
		})
	}
}

func TestMemoria(t *testing.T) {
	memoria := NovaMemoria()

	err := memoria.EscreverComErro(100, 1234)
	if err != nil {
		t.Fatal(err)
	}

	resultado, err := memoria.LerComErro(100)
	if err != nil {
		t.Fatal(err)
	}

	if resultado != 1234 {
		t.Errorf("esperado 1234, recebido %d", resultado)
	}
}

func TestMemoriaRegioes(t *testing.T) {
	memoria := NovaMemoria()

	testes := []struct {
		nome     string
		endereco uint32
		valor    uint32
	}{
		{"RAM", RAMInicio, 1234},
		{"VRAM", VRAMInicio, 5678},
		{"Perifericos", PerifericosInicio, 9876},
	}

	for _, teste := range testes {
		t.Run(teste.nome, func(t *testing.T) {
			err := memoria.EscreverComErro(teste.endereco, teste.valor)
			if err != nil {
				t.Fatal(err)
			}

			resultado, err := memoria.LerComErro(teste.endereco)
			if err != nil {
				t.Fatal(err)
			}

			if resultado != teste.valor {
				t.Errorf("esperado %d, recebido %d", teste.valor, resultado)
			}
		})
	}
}

func TestMemoriaRejeitaEnderecosInvalidos(t *testing.T) {
	memoria := NovaMemoria()

	_, err := memoria.LerComErro(0x90000)
	if err == nil {
		t.Error("esperava erro ao ler endereco reservado")
	}

	err = memoria.EscreverComErro(1, 1234)
	if err == nil {
		t.Error("esperava erro ao escrever em endereco desalinhado")
	}

	_, err = memoria.LerComErro(RAMFim)
	if err == nil {
		t.Error("esperava erro ao ler palavra fora dos limites da RAM")
	}
}

func TestBarramento(t *testing.T) {
	memoria := NovaMemoria()
	bus := NovoBus(memoria)

	err := bus.EscreverComErro(4, 4321)
	if err != nil {
		t.Fatal(err)
	}

	resultado, err := bus.LerComErro(4)
	if err != nil {
		t.Fatal(err)
	}

	if resultado != 4321 {
		t.Errorf("esperado 4321, recebido %d", resultado)
	}
}

func TestCPUComBarramento(t *testing.T) {
	memoria := NovaMemoria()
	bus := NovoBus(memoria)
	cpu := NovaCPU()

	cpu.EscreverRegistrador(1, 100)
	cpu.EscreverRegistrador(2, 9876)

	cpu.ExecutarMemoriaBus(0x0020A023, bus)
	cpu.ExecutarMemoriaBus(0x0000A183, bus)

	if resultado := cpu.LerRegistrador(3); resultado != 9876 {
		t.Errorf("esperado 9876, recebido %d", resultado)
	}
}

func TestBranch(t *testing.T) {
	testes := []struct {
		nome     string
		cod      uint32
		esperado uint32
	}{
		{"BEQ", 0x00208463, 8},
		{"BNE", 0x00209463, 4},
		{"BLT", 0x0020C463, 4},
		{"BGE", 0x0020D463, 8},
		{"BLTU", 0x0020E463, 4},
		{"BGEU", 0x0020F463, 8},
	}

	for _, teste := range testes {
		t.Run(teste.nome, func(t *testing.T) {
			cpu := NovaCPU()
			cpu.EscreverRegistrador(1, 10)
			cpu.EscreverRegistrador(2, 10)

			cpu.ExecutarBranch(teste.cod)

			if cpu.PC != teste.esperado {
				t.Errorf("PC esperado %d, recebido %d", teste.esperado, cpu.PC)
			}
		})
	}
}

func TestCicloFetchDecodeExecute(t *testing.T) {
	memoria := NovaMemoria()
	bus := NovoBus(memoria)
	cpu := NovaCPU()

	memoria.Escrever(0, 0x00A00093)
	memoria.Escrever(4, 0x01400113)
	memoria.Escrever(8, 0x002081B3)

	cpu.Ciclo(bus)
	cpu.Ciclo(bus)
	cpu.Ciclo(bus)

	if cpu.LerRegistrador(1) != 10 {
		t.Errorf("x1 deveria ser 10")
	}

	if cpu.LerRegistrador(2) != 20 {
		t.Errorf("x2 deveria ser 20")
	}

	if cpu.LerRegistrador(3) != 30 {
		t.Errorf("x3 deveria ser 30")
	}

	if cpu.PC != 12 {
		t.Errorf("PC deveria ser 12, recebido %d", cpu.PC)
	}
}

func TestBSWAPNoCicloDaCPU(t *testing.T) {
	memoria := NovaMemoria()
	bus := NovoBus(memoria)
	cpu := NovaCPU()

	cpu.EscreverRegistrador(1, 0x12345678)
	memoria.Escrever(0, 0x0000810B)

	cpu.Ciclo(bus)

	if resultado := cpu.LerRegistrador(2); resultado != 0x78563412 {
		t.Errorf("BSWAP esperado 0x78563412, recebido 0x%08X", resultado)
	}

	if cpu.PC != 4 {
		t.Errorf("PC esperado 4, recebido %d", cpu.PC)
	}
}

func TestSequenciaDeInstrucoes(t *testing.T) {
	memoria := NovaMemoria()
	bus := NovoBus(memoria)
	cpu := NovaCPU()

	cpu.EscreverRegistrador(1, 0x12345678)

	memoria.Escrever(0, 0x0000810B)
	memoria.Escrever(4, 0x00110193)

	cpu.Ciclo(bus)
	cpu.Ciclo(bus)

	if cpu.LerRegistrador(2) != 0x78563412 {
		t.Error("resultado incorreto no registrador x2")
	}

	if cpu.LerRegistrador(3) != 0x78563413 {
		t.Error("resultado incorreto no registrador x3")
	}

	if cpu.PC != 8 {
		t.Errorf("PC esperado 8, recebido %d", cpu.PC)
	}
}

func TestInstrucaoInvalidaAvancaPC(t *testing.T) {
	memoria := NovaMemoria()
	bus := NovoBus(memoria)
	cpu := NovaCPU()

	memoria.Escrever(0, 0x0000007F)
	cpu.Ciclo(bus)

	if cpu.PC != 4 {
		t.Errorf("PC esperado 4, recebido %d", cpu.PC)
	}
}

func TestEntradaESaidaVRAM(t *testing.T) {
	memoria := NovaMemoria()

	EscreverTextoVRAM(memoria, "OLA! SIMULADOR RISC-V")

	textoEsperado := "OLA! SIMULADOR RISC-V"

	for i := 0; i < len(textoEsperado); i++ {
		if memoria.VRAM[i] != textoEsperado[i] {
			t.Errorf("caractere incorreto na posicao %d", i)
		}
	}
}

func TestPerifericosPeloBarramento(t *testing.T) {
	memoria := NovaMemoria()
	bus := NovoBus(memoria)

	err := bus.EscreverComErro(PerifericosInicio, 0x12345678)
	if err != nil {
		t.Fatal(err)
	}

	resultado, err := bus.LerComErro(PerifericosInicio)
	if err != nil {
		t.Fatal(err)
	}

	if resultado != 0x12345678 {
		t.Errorf("esperado 0x12345678, recebido 0x%08X", resultado)
	}
}
