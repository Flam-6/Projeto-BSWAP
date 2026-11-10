
package main

import (
	"fmt"
	"time"
)

func ExibirVRAM(memoria *Memory) {
	fmt.Println("\n===== SAIDA DE VIDEO =====")

	for i := 0; i < len(memoria.VRAM); i++ {
		caractere := memoria.VRAM[i]

		if caractere == 0 {
			break
		}

		fmt.Printf("%c", caractere)
	}

	fmt.Println()
}

func EscreverTextoVRAM(memoria *Memory, texto string) {
	for i := 0; i < len(texto) && i < len(memoria.VRAM); i++ {
		memoria.VRAM[i] = texto[i]
	}
}

func AtualizarVideo(memoria *Memory) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for i := 0; i < 5; i++ {
		<-ticker.C
		fmt.Println("\n===== ATUALIZACAO DA VRAM =====")
		ExibirVRAM(memoria)
	}
}
