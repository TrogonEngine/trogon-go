# Trogon Go compartilhado

Fork da Trogon baseado no [Go 1.27.5](https://github.com/golang/go/tree/go1.27.5), no commit de origem `f5502b774a978526436e7e00b1ddcdd37467d183`. O ramo padrão se chama `trogon`. O binário identifica a versão como `go1.27.5-trogon4`. A licença do Go está em [LICENSE](../LICENSE).

## Uma base para o Studio e o Harbor

O compilador SIMD, a rotina opcional do escalonador e a medição de blocos de memória do profiler ficam em um único checkout. A identificação `trogon4` distingue os binários desta revisão no cache do Go. O ramo continua sendo `trogon`. O comando `./forks/trogon-go/trogon/go env GOROOT` deve indicar este diretório.

## Compilar o Studio com o profiler

Na raiz que contém o diretório `forks/`, execute

```sh
./forks/trogon-go/trogon/studio
```

O [lançador do Studio](studio) gera o Studio, player, ponte MCP e a calibração em `output/trogon-go/studio/`. O primeiro argumento pode indicar outro diretório de saída. Ele usa o mesmo Go do Harbor. O código do profiler utiliza [TrogonBlockFor](../src/runtime/trogon_heap.go) para identificar blocos de alocação entre referências vivas de uma mesma captura. Cada bloco pode incluir arredondamento e metadados. Os identificadores só valem durante aquela captura.

O lançador exporta a [revisão da engine com suporte ao profiler](https://github.com/TrogonEngine/trogon/commit/f33f862147ab3bc86bf8d068814a9f35f5c53b1c) para uma pasta temporária e executa o script de compilação da própria engine. Assim a integração do Studio, o player, os testes e a calibração têm uma única origem. A árvore de desenvolvimento e o Go instalado permanecem intactos.

Para preparar um workspace novo, execute a partir da pasta que conterá os repositórios

```sh
git clone --branch trogon https://github.com/TrogonEngine/trogon-go.git forks/trogon-go
git clone https://github.com/TrogonEngine/trogon.git trogon
git -C trogon fetch origin f33f862147ab3bc86bf8d068814a9f35f5c53b1c
./forks/trogon-go/trogon/build.bash
./forks/trogon-go/trogon/studio
```

Para compilar a versão de trabalho da engine com as mesmas extensões, execute `./trogon/tools/forks/go/studio.sh` a partir da raiz do workspace em uma revisão que contenha o script.

## Usar no Harbor

A partir do diretório que contém `forks/`, `harbor/` e `trogon/`, no Linux amd64, execute

```sh
./forks/trogon-go/trogon/go version
./forks/trogon-go/trogon/harbor -check-stage
./forks/trogon-go/trogon/harbor
```

O lançador compila os fontes locais do jogo e da engine, usando um [workspace próprio](harbor.work). O passeio usa Vulkan, 1920 × 1080, TAA, qualidade alta, limite de 72 FPS e ajuste adaptativo desativado. É possível passar opções adicionais ao Harbor. O limite de FPS não garante a duração de cada quadro.

O comando `trogon/go` usa o compilador deste diretório, fixa `CGO_ENABLED=0` e ativa `GOEXPERIMENT=simd` se a variável estiver ausente. Essas escolhas duram apenas o comando. Para voltar ao Go do sistema, use `go` normalmente. Para isolar os recursos do fork, execute

```sh
TROGON_VEC=0 ./forks/trogon-go/trogon/harbor
GOEXPERIMENT='' TROGON_VEC=0 ./forks/trogon-go/trogon/harbor
./forks/trogon-go/trogon/go -C trogon test ./core/vec ./physics/cloth
```

## Alterações do compilador

* O backend AMD64 combina a leitura de um escalar e sua replicação por todas as posições de um vetor SIMD. Ele conserva a largura do acesso e só faz a fusão quando o compilador pode mover a leitura com segurança. As regras excluem operações mascaradas.
* Ao replicar um `float32` ou `float64` que já está num registrador XMM, a instrução lê apenas a parte baixa. A etapa final de redução elimina a cópia que zerava as demais posições.
* A opção experimental `-d=trogonvec=1` eleva de 80 para 120 o orçamento normal de inlining das funções com arrays de dois a quatro floats como receptor, parâmetro ou retorno por valor. A opção vem desligada no compilador. O lançador a habilita apenas em `github.com/trogonengine/trogon/physics/cloth`. Use `TROGON_VEC=0` para desligá-la no lançador.

A otimização de SIMD exige operações vetoriais explícitas. A seleção de instruções compatíveis com a CPU continua sob responsabilidade do código que usa `simd/archsimd`. A Trogon mantém sua verificação de AVX2. Os shaders e o coletor de lixo permanecem os da versão anterior.

## Testar o escalonador experimental

Para usar a entrega direta no Harbor, execute na raiz que contém `forks/`

```sh
TROGON_LOCKED=1 ./forks/trogon-go/trogon/harbor
```

O lançador passa `GODEBUG=trogonlocked=1` somente ao jogo. É possível comparar o mesmo executável compilado pelo fork com `GODEBUG=trogonlocked=0` e `GODEBUG=trogonlocked=1`. Essa opção é lida ao iniciar o processo e fica desligada por padrão.

Para goroutines que usaram `runtime.LockOSThread` e esperam por um canal, uma seleção ou `time.Sleep`, o runtime pode entregar um processador Go ocioso diretamente à thread estacionada. A thread marca a própria entrada e saída da espera. Quando a thread ainda está em transição, falta um processador disponível ou o runtime está parando o programa, o caminho normal continua valendo. O recurso não altera a afinidade de CPU, a prioridade do processo, o escalonamento de `Gosched` ou a resolução de temporizadores do Linux.

Os testes de troca de mensagens usam bloqueios aninhados, temporizadores, coleta de lixo e alterações de `GOMAXPROCS`. Para medir o custo de uma ida e volta entre duas threads, na raiz do fork use

```sh
./trogon/go -C src test -count=1 -run '^TestTrogon(Heap|Locked)$' runtime
GODEBUG=trogonlocked=0 ./trogon/go -C src test -cpu=4 -run '^$' -bench '^BenchmarkTrogonLocked$' runtime
GODEBUG=trogonlocked=1 ./trogon/go -C src test -cpu=4 -run '^$' -bench '^BenchmarkTrogonLocked$' runtime
```

## Reconstruir e testar

O executável compilado fica em `bin/go` dentro deste checkout. Para reconstruí-lo é necessário outro Go compatível no PATH ou indicado em `GOROOT_BOOTSTRAP`. Em uma cópia nova, comece por `./trogon/build.bash`. Para mudar as regras, edite os arquivos em `src/cmd/compile/internal/ssa/_gen`, depois regenere os arquivos Go e reconstrua o compilador.

```sh
cd forks/trogon-go
GOEXPERIMENT='' ./trogon/go -C src generate cmd/compile/internal/ssa
./trogon/build.bash
./trogon/go -C src test -count=1 -run '^TestTrogonVecInline$' cmd/compile/internal/test
./trogon/go -C src test -count=1 -run '^Test$/^codegen$/^simd(_broadcast)?\.go$|^Test$/^simd$/^scalar_broadcast\.go$' cmd/internal/testdir
./trogon/go -C src test -count=1 -run '^TestGeneratedFilesUpToDate$' cmd/compile/internal/ssa
./trogon/go -C src test -count=1 -short simd/archsimd
```

Ao comparar revisões experimentais com a mesma string de versão, use um `GOCACHE` distinto para cada revisão. O cache pode reutilizar código compilado antes da alteração. Para distribuir outra compilação do fork, mude também a identificação em `VERSION`.
