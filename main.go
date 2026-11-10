package main

import "fmt"

func main() {
	fmt.Println("===== SIMULADOR RISC-V =====")

	valor := uint32(0x12345678)
	resultado := BSWAP(valor)

	fmt.Printf("Teste BSWAP: 0x%08X -> 0x%08X\n", valor, resultado)
	fmt.Println("\nPara executar os testes completos, use: go test -v")
}
