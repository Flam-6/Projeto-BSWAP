package main

import (
	"bytes"
	"strings"
	"testing"
)

func encI(imm int32, rs1, f3, rd uint32, opcode uint32) uint32 {
	return (uint32(imm)&0xFFF)<<20 | rs1<<15 | f3<<12 | rd<<7 | opcode
}
func encR(f7, rs2, rs1, f3, rd uint32) uint32 {
	return f7<<25 | rs2<<20 | rs1<<15 | f3<<12 | rd<<7 | 0x33
}
func encS(imm int32, rs2, rs1 uint32) uint32 {
	u := uint32(imm) & 0xFFF
	return (u>>5)<<25 | rs2<<20 | rs1<<15 | 2<<12 | (u&31)<<7 | 0x23
}
func encB(imm int32, rs2, rs1, f3 uint32) uint32 {
	u := uint32(imm) & 0x1FFF
	return ((u>>12)&1)<<31 | ((u>>5)&0x3F)<<25 | rs2<<20 | rs1<<15 | f3<<12 | ((u>>1)&0xF)<<8 | ((u>>11)&1)<<7 | 0x63
}

func TestBSWAP(t *testing.T) {
	if got := BSWAP(0x12345678); got != 0x78563412 {
		t.Fatalf("got 0x%08X", got)
	}
}
func TestRegistradorZero(t *testing.T) {
	c := NovaCPU()
	c.EscreverRegistrador(0, 99)
	if c.LerRegistrador(0) != 0 {
		t.Fatal("x0 deve permanecer zero")
	}
}

