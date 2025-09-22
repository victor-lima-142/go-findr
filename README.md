
<details>
<summary>🇺🇸 English</summary>

# String Distance in Go

This repository implements two classic metrics to compare strings in **Go**:

- **Hamming Distance** → used when the strings have the same length.
- **Levenshtein Distance (edit distance)** → used when the strings have different lengths.

The code works with **runes** (Unicode characters), ensuring support for accents, emojis, and other multibyte characters.

---

# Features

- Efficient comparison between two strings.
- Full Unicode support (`[]rune`).
- Automatic selection between Hamming and Levenshtein.
- Implementation with **dynamic programming** for optimized memory usage.

---

# Installation

```bash
go get https://github.com:victor-lima-142/go-findr.git
```

---

# Usage
```go
package main

import (
	"fmt"
)

func main() {
	fmt.Println(Distance("gato", "gato"))       // 0
	fmt.Println(Distance("gato", "casa"))       // 3
	fmt.Println(Distance("karolin", "kathrin")) // 3
	fmt.Println(Distance("kitten", "sitting"))  // 3
	fmt.Println(Distance("abc", "abcd"))        // 1
}
```

Expected output:
```bash
0
3
3
3
1
```

---

# API

## `Distance(s1, s2 string) int`

Calculates the distance between two strings. If the lengths are equal, use Hamming.
Otherwise, use Levenshtein.

Parameters:
s1: first string.
s2: second string.

Returns:
0 if they are identical.
Positive number representing the minimum differences (edits).

## `hammingDistance(s1, s2 string) int`

Implements Hamming Distance.
Counts the number of positions where characters differ.

Returns:

Number of differences.

-1 if the strings have different lengths.

## `min3(a, b, c int) int`

Auxiliary function that returns the smallest value between three integers.

---

# Complexity

## `Hamming → O(n)`

## `Levenshtein → O(n × m) in time, O(min(n, m)) in space`
</details>

<details>
<summary>🇧🇷 Português</summary>

# Distância entre Strings em Go

Este repositório implementa duas métricas clássicas para comparar strings em **Go**:

- **Distância de Hamming** → usada quando as strings têm o mesmo comprimento.
- **Distância de Levenshtein (edição)** → usada quando as strings têm comprimentos diferentes.

O código considera **runes** (caracteres Unicode), garantindo suporte a acentos, emojis e outros caracteres multibyte.

---

# Funcionalidades

- Comparação eficiente entre duas strings.
- Suporte completo a Unicode (`[]rune`).
- Seleção automática entre Hamming e Levenshtein.
- Implementação com **programação dinâmica** para otimizar memória.

---

# Instalação

Clone o repositório:

```bash
go get https://github.com:victor-lima-142/go-findr.git
```

---

# Exemplo de uso
```go
package main

import (
	"fmt"
)

func main() {
	fmt.Println(Distance("gato", "gato"))       // 0
	fmt.Println(Distance("gato", "casa"))       // 3
	fmt.Println(Distance("karolin", "kathrin")) // 3
	fmt.Println(Distance("kitten", "sitting"))  // 3
	fmt.Println(Distance("abc", "abcd"))        // 1
}
```
Saída esperada:
```bash
0
3
3
3
1
```

---

# API

## `Distance(s1, s2 string) int`

Calcula a distância entre duas strings. Se os comprimentos forem iguais → usa Hamming.
Caso contrário → usa Levenshtein.

Parâmetros:
s1: primeira string.
s2: segunda string.

Retorno:
0 se forem idênticas.
Número positivo representando as diferenças mínimas (edições).

## `hammingDistance(s1, s2 string) int`

Implementa a Distância de Hamming.
Conta o número de posições em que os caracteres diferem.

Retorno:

Número de diferenças.

-1 se as strings tiverem tamanhos diferentes.

## `min3(a, b, c int) int`

Função auxiliar que retorna o menor valor entre três inteiros.

---

# Complexidade

## `Hamming → O(n)`

## `Levenshtein → O(n × m) em tempo, O(min(n, m)) em espaço`

</details>