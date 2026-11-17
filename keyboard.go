package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"
)

const (
	VetorInterrupcaoTeclado uint32 = 0x100
	InicioProgramaTeclado   uint32 = 0x200
	TeclaInterrupcao        byte   = 'i'
	TeclaEncerrar           byte   = 'q'
)

// ProcessarTecla simula o controlador de teclado mapeado em memoria.
// Somente a tecla configurada gera interrupcao; o codigo ASCII fica no registrador
// de dados do periferico antes de a CPU ser avisada.
func ProcessarTecla(bus *Bus, tecla byte, teclaInterrupcao byte, vetor uint32) error {
	if bus == nil {
		return fmt.Errorf("barramento nao inicializado")
	}
	if tecla != teclaInterrupcao {
		return nil
	}
	if err := bus.EscreverComErro(PerifericosInicio, uint32(tecla)); err != nil {
		return err
	}
	bus.RequestInterrupt(vetor)
	return nil
}

// ExecutarDemoTeclado executa um programa principal em loop e aguarda entrada
// pelo terminal. Digite "i" e Enter para interromper; "q" e Enter para sair.
// A leitura fica em uma goroutine para que a CPU continue executando.
func ExecutarDemoTeclado(entrada io.Reader, saida io.Writer) {
	if entrada == nil || saida == nil {
		return
	}
	memoria := NovaMemoria()
	bus := NovoBus(memoria)
	cpu := NovaCPU()
	cpu.PC = InicioProgramaTeclado
	cpu.EscreverRegistrador(22, PerifericosInicio)

	// Rotina predefinida na RAM: LW x21, 0(x22); ADDI x20, x20, 1; MRET.
	rotina := []uint32{
		codificarI(0, 22, 2, 21, 0x03),
		codificarI(1, 20, 0, 20, 0x13),
		InstrucaoMRET,
	}
	for i, inst := range rotina {
		_ = memoria.EscreverComErro(VetorInterrupcaoTeclado+uint32(i*4), inst)
	}
	// Programa principal: BEQ x0, x0, 0 (loop de espera ativo).
	_ = memoria.EscreverComErro(InicioProgramaTeclado, codificarB(0, 0, 0, 0))

	fmt.Fprintln(saida, "=== INTERRUPCAO EXTERNA VIA TECLADO ===")
	fmt.Fprintln(saida, "A CPU esta executando um loop na RAM.")
	fmt.Fprintln(saida, "Digite 'i' + Enter para gerar a interrupcao; 'q' + Enter para sair.")

	teclas := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(entrada)
		for scanner.Scan() {
			linha := strings.TrimSpace(scanner.Text())
			if linha != "" {
				teclas <- linha
			}
			if linha == string(TeclaEncerrar) {
				return
			}
		}
		teclas <- string(TeclaEncerrar)
	}()

	interrupcoesTratadas := uint32(0)
	for {
		select {
		case linha := <-teclas:
			if linha == string(TeclaEncerrar) {
				fmt.Fprintln(saida, "Encerrando demonstracao do teclado.")
				return
			}
			if len(linha) > 0 {
				if err := ProcessarTecla(bus, linha[0], TeclaInterrupcao, VetorInterrupcaoTeclado); err != nil {
					fmt.Fprintln(saida, "Erro ao processar tecla:", err)
					return
				}
			}
		default:
		}

		if err := cpu.CicloComErro(bus); err != nil {
			fmt.Fprintln(saida, "Erro na CPU:", err)
			return
		}
		if !cpu.EmInterrupcao && cpu.LerRegistrador(20) > interrupcoesTratadas {
			interrupcoesTratadas = cpu.LerRegistrador(20)
			fmt.Fprintf(saida, "Interrupcao tratada! Tecla recebida: %q | retorno ao PC 0x%08X\n",
				byte(cpu.LerRegistrador(21)), cpu.PC)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
