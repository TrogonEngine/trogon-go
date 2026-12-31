# Verificação do Trogon Go em ARM64

O [verify-arm64](verify-arm64) usa o compilador já construído neste fork e o
módulo `trogon/` do mesmo workspace. Execute a partir da raiz que contém
`forks/` e `trogon/`.

```bash
./forks/trogon-go/trogon/verify-arm64
```

Em Linux ARM64, o script executa os binários diretamente. Em Linux amd64, ele
procura `qemu-aarch64` ou `qemu-aarch64-static` no PATH. Para indicar outro
caminho, defina `TROGON_QEMU`. A execução dispensa o registro de binários no
kernel e apaga os executáveis de teste ao terminar.

## Medições em Linux ARM64

Com o fork compilado na máquina ARM64, execute os testes e as medições juntos.

```bash
./forks/trogon-go/trogon/verify-arm64 --bench "$HOME/trogon-bench"
```

O modo `--bench` exige execução direta em Linux ARM64. Se houver um emulador
selecionado ou a máquina for amd64, o comando encerra antes de medir. Deixe
a máquina sem outras cargas intensivas durante a coleta.

Cada execução cria um diretório `linux-arm64.XXXXXXXX` no destino informado
ou no diretório atual. O arquivo `environment.txt` registra o sistema, a CPU,
a versão do Go e as opções dos binários. Confira se a última linha contém
`completed=` antes de usar os dados. Uma interrupção preserva os arquivos
parciais e as coletas anteriores.

| Arquivos | Comparação |
| --- | --- |
| `vec-0.txt` e `vec-1.txt` | `core/vec` com `GOEXPERIMENT=''` e `GOEXPERIMENT=simd`. Em ARM64, `TransformDirections/dispatch` processa quatro vetores por vez com NEON. |
| `auto-0.txt` e `auto-1.txt` | `BenchmarkTrogonAuto` com `-d=trogonauto=0` e `1`. `Sub9F32` e `Sub9` medem matrizes 3×3 com um elemento escalar ao final. `Add3` mede o laço curto de três componentes. |

Os binários são compilados uma vez. Cada caso executa cinco amostras de
250 ms com `-cpu=1`, alternando a ordem das variantes entre rodadas.
Compare as medianas de `ns/op`, `B/op` e `allocs/op` de cada caso no mesmo
diretório. Os arquivos usam o formato padrão de benchmarks do Go.

O [workflow do fork](../.github/workflows/trogon-go.yml) roda
`./trogon/bench-vectors --compiler-only` em máquinas Linux amd64 e arm64.
Essa opção mede apenas os casos `auto-0` e `auto-1`, sem precisar da engine.
Os casos `Scale16` e `Blend4` medem a replicação de um escalar e a mistura
com produtos arredondados separadamente. Cada artefato inclui o ambiente,
a arquitetura e o SHA da revisão no nome do pacote.

O [bench-vectors](bench-vectors) também pode ser usado isoladamente para
uma coleta local em Linux amd64. Ele grava os resultados em
`linux-amd64.XXXXXXXX` e omite a verificação ARM64.

## QEMU temporário no Fedora

Para usar apenas o emulador de processos ARM64, baixe o RPM, confira a
assinatura e extraia somente o executável. Os comandos abaixo usam um
diretório temporário e dispensam a instalação de pacotes no sistema.

```bash
(
  set -euo pipefail
  tmp=$(mktemp -d)
  trap 'rm -rf -- "$tmp"' EXIT
  dnf --repo=fedora --repo=updates download --destdir="$tmp" qemu-user-static-aarch64
  rpmkeys --checksig -v "$tmp"/qemu-user-static-aarch64-*.rpm
  rpm2cpio "$tmp"/qemu-user-static-aarch64-*.rpm |
    (cd "$tmp" && cpio -id --no-absolute-filenames './usr/bin/qemu-aarch64-static')
  TROGON_QEMU="$tmp/usr/bin/qemu-aarch64-static" ./forks/trogon-go/trogon/verify-arm64
)
```

## O que é executado

- **Vetores e matrizes** — Dois binários Linux ARM64 de `core/vec` executam
  os testes curtos, um com `GOEXPERIMENT=''` e outro com `GOEXPERIMENT=simd`.
  Os testes cobrem a paridade com as referências escalares, entradas e saídas
  no mesmo buffer, lotes incompletos e alocações. Os testes que chamam o
  compilador para inspecionar as instruções ARM64 rodam na máquina de build.
- **Vetorização automática** — O script extrai o programa de
  [TestTrogonAuto](../src/cmd/compile/internal/test/trogonauto_test.go),
  compila e executa as versões com `-d=trogonauto=0` e `1`. A contagem
  esperada para a versão otimizada é de três instruções `VFADD`, treze
  `VFSUB`, dezesseis `VFMUL` e cinco `VDUP`. Com o passe desligado, essas
  contagens são zero.
- **Arredondamento** — Com `-d=trogonnofma=1`, o [teste numérico](../src/cmd/compile/internal/test/testdata/trogon/round.go)
  confere a aplicação da gravidade, a mistura de arrays e o resultado de
  `math.FMA` com a vetorização automática ligada e desligada.
- **Runtime** — Com a tag `trogonruntime`, os testes verificam tamanhos,
  identidade dos blocos do heap, contagem de alocações, varredura incremental
  e consistência das métricas. O script inicia um processo para cada modo
  de `trogonlocked` (0, 1 e 2) e executa o caso `SchedMetrics` separadamente.

## Resultado de referência

O fork `go1.27.5-trogon6` passou nessas verificações com o QEMU 11.1.4 do
Fedora 45 em Linux amd64. A emulação verifica os resultados funcionais. Para medir
latência ou desempenho das instruções NEON, use hardware ARM64.
