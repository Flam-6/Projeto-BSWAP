# Instrução personalizada BSWAP — Grupo 2

## Objetivo

BSWAP (*Byte Swap*) inverte a ordem dos quatro bytes de uma palavra de 32 bits. Exemplo: `0x12345678` torna-se `0x78563412`.

## Formato adotado

O grupo adotou uma codificação personalizada com opcode `0x0B`:

| Campo | Bits | Conteúdo |
|---|---|---|
| opcode | 6–0 | `0x0B` |
| rd | 11–7 | registrador de destino |
| funct3 | 14–12 | `000` |
| rs1 | 19–15 | registrador de origem |
| bits 31–20 | 31–20 | `0` |

Sintaxe: `BSWAP rd, rs1`. Exemplo: `BSWAP x2, x1` = `0x0000810B`.

Essa codificação é uma convenção do Grupo 2 e não uma instrução padrão RV32I.

## Implementação

A função `BSWAP` está em `bswap.go`. A CPU decodifica o opcode personalizado no ciclo de execução, lê `rs1`, inverte os bytes e grava o resultado em `rd`. O registrador `x0` continua protegido pela regra geral da CPU.

## Teste

```bash
go test -v -run TestBSWAP
```

O conjunto de testes também verifica a BSWAP integrada ao ciclo de busca, decodificação e execução.
