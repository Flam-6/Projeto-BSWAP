[README.md](https://github.com/user-attachments/files/35378721/README.md)
# Simulador RISC-V RV32I — Grupo 2 (BSWAP)

Projeto acadêmico desenvolvido em Go para a disciplina de Organização de Computadores. Implementa o subconjunto de instruções solicitado no enunciado e a instrução personalizada BSWAP, definida pelo Grupo 2.

## Recursos implementados

- CPU com 32 registradores (`x0` a `x31`) e contador de programa (PC); o registrador `x0` permanece sempre igual a zero.
- Ciclo de busca, decodificação e execução de instruções por meio do barramento.
- Instruções do tipo R: ADD, SUB, SLL, SLT, SLTU, XOR, SRL, SRA, OR e AND.
- Instruções do tipo I: ADDI, SLTI, SLTIU, XORI, ORI, ANDI, SLLI, SRLI e SRAI.
- Acesso à memória com LW e SW para palavras de 32 bits alinhadas.
- Desvios condicionais: BEQ, BNE, BLT, BGE, BLTU e BGEU.
- Instrução personalizada BSWAP, com opcode `0x0B`, para inverter a ordem dos bytes de uma palavra de 32 bits.
- Barramento de endereços e dados de 32 bits, com sinais de leitura e escrita.
- Mapa de memória com RAM, VRAM, região reservada e periféricos.
- E/S programada: instruções SW da CPU escrevem dados na VRAM; o barramento solicita a exibição do conteúdo a cada N instruções.
- Interrupção externa via teclado: a tecla `i` grava seu código ASCII no registrador de dados do periférico, solicita uma interrupção pelo barramento e faz a CPU executar uma rotina armazenada na RAM. A instrução didática `MRET` restaura o PC do programa principal.
- Testes automatizados para instruções, memória, barramento, E/S, BSWAP e interrupções.

## Mapa de memória

| Região | Intervalo | Tamanho |
|---|---|---:|
| RAM principal | `0x00000–0x7FFFF` | 512 KiB |
| VRAM | `0x80000–0x8FFFF` | 64 KiB |
| Reservada | `0x90000–0x9FBFF` | 63 KiB |
| Periféricos mapeados | `0x9FC00–0x9FFFF` | 1 KiB |

A RAM, a VRAM e a região de periféricos aceitam acessos a palavras de 32 bits alinhadas. A área reservada e os acessos fora dos limites são rejeitados. A região de periféricos é simulada por memória mapeada; neste projeto, o primeiro registrador é usado para armazenar o código ASCII da tecla.

## Instrução personalizada BSWAP

A instrução do Grupo 2 inverte os quatro bytes de uma palavra: `0x12345678` resulta em `0x78563412`. A codificação adotada usa opcode `0x0B` e a sintaxe `BSWAP rd, rs1`. Essa é uma instrução personalizada do grupo, não uma instrução da base RV32I.

Consulte [BSWAP.md](BSWAP.md) para ver o formato, a codificação e os testes.

## Interrupção externa via teclado

A demonstração pode ser iniciada com:

```bash
go run . teclado
```

O programa principal executa um loop na RAM a partir do endereço `0x200`. A rotina de atendimento fica previamente carregada na RAM a partir do endereço `0x100`.

- Digite `i` e pressione Enter para solicitar uma interrupção.
- A CPU salva o endereço de retorno e desvia para a rotina no vetor `0x100`.
- A rotina executa `LW` para ler o código ASCII armazenado no periférico, incrementa um contador e executa `MRET`.
- `MRET` restaura o PC salvo, permitindo que o programa principal continue.
- Digite `q` e pressione Enter para encerrar a demonstração.

A entrada é feita por linha no terminal e, portanto, exige Enter. Não há captura de tecla em modo raw. A implementação é didática e não representa todo o mecanismo privilegiado de interrupções da especificação RISC-V.

A explicação detalhada está em [INTERRUPCAO_TECLADO.md](INTERRUPCAO_TECLADO.md).

## Executar a demonstração principal

Requisito: Go 1.20 ou superior.

```bash
go version
go run .
```

A demonstração principal carrega um programa de instruções na RAM, executa instruções SW para preencher a VRAM e exibe os caracteres a cada seis instruções. Em seguida, demonstra operações aritméticas, BSWAP, SW, LW e desvio condicional.

## Testar

Execute todos os testes:

```bash
go test -v
```

Também é possível executar grupos específicos:

```bash
go test -v -run TestBSWAP
go test -v -run TestESProgramada
go test -v -run TestInterrupcao
```

Verificação estática do código:

```bash
go vet ./...
```

## Organização dos arquivos

- `main.go`: demonstração principal e codificadores de instruções usados pelo exemplo.
- `cpu.go`: registradores, decodificação, execução, ciclo de CPU e retorno de interrupção.
- `bus.go`: barramento, sinais de controle, E/S programada e solicitação de interrupção.
- `memory.go`: mapa de memória e operações de leitura e escrita.
- `io.go`: escrita auxiliar e exibição de caracteres da VRAM.
- `keyboard.go`: controlador de teclado simulado e demonstração da interrupção.
- `bswap.go`: implementação da operação BSWAP.
- `main_test.go`: testes automatizados.
- `BSWAP.md`: documentação da instrução personalizada.
- `INTERRUPCAO_TECLADO.md`: documentação da interrupção externa via teclado.

## Limitações conhecidas

O projeto implementa o subconjunto de instruções definido para o trabalho, não todos os recursos da especificação completa RV32I. A interrupção e o periférico de teclado são simulações didáticas: a entrada é recebida pelo terminal, o periférico é representado por memória mapeada e `MRET` restaura o PC salvo sem implementar todos os CSRs e modos privilegiados da arquitetura. Não foram implementados cache, MMU, pipeline, interface gráfica ou periféricos físicos.
