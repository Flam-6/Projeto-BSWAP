# Documentação da Instrução BSWAP

## 1. Objetivo

A instrução BSWAP (Byte Swap) realiza a inversão da ordem dos quatro bytes de uma palavra de 32 bits.

Ela recebe um valor de um registrador da CPU, inverte a posição de seus bytes e armazena o resultado em outro registrador.

## 2. Funcionamento

Considere o seguinte valor:

`0x12345678`

Após a execução da BSWAP, o resultado será:

`0x78563412`

A transformação acontece da seguinte maneira:

| Byte original | Byte após BSWAP |
|---|---|
| `0x12` | `0x78` |
| `0x34` | `0x56` |
| `0x56` | `0x34` |
| `0x78` | `0x12` |

Portanto, a instrução inverte a ordem dos bytes, sem alterar os bits dentro de cada byte.

## 3. Codificação da instrução

Como a especificação do trabalho não definiu uma codificação própria para BSWAP, o Grupo 2 adotou uma codificação personalizada utilizando o opcode `0x0B`, pertencente à faixa de opcodes reservados para instruções personalizadas do RISC-V.

A codificação utilizada pelo simulador é:

| Campo | Bits | Valor |
|---|---|---|
| opcode | 6–0 | `0x0B` |
| rd | 11–7 | Registrador de destino |
| funct3 | 14–12 | `000` |
| rs1 | 19–15 | Registrador de origem |
| bits restantes | 31–20 | `0` |

O formato adotado é:

`BSWAP rd, rs1`

Exemplo:

`BSWAP x2, x1`

Codificação hexadecimal:

`0x0000810B`

Essa codificação é uma convenção definida pelo grupo para o projeto, não uma instrução padrão da especificação RV32I.

## 4. Implementação em Go

A função responsável pela inversão dos bytes está implementada em `bswap.go`:

```go
func BSWAP(valor uint32) uint32 {
    return (valor >> 24) |
        ((valor >> 8) & 0x0000FF00) |
        ((valor << 8) & 0x00FF0000) |
        (valor << 24)
}
```

A CPU executa a instrução por meio da função `ExecutarBSWAP`, localizada em `cpu.go`.

Essa função:
1. Identifica o registrador de destino (`rd`).
2. Identifica o registrador de origem (`rs1`).
3. Lê o valor armazenado no registrador de origem.
4. Executa a inversão dos bytes.
5. Armazena o resultado no registrador de destino.
6. Avança o contador de programa (PC) em 4 bytes.

## 5. Exemplo de execução

Considerando:

- Registrador `x1`: `0x12345678`
- Instrução: `BSWAP x2, x1`

Resultado esperado:

- Registrador `x1`: `0x12345678`
- Registrador `x2`: `0x78563412`
- PC: `4`

O registrador de origem permanece inalterado.

## 6. Testes realizados

A instrução foi testada em três situações:

- Execução isolada da função BSWAP.
- Execução integrada ao ciclo Fetch, Decode e Execute da CPU.
- Execução em sequência com outra instrução, ADDI.

Os testes automatizados estão disponíveis em `main_test.go` e podem ser executados com:

```bash
go test -v
```

Todos os testes da implementação apresentados passaram.

## 7. Conclusão

A instrução BSWAP foi implementada em Go e integrada ao simulador RISC-V do Grupo 2. Sua execução permite inverter a ordem dos quatro bytes de uma palavra de 32 bits, armazenando o resultado em um registrador de destino.
