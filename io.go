package main

import (
	"fmt"
	"io"
	"os"
)

// EscreverTextoVRAM escreve bytes ASCII na VRAM usando o mesmo formato little-endian da memória.
// Esta função é útil para preparar testes; o programa demonstrativo usa instruções SW da CPU.
func EscreverTextoVRAM(memoria *Memory, texto string) {
	if memoria == nil {
		return
	}
	for i := 0; i < len(texto) && i < len(memoria.VRAM); i++ {
		memoria.VRAM[i] = texto[i]
	}
}

func ExibirVRAM(memoria *Memory) { ExibirVRAMEm(memoria, nil) }

func ExibirVRAMEm(memoria *Memory, saida io.Writer) {
	if memoria == nil {
		return
	}
	if saida == nil {
		saida = os.Stdout
	}
	fmt.Fprintln(saida, "\n===== SAIDA DE VIDEO PELA VRAM =====")
	for _, caractere := range memoria.VRAM {
		if caractere == 0 {
			break
		}
		fmt.Fprintf(saida, "%c", caractere)
	}
	fmt.Fprintln(saida)
}
