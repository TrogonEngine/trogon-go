# Trogon Go compartilhado

Fork da Trogon baseado no [Go 1.27.5](https://github.com/golang/go/tree/go1.27.5), no commit de origem `f5502b774a978526436e7e00b1ddcdd37467d183`. O ramo padrão se chama `trogon`. O binário identifica a versão como `go1.27.5-trogon9`. A licença do Go está em [LICENSE](../LICENSE).

## Uma base para o Studio e o Harbor

O compilador SIMD, a rotina opcional do escalonador e a medição de blocos de memória do profiler ficam em um único checkout. A identificação `trogon9` distingue os binários desta revisão no cache do Go. O ramo continua sendo `trogon`. O comando `./forks/trogon-go/trogon/go env GOROOT` deve indicar este diretório.

## Compilar a árvore de desenvolvimento

A partir da raiz que contém `forks/`, `harbor/` e `trogon/`, execute

```sh
./forks/trogon-go/trogon/dev-build
```

O comando cria um diretório novo em `output/trogon-go/` com Studio, Harbor, ponte MCP e `toolchain.txt`. A última linha mostra como abrir o Studio com `TROGON_GO` apontando para este fork. Assim os processos de desenvolvimento usam o mesmo compilador. Esse caminho usa os fontes locais e preserva os resultados de compilações anteriores.

Para compilar apenas um programa enquanto outro agente edita o restante do workspace, defina `TROGON_TARGET` como `studio`, `harbor` ou `mcp-bridge`. O padrão `all` gera os três. Por exemplo, `TROGON_TARGET=studio ./forks/trogon-go/trogon/dev-build` ignora o código do Harbor e da ponte que o Studio não importa.

Os pacotes com o Harbor incluem a cena em `assets/harbor.stage.json`. Em builds locais, o script executa `harbor -check-stage` para validar a cena sem abrir uma janela. Mantenha a pasta `assets` junto ao executável ao mover o pacote.

O [workspace de desenvolvimento](dev.work) reúne os dois módulos locais. Uma única chamada a `go build` compila Studio, Harbor e a ponte MCP com as mesmas opções e tags `agentapi,trogonruntime`. Assim os três executáveis compartilham a compilação do runtime e dos pacotes da engine. A ponte continua sendo um processo externo.

No jogo independente, compile com as mesmas tags para consultar o runtime pelo MCP. A tag `trogonruntime` acrescenta dois contadores por goroutine e registra a quantidade e os bytes solicitados ao heap. Use a diferença entre duas leituras de `runtime.TrogonAllocations()` na mesma goroutine. Para medir o custo de produção, compile novamente sem essa tag.

A tag também habilita `runtime.TrogonSweepIdle`. O limitador oferece parte da folga do frame à varredura de páginas já pendente. A rotina verifica o prazo entre blocos de memória e trabalha em até 32 blocos ou 250 µs por chamada. A marcação e o início dos ciclos continuam a cargo do GC do Go.

No MCP, leia `go_runtime` no relatório de sistemas ou frames. Nos relatórios de objetos esse campo fica em `game_process` ou `studio_process`. O parâmetro `sort=allocated` ordena sistemas ou objetos pelo total de bytes alocados. Para objetos, colete primeiro uma amostra com `sample_ticks`. Os resultados do sistema já incluem as alocações dos handlers executados na mesma goroutine.

O Studio grava perfis de CPU ao iniciar com `-train-pgo DIRETÓRIO` e usa o arquivo escolhido com `-game-pgo ARQUIVO`. Durante Play, a opção `-preview-functions DIRETÓRIO` permite substituir funções isoladas do exemplo `trogon/examples/livego`. Cada função usa um processo Go próprio. O estado permanece no jogo e o host valida o primeiro resultado da nova função antes da troca. Consulte `trogon/editor/docs/live-go.md` no repositório da engine.

## Reduzir o tempo de recompilação

O `dev-build` habilita `-trogonlinkcache` para guardar também os executáveis no cache local do Go. Ao montar outro pacote, o Go copia os resultados válidos para o novo diretório. Uma alteração no Studio só exige refazer os executáveis que dependem dela. Cada cópia pode ser modificada sem alterar o cache ou pacotes anteriores.

Para testar uma alteração sem gerar informações de depuração DWARF, execute

```sh
TROGON_FAST=1 TROGON_TARGET=studio ./forks/trogon-go/trogon/dev-build
```

O modo rápido usa `-ldflags=-w`. Ele mantém os símbolos e as pilhas de chamadas do Go. Para inspecionar variáveis ou usar pontos de parada no Delve, volte ao padrão `TROGON_FAST=0`. Os dois modos compartilham os pacotes compilados e guardam executáveis separados. O comando de abertura impresso pelo modo rápido passa as opções para o Play. O parâmetro `-trogonlinkcache` desse comando exige o fork.

Em outros projetos, adicione `-trogonlinkcache` à chamada de `go build` para ativar o recurso. A opção usa os mesmos identificadores de compilação e ligação do Go. O cache adicional é restrito a executáveis Go com o compilador `gc`, cgo desligado, sem bibliotecas Go compartilhadas ou `-toolexec` personalizado. O único argumento aceito em `-ldflags` para esse cache é `-w` sozinho. A opção `-a` força a recompilação.

No Linux, o Go tenta clonar executáveis de pelo menos 1 MiB antes de gravá-los no cache. Isso exige que o arquivo temporário e o cache estejam em um sistema de arquivos compatível com cópia na escrita. Se a clonagem falhar, o Go usa a cópia convencional. Na ausência de `TMPDIR` e `GOTMPDIR` explícitos, o `dev-build` usa a pasta do pacote como diretório temporário no Linux quando o cache de executáveis está ativo.

O cache ocupa espaço proporcional aos executáveis distintos até a limpeza normal do Go. Para omitir essa etapa em uma compilação avulsa, execute `TROGON_LINKCACHE=0 ./forks/trogon-go/trogon/dev-build`. A pasta `output/` continua recebendo um pacote independente por execução.

O [bench-build](bench-build) requer Python 3. Ele mede uma compilação completa, três recompilações sem mudanças e uma edição isolada. A opção `--compare` alterna os dois modos em seis edições distintas. O primeiro modo começa com cache vazio, e o segundo aproveita os pacotes do primeiro. Compare as medianas das edições. O script usa um cache temporário, confere os binários fora do intervalo medido e simula as edições com `-overlay`, preservando os fontes e os pacotes de `output/`.

```sh
TROGON_TARGET=studio ./forks/trogon-go/trogon/bench-build --compare
```

## Ferramentas opcionais no Linux

O build nativo inclui `trogon_rayquery` no Studio e no Harbor. O comando de abertura impresso pelo script define `GOFLAGS` e os caminhos dos dois auxiliares apenas para essa execução. Assim o Play, que compila o jogo em outra pasta, recebe as mesmas tags. Se você já usa `GOFLAGS`, combine as opções e mantenha uma única lista em `-tags`. O projeto e o dispositivo precisam habilitar as consultas de raios por hardware. O build de distribuição tem suas próprias tags.

Execute `TROGON_NATIVE_TOOLS=1 ./forks/trogon-go/trogon/dev-build` para incluir a prévia de malhas em Vulkan e o decodificador GStreamer. É preciso ter um compilador C, pkg-config, os cabeçalhos de Vulkan e os pacotes de desenvolvimento de GStreamer App e Video. Os executáveis Go continuam com `CGO_ENABLED=0`. Mantenha `trogon-meshshader` e `trogon-gstreamer` ao lado do Studio e do jogo. As bibliotecas e os plugins de mídia necessários também precisam estar disponíveis na máquina de destino.

Para executar os testes de vetores, compilador e runtime em ARM64 ou no emulador QEMU, veja [Verificação ARM64](ARM64.md).

## Compilar o Studio com o profiler da revisão fixa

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
* A opção experimental `-d=trogonvec=1` eleva de 80 para 120 o orçamento normal de inlining das funções que recebem ou retornam vetores de dois a quatro floats ou matrizes 3×3 e 4×4 por valor. A opção vem desligada no compilador. O lançador a habilita apenas em `github.com/trogonengine/trogon/physics/cloth`. Use `TROGON_VEC=0` para desligá-la no lançador.

* Com `-pgo=perfil.pprof` e `-d=trogonvec=2`, o compilador conserva o orçamento normal nos caminhos frios e limita o orçamento de inlining dos pontos quentes de vetores e matrizes a quatro vezes o normal.
* `-d=trogonauto=1` otimiza laços sobre arrays locais de 2 a 16 elementos, com até quatro somas, subtrações ou multiplicações por elemento. Em amd64 e arm64, o passe processa grupos de quatro `float32` ou dois `float64` e gera operações escalares para os elementos restantes. Uma matriz 3×3 de `float32` usa dois grupos e uma operação escalar por etapa. Um vetor de três componentes usa três operações escalares sem laço. Em amd64, as cópias de argumentos e resultados desses arrays na pilha seguem as mesmas larguras. Fatias, índices deslocados e laços com efeitos adicionais seguem o caminho normal.
* Em amd64, `-d=trogonauto=1` também carrega os bits de `float32` e `float64` diretamente em registradores inteiros quando a única operação sobre a leitura é obter os bits. Isso reduz o trabalho das comparações de poses e colisores. O sinal de zero e os bits de NaN são preservados.
* O passe replica um peso constante ou recebido em registrador uma vez para todos os grupos. A expressão `float32(a[i]*u) + float32(b[i]*v)` mantém os dois arredondamentos explícitos. Por padrão, o backend decide se pode fundir uma multiplicação e uma soma sem conversão intermediária.
* A biblioteca `core/vec` usa SIMD explícito em operações como `TransformDirections`, que aplica uma matriz 3×3 a vários vetores. Para comparar o passe automático sem a engine, rode `./trogon/bench-vectors --compiler-only` na raiz deste fork. A [integração contínua](../.github/workflows/trogon-go.yml) compila o fork, testa o compilador e o runtime e guarda as medições nativas de Linux amd64 e arm64 por 14 dias.

Para restringir os experimentos ao código da Trogon, use `-gcflags='github.com/trogonengine/...=-d=trogonauto=1,trogonvec=1'` com `go build`. O lançador do Harbor aceita `TROGON_AUTO=1` e `TROGON_RUNTIME=1` separadamente.

## Controlar o arredondamento em simulações

Em uma atualização de velocidade como `v - g*dt`, o arredondamento do produto pode mudar o instante em que o personagem toca o chão. Use `-d=trogonnofma=1` para impedir a fusão implícita e arredondar o produto antes da soma ou subtração. Chamadas explícitas a `math.FMA` continuam com um único arredondamento. Com essa opção, `trogonauto` também pode vetorizar expressões como `a[i]*u + b[i]*v`.

Para ativar a opção nos pacotes `github.com/trogonengine/...` do Studio e do Harbor, execute a partir da raiz do workspace.

```sh
TROGON_NOFMA=1 ./forks/trogon-go/trogon/dev-build
TROGON_NOFMA=1 TROGON_AUTO=1 ./forks/trogon-go/trogon/harbor
```

Os lançadores deixam a opção desligada por padrão. Use o comando impresso por `dev-build` para que o Play receba as mesmas opções da engine. Para incluir também a lógica do jogo em outro módulo, acrescente uma opção como `-gcflags='mygame/...=-d=trogonnofma=1'` à compilação. A opção afeta apenas os pacotes selecionados e controla uma fonte de variação entre CPUs. Continue verificando as gravações nas arquiteturas de destino.

## Testar o escalonador experimental

Para usar a entrega direta no Harbor, execute na raiz que contém `forks/`

```sh
TROGON_LOCKED=1 ./forks/trogon-go/trogon/harbor
```

Com `TROGON_LOCKED=2`, o modo adaptativo deixa o último processador Go ocioso disponível se houver trabalho concorrente. O lançador passa o modo selecionado em `GODEBUG` somente ao jogo. É possível comparar o mesmo executável compilado pelo fork com `GODEBUG=trogonlocked=0` e `GODEBUG=trogonlocked=1`. Essa opção é lida ao iniciar o processo e fica desligada por padrão.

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
./trogon/go -C src test -count=1 -run '^TestTrogon' cmd/compile/internal/test
./trogon/go -C src test -count=1 -tags=trogonruntime -run '^Test(Trogon|Sizeof)' runtime runtime/metrics
./trogon/go -C src test -count=1 -run '^Test$/^codegen$/^simd(_broadcast)?\.go$|^Test$/^simd$/^scalar_broadcast\.go$' cmd/internal/testdir
./trogon/go -C src test -count=1 -run '^TestGeneratedFilesUpToDate$' cmd/compile/internal/ssa
./trogon/go -C src test -count=1 -short simd/archsimd
```

Ao comparar revisões experimentais com a mesma string de versão, use um `GOCACHE` distinto para cada revisão. O cache pode reutilizar código compilado antes da alteração. Para distribuir outra compilação do fork, mude também a identificação em `VERSION`.