func TestInstrucoesR(t *testing.T) {
	cases := []struct {
		name       string
		inst       uint32
		a, b, want uint32
	}{
		{"ADD", encR(0, 2, 1, 0, 3), 20, 2, 22}, {"SUB", encR(0x20, 2, 1, 0, 3), 20, 2, 18},
		{"SLL", encR(0, 2, 1, 1, 3), 20, 2, 80}, {"SLT", encR(0, 2, 1, 2, 3), 20, 2, 0},
		{"SLTU", encR(0, 2, 1, 3, 3), 20, 2, 0}, {"XOR", encR(0, 2, 1, 4, 3), 20, 2, 22},
		{"SRL", encR(0, 2, 1, 5, 3), 20, 2, 5}, {"SRA", encR(0x20, 2, 1, 5, 3), 20, 2, 5},
		{"OR", encR(0, 2, 1, 6, 3), 20, 2, 22}, {"AND", encR(0, 2, 1, 7, 3), 20, 2, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NovaCPU()
			c.EscreverRegistrador(1, tc.a)
			c.EscreverRegistrador(2, tc.b)
			if err := c.executarRI(tc.inst); err != nil {
				t.Fatal(err)
			}
			if got := c.LerRegistrador(3); got != tc.want {
				t.Fatalf("want %d got %d", tc.want, got)
			}
		})
	}
}
func TestInstrucoesI(t *testing.T) {
	cases := []struct {
		name    string
		inst    uint32
		a, want uint32
	}{
		{"ADDI", encI(5, 1, 0, 3, 0x13), 20, 25}, {"SLTI", encI(5, 1, 2, 3, 0x13), 20, 0},
		{"SLTIU", encI(5, 1, 3, 3, 0x13), 20, 0}, {"XORI", encI(5, 1, 4, 3, 0x13), 20, 17},
		{"ORI", encI(5, 1, 6, 3, 0x13), 20, 21}, {"ANDI", encI(5, 1, 7, 3, 0x13), 20, 4},
		{"SLLI", encI(2, 1, 1, 3, 0x13), 20, 80}, {"SRLI", encI(2, 1, 5, 3, 0x13), 20, 5},
		{"SRAI", (0x20 << 25) | (2 << 20) | (1 << 15) | (5 << 12) | (3 << 7) | 0x13, 0xFFFFFFF0, 0xFFFFFFFC},
		{"ADDI negativo", encI(-1, 1, 0, 3, 0x13), 20, 19},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NovaCPU()
			c.EscreverRegistrador(1, tc.a)
			if err := c.executarRI(tc.inst); err != nil {
				t.Fatal(err)
			}
			if got := c.LerRegistrador(3); got != tc.want {
				t.Fatalf("want 0x%08X got 0x%08X", tc.want, got)
			}
		})
	}
}
func TestMemoriaMapaEErros(t *testing.T) {
	m := NovaMemoria()
	for _, tc := range []struct {
		name      string
		addr, val uint32
	}{{"RAM", RAMInicio, 123}, {"VRAM", VRAMInicio, 456}, {"Perifericos", PerifericosInicio, 789}} {
		t.Run(tc.name, func(t *testing.T) {
			if err := m.EscreverComErro(tc.addr, tc.val); err != nil {
				t.Fatal(err)
			}
			got, err := m.LerComErro(tc.addr)
			if err != nil || got != tc.val {
				t.Fatalf("got %d err %v", got, err)
			}
		})
	}
	for _, addr := range []uint32{ReservadoInicio, 1, RAMFim, VRAMFim, PerifericosFim} {
		if _, err := m.LerComErro(addr); err == nil {
			t.Errorf("esperava erro para 0x%X", addr)
		}
	}
}
func TestBarramento(t *testing.T) {
	b := NovoBus(NovaMemoria())
	if err := b.EscreverComErro(0x20, 0xCAFEBABE); err != nil {
		t.Fatal(err)
	}
	got, err := b.LerComErro(0x20)
	if err != nil || got != 0xCAFEBABE {
		t.Fatalf("got 0x%X err %v", got, err)
	}
}
func TestCicloFetchDecodeExecute(t *testing.T) {
	m := NovaMemoria()
	b := NovoBus(m)
	c := NovaCPU()
	_ = m.EscreverComErro(0, encI(10, 0, 0, 1, 0x13))
	_ = m.EscreverComErro(4, encI(20, 0, 0, 2, 0x13))
	_ = m.EscreverComErro(8, encR(0, 2, 1, 0, 3))
	for i := 0; i < 3; i++ {
		if err := c.CicloComErro(b); err != nil {
			t.Fatal(err)
		}
	}
	if c.LerRegistrador(3) != 30 || c.PC != 12 {
		t.Fatalf("x3=%d PC=%d", c.LerRegistrador(3), c.PC)
	}
}
func TestLW_SWIncluindoVRAM(t *testing.T) {
	m := NovaMemoria()
	b := NovoBus(m)
	c := NovaCPU()
	c.EscreverRegistrador(1, VRAMInicio)
	c.EscreverRegistrador(2, 0x41424344)
	if err := c.executarMemoria(encS(0, 2, 1), b); err != nil {
		t.Fatal(err)
	}
	if err := c.executarMemoria(encI(0, 1, 2, 3, 0x03), b); err != nil {
		t.Fatal(err)
	}
	if c.LerRegistrador(3) != 0x41424344 {
		t.Fatalf("LW retornou 0x%08X", c.LerRegistrador(3))
	}
	if string(m.VRAM[:4]) != "DCBA" {
		t.Fatalf("bytes inesperados: %q", m.VRAM[:4])
	}
}
func TestBranches(t *testing.T) {
	cases := []struct {
		name string
		f3   uint32
		a, b uint32
		take bool
	}{{"BEQ", 0, 4, 4, true}, {"BNE", 1, 4, 5, true}, {"BLT", 4, 3, 4, true}, {"BGE", 5, 4, 4, true}, {"BLTU", 6, 3, 4, true}, {"BGEU", 7, 4, 3, true}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NovaCPU()
			c.EscreverRegistrador(1, tc.a)
			c.EscreverRegistrador(2, tc.b)
			if err := c.executarBranch(encB(8, 2, 1, tc.f3)); err != nil {
				t.Fatal(err)
			}
			want := uint32(4)
			if tc.take {
				want = 8
			}
			if c.PC != want {
				t.Fatalf("PC want %d got %d", want, c.PC)
			}
		})
	}
}
func TestBSWAPNoCicloDaCPU(t *testing.T) {
	m := NovaMemoria()
	b := NovoBus(m)
	c := NovaCPU()
	c.EscreverRegistrador(1, 0x12345678)
	_ = m.EscreverComErro(0, 0x0000810B)
	if err := c.CicloComErro(b); err != nil {
		t.Fatal(err)
	}
	if c.LerRegistrador(2) != 0x78563412 {
		t.Fatalf("resultado 0x%08X", c.LerRegistrador(2))
	}
}
func TestInstrucaoInvalidaRetornaErroSemAvancar(t *testing.T) {
	m := NovaMemoria()
	b := NovoBus(m)
	c := NovaCPU()
	_ = m.EscreverComErro(0, 0x7F)
	if err := c.CicloComErro(b); err == nil {
		t.Fatal("esperava erro")
	}
	if c.PC != 0 {
		t.Fatalf("PC deveria permanecer 0, recebeu %d", c.PC)
	}
}
func TestFetchForaDaMemoria(t *testing.T) {
	c := NovaCPU()
	c.PC = RAMFim - 3 + 4
	if err := c.CicloComErro(NovoBus(NovaMemoria())); err == nil {
		t.Fatal("esperava erro de fetch")
	}
}
func TestBSWAPNoCiclo(t *testing.T) {
	m := NovaMemoria()
	b := NovoBus(m)
	c := NovaCPU()
	c.EscreverRegistrador(1, 0x12345678)
	_ = m.EscreverComErro(0, 0x0000810B)
	if err := c.CicloComErro(b); err != nil {
		t.Fatal(err)
	}
	if c.LerRegistrador(2) != 0x78563412 {
		t.Fatal("BSWAP incorreto")
	}
}
func TestESProgramadaSWAtualizaVRAMDepoisDeNInstrucoes(t *testing.T) {
	m := NovaMemoria()
	b := NovoBus(m)
	c := NovaCPU()
	c.EscreverRegistrador(1, VRAMInicio)
	c.EscreverRegistrador(2, 0x41424344)
	c.EscreverRegistrador(3, 0x00000045)
	_ = m.EscreverComErro(0, encS(0, 2, 1))
	_ = m.EscreverComErro(4, encS(4, 3, 1))
	b.IntervaloVideo = 2
	var out bytes.Buffer
	b.AoAtualizarVideo = func(mem *Memory) { ExibirVRAMEm(mem, &out) }
	if err := c.CicloComErro(b); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatal("video atualizou antes do intervalo")
	}
	if err := c.CicloComErro(b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "DCBAE") {
		t.Fatalf("saida VRAM inesperada: %q", out.String())
	}
}
func TestInterrupcaoExternaERetorno(t *testing.T) {
	m := NovaMemoria()
	b := NovoBus(m)
	c := NovaCPU()
	c.PC = 0x20
	// A rotina no vetor 0x40 executa ADDI x1,x0,7.
	_ = m.EscreverComErro(0x40, encI(7, 0, 0, 1, 0x13))
	b.RequestInterrupt(0x40)
	if err := c.CicloComErro(b); err != nil {
		t.Fatal(err)
	}
	if !c.EmInterrupcao || c.PC != 0x44 || c.LerRegistrador(1) != 7 {
		t.Fatalf("estado de interrupcao incorreto: PC=0x%X", c.PC)
	}
	if err := c.RetornarDeInterrupcao(); err != nil {
		t.Fatal(err)
	}
	if c.EmInterrupcao || c.PC != 0x20 {
		t.Fatalf("retorno incorreto: PC=0x%X", c.PC)
	}
}
func TestPerifericosAcessiveisPeloBarramento(t *testing.T) {
	b := NovoBus(NovaMemoria())
	if err := b.EscreverComErro(PerifericosInicio, 0x12345678); err != nil {
		t.Fatal(err)
	}
	v, err := b.LerComErro(PerifericosInicio)
	if err != nil || v != 0x12345678 {
		t.Fatalf("v=0x%X err=%v", v, err)
	}
}

