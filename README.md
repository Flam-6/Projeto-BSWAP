# Simulador RISC-V RV32I — Grupo 2 (BSWAP)

Projeto acadêmico em Go que implementa o subconjunto de instruções exigido no enunciado de Organização de Computadores, com a instrução personalizada BSWAP do Grupo 2.

## Recursos implementados

- CPU com 32 registradores (`x0` a `x31`) e PC; `x0` permanece sempre zero.
- Ciclo de busca, decodificação e execução pela memória através do barramento.
- Tipo R: ADD, SUB, SLL, SLT, SLTU, XOR, SRL, SRA, OR e AND.
- Tipo I: ADDI, SLTI, SLTIU, XORI, ORI, ANDI, SLLI, SRLI e SRAI.
- Memória: LW e SW (palavras de 32 bits alinhadas).
- Branch: BEQ, BNE, BLT, BGE, BLTU e BGEU.
- Instrução personalizada BSWAP (`opcode 0x0B`, codificação definida pelo grupo).
- Barramento de endereços e dados de 32 bits, com sinais de leitura e escrita.
- Mapa RAM/VRAM/reservado/periféricos definido no enunciado.
- E/S programada: SW da CPU escreve palavras na VRAM; o barramento aciona a saída de vídeo a cada N instruções executadas.
- Interrupção externa via teclado: a tecla `i` gera uma solicitação pelo barramento, a CPU desvia para uma rotina previamente carregada na RAM, lê o código ASCII do periférico e retorna ao programa principal com `MRET` (retorno didático).
- Testes automatizados para instruções, memória, barramento, VRAM, interrupção e BSWAP.

## Mapa de memória

| Região | Intervalo | Tamanho |
|---|---|---:|
| RAM principal | `0x00000–0x7FFFF` | 512 KiB |
| VRAM | `0x80000–0x8FFFF` | 64 KiB |
| Reservada | `0x90000–0x9FBFF` | 63 KiB |
| Periféricos mapeados | `0x9FC00–0x9FFFF` | 1 KiB |

A RAM, VRAM e região de periféricos permitem acesso a palavras de 32 bits alinhadas. A área reservada e os acessos fora dos limites são rejeitados. A região de periféricos é uma área de memória mapeada; neste extra, o primeiro registrador é usado como dado do teclado simulado. A entrada é lida pelo terminal e requer Enter (não é leitura de tecla em modo raw).

## BSWAP

A instrução do Grupo 2 inverte os quatro bytes de uma palavra: `0x12345678` resulta em `0x78563412`. A codificação adotada pelo grupo usa opcode `0x0B` e o formato `BSWAP rd, rs1`. Ela é uma instrução personalizada, não uma instrução base da ISA RV32I. Veja [BSWAP.md](BSWAP.md).

## Executar

Requisito: Go 1.20 ou superior.

```bash
go version
go run .
```

Para demonstrar a interrupção externa via teclado:

```bash
go run . teclado
```

Na demonstração, digite `i` e pressione Enter para gerar a interrupção. A CPU executa a rotina de tratamento armazenada na RAM e retorna ao programa principal. Digite `q` e pressione Enter para encerrar.

A demonstração carrega instruções codificadas na RAM. A CPU executa instruções `SW` para preencher a VRAM e o barramento solicita a exibição a cada seis instruções. Em seguida, executa operações aritméticas, BSWAP, SW e LW.

## Testar

```bash
go test -v
```

Os testes também podem ser executados isoladamente, por exemplo:

```bash
go test -v -run TestBSWAP
go test -v -run TestESProgramada
go test -v -run TestInterrupcao
```

## Interrupções: comportamento implementado

O barramento recebe uma solicitação por `RequestInterrupt(vetor)`. No próximo ciclo da CPU, antes da busca da instrução normal, a CPU salva o PC de retorno e passa a executar no endereço do vetor. A demonstração `go run . teclado` carrega na RAM uma rotina que lê o registrador de dados do teclado, atualiza um contador e executa `MRET` para restaurar o PC salvo. Trata-se de um mecanismo didático simplificado; não implementa o conjunto completo de registradores privilegiados e CSRs da arquitetura RISC-V.

## Arquivos

- `cpu.go`: registradores, decodificação, execução, ciclo e interrupção.
- `bus.go`: barramento, sinais de controle, notificação periódica de vídeo e solicitação de interrupção.
- `memory.go`: mapa de memória e operações com verificação de erro.
- `io.go`: exibição de caracteres ASCII da VRAM.
- `keyboard.go`: entrada de teclado pelo terminal, periférico mapeado e demonstração da interrupção.
- `bswap.go`: operação BSWAP.
- `main.go`: programa demonstrativo codificado em instruções.
- `main_test.go`: testes automatizados.
- `BSWAP.md`: documentação da instrução personalizada.

## Limitações conhecidas

Este projeto implementa o conjunto obrigatório de instruções listado no enunciado, não todos os recursos da especificação completa RV32I. A interrupção é uma abstração didática acionada pelo software de teste; a região de periféricos é memória mapeada genérica. Não foram implementadas cache, MMU, pipeline, interface gráfica ou periféricos físicos.
