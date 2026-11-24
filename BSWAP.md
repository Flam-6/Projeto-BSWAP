[BSWAP.md](https://github.com/user-attachments/files/35378764/BSWAP.md)
# Instrução personalizada BSWAP — Grupo 2

## Objetivo

BSWAP (*Byte Swap*) inverte a ordem dos quatro bytes de uma palavra de 32 bits.

Exemplo:

```text
Entrada:  0x12345678
Saída:    0x78563412
```

## Formato adotado

O grupo adotou uma codificação personalizada com opcode `0x0B`:

| Campo | Bits | Conteúdo |
|---|---|---|
| opcode | 6–0 | `0x0B` |
| rd | 11–7 | registrador de destino |
| funct3 | 14–12 | `000` |
| rs1 | 19–15 | registrador de origem |
| bits 31–20 | 31–20 | `0` |

Sintaxe: `BSWAP rd, rs1`.

Exemplo: `BSWAP x2, x1` corresponde à palavra de instrução `0x0000810B`.

Essa codificação é uma convenção do Grupo 2 e não faz parte do conjunto padrão de instruções RV32I.

## Implementação

A função `BSWAP` está em `bswap.go`. No ciclo da CPU, o opcode personalizado é reconhecido, o valor de `rs1` é lido, os bytes são invertidos e o resultado é gravado em `rd`. A regra geral da CPU impede que o registrador `x0` seja alterado.

## Testes

Execute o teste específico:

```bash
go test -v -run TestBSWAP
```

O conjunto de testes também verifica a BSWAP integrada ao ciclo de busca, decodificação e execução.

## Outro recurso adicional do projeto

Além da instrução personalizada, o simulador contém uma demonstração de interrupção externa via teclado. Ela é documentada separadamente em [INTERRUPCAO_TECLADO.md](INTERRUPCAO_TECLADO.md).