func TestInterrupcaoViaTecladoComRotinaNaRAM(t *testing.T) {
	m := NovaMemoria()
	b := NovoBus(m)
	c := NovaCPU()
	c.PC = InicioProgramaTeclado
	c.EscreverRegistrador(22, PerifericosInicio)

	// O programa principal permanece em loop; a rotina de teclado fica em 0x100.
	_ = m.EscreverComErro(InicioProgramaTeclado, encB(0, 0, 0, 0))
	_ = m.EscreverComErro(VetorInterrupcaoTeclado, encI(0, 22, 2, 21, 0x03))
	_ = m.EscreverComErro(VetorInterrupcaoTeclado+4, encI(1, 20, 0, 20, 0x13))
	_ = m.EscreverComErro(VetorInterrupcaoTeclado+8, InstrucaoMRET)

	if err := ProcessarTecla(b, 'x', TeclaInterrupcao, VetorInterrupcaoTeclado); err != nil {
		t.Fatal(err)
	}
	if err := c.CicloComErro(b); err != nil { // executa o loop, sem interrupcao
		t.Fatal(err)
	}
	if c.PC != InicioProgramaTeclado {
		t.Fatalf("tecla diferente nao deveria interromper; PC=0x%X", c.PC)
	}
	if err := ProcessarTecla(b, 'i', TeclaInterrupcao, VetorInterrupcaoTeclado); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := c.CicloComErro(b); err != nil {
			t.Fatal(err)
		}
	}
	if c.EmInterrupcao || c.PC != InicioProgramaTeclado {
		t.Fatalf("CPU nao retornou ao programa: PC=0x%X emInterrupcao=%v", c.PC, c.EmInterrupcao)
	}
	if c.LerRegistrador(21) != uint32('i') || c.LerRegistrador(20) != 1 {
		t.Fatalf("rotina nao tratou tecla: x21=%d x20=%d", c.LerRegistrador(21), c.LerRegistrador(20))
	}
}
