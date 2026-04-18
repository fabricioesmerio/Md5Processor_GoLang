# 🚀 MD5 Processor (Go)

Este projeto processa um arquivo grande (ex: bilhões de linhas), gerando um novo arquivo onde cada linha contém:

    stringOriginal :: stringMd5

------------------------------------------------------------------------

## 📦 Pré-requisitos

-   Instalar o Go: https://go.dev/dl/

Verifique se está instalado:

``` bash
go version
```

------------------------------------------------------------------------

## ▶️ Como rodar

### 🔹 Forma rápida (sem compilar)

Use este comando (Windows):

``` bash
go run .\main.go .\rockyou.txt output.txt
```

------------------------------------------------------------------------

### 🔹 Forma recomendada (compilado)

1.  Compile:

``` bash
go build -o md5processor main.go
```

2.  Execute:

``` bash
./md5processor rockyou.txt output.txt
```

No Windows:

``` bash
md5processor.exe rockyou.txt output.txt
```

------------------------------------------------------------------------

## 📁 Parâmetros

``` bash
programa <arquivo_entrada> <arquivo_saida>
```

Exemplo:

``` bash
go run .\main.go .\rockyou.txt output.txt
```

------------------------------------------------------------------------

## ⚡ Performance

-   Usa múltiplas CPUs automaticamente
-   Processamento em paralelo (workers)
-   Buffer otimizado para arquivos grandes

------------------------------------------------------------------------

## ⏱️ Métricas

Ao final da execução, o programa mostra:

-   Total de linhas processadas
-   Tempo total (segundos e milissegundos)

------------------------------------------------------------------------

## ⚠️ Observações importantes

-   Arquivos muito grandes (ex: 1 bilhão de linhas) podem consumir
    bastante:
    -   CPU
    -   RAM
    -   Disco (principal gargalo)
-   Recomenda-se usar:
    -   SSD ou NVMe
    -   Máquina com múltiplos núcleos

------------------------------------------------------------------------

## 📌 Exemplo de saída

    hello :: 5d41402abc4b2a76b9719d911017c592
    world :: 7d793037a0760186574b0282f2f435e7

------------------------------------------------------------------------

## 🏁 Objetivo

Processar grandes volumes de dados de forma eficiente e paralela usando
Go.
