package main

// BSWAP inverte a ordem dos quatro bytes de uma palavra de 32 bits.
func BSWAP(valor uint32) uint32 {
	return (valor >> 24) | ((valor >> 8) & 0x0000FF00) | ((valor << 8) & 0x00FF0000) | (valor << 24)
}
