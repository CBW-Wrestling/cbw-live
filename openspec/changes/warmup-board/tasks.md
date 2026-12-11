# Tasks

## 1. Conferir os campos do Arena

- [x] 1.1 Num Arena local com competição e atletas fictícios (nunca num evento em andamento), capturar uma resposta de `GET scoreboard/fight/open/{matId}`. Anotar no `design.md` (decisão 8) os campos de número, estilo, peso, classe e clube, e o nome dos tapetes. Verificar: a tabela da decisão 8 não tem mais "a conferir", ou os campos ausentes estão marcados e a decisão voltou ao usuário.
- [x] 1.2 Salvar a resposta, sem segredos e com nomes fictícios, como fixture em `internal/arena/testdata/`. Verificar: `grep` na fixture não encontra token nem nome real.

## 2. Configuração da segunda fonte

- [x] 2.1 Adicionar `TEAMS_URL`, `TEAMS_CLIENT_ID`, `TEAMS_CLIENT_SECRET` e `TEAMS_API_KEY` em `internal/config/config.go`. A segunda fonte é opcional: fica desligada com `TEAMS_URL` vazio. Verificar: testes de `config` cobrem a fonte ausente e a presente, e `go test ./internal/config/...` passa.
- [x] 2.2 Criar o segundo `arena.Client` em `cmd/cbwlive/main.go` quando `TEAMS_URL` estiver definido e registrar a fonte no log de início. Verificar: sem `TEAMS_URL`, o log e o comportamento são iguais aos de antes; com ela, o log mostra as duas fontes.
- [x] 2.3 Documentar as variáveis `TEAMS_*` e o webhook do cbw-teams apontando para `POST /webhook/arena`, com o mesmo token, no `README.md` e no `README.en.md`. Verificar: os dois READMEs têm a seção, com os mesmos nomes de variável do código.

## 3. Sincronização de duas fontes (queue-sources)

- [x] 3.1 Incluir a fonte no `MatState` e prefixar com `teams:` a chave e o ID de evento vindos do cbw-teams. As chaves do Arena não mudam. Verificar: teste confirma que o mesmo ID de evento nas duas fontes gera chaves distintas e que as chaves do Arena continuam iguais.
- [x] 3.2 Fazer o resync percorrer as duas fontes, com `listed` calculado por fonte e falha isolada. Verificar: teste com uma fonte falsa que falha mostra a outra atualizada e a que falhou mantendo o último estado.
- [x] 3.3 Comparar os nomes de tapete ignorando maiúsculas e minúsculas e espaços nas pontas, nas áreas e no parâmetro `mat`. Verificar: testes de `area` cobrem "a " = "A" e "Mat A" ≠ "A".
- [x] 3.4 Estender `areaRank`: um evento que tem na fila o `fightId` do último `mch` da área vem antes dos critérios atuais. Verificar: teste com eventos das duas fontes na mesma área troca o evento ativo ao chegar um `mch` da outra fonte, e os testes atuais de `area` continuam passando.
- [x] 3.5 Fazer qualquer webhook válido em `POST /webhook/arena` disparar a releitura das duas fontes. Verificar: teste do handler confirma uma releitura de cada fonte após um aviso.
- [ ] 3.6 Garantir que, só com o Arena, overlay e controle continuem iguais. Verificar: `go test -race ./...` passa sem mudar os testes existentes de overlay, `area` e `syncer`.

## 4. Fila da área e lutas encerradas no Timing

- [x] 4.1 Reduzir cada luta às partes exibidas (`id`, número, estilo, peso, classe, nome e clube dos dois lados), com o mapeamento por fonte da decisão 8. Campos ausentes ficam vazios. Verificar: testes com a fixture do Arena (1.2) e com uma luta no formato do cbw-teams geram as mesmas partes.
- [x] 4.2 Marcar como encerrado o `fightId` do último `mch` da área ao receber `wmh`. A marca sai quando a luta deixa a fila da fonte ou quando chega um novo `mch` com o mesmo `fightId`. Verificar: testes cobrem as três transições.
- [x] 4.3 Montar a fila da área: bloco principal com o evento ativo, sem as lutas marcadas, e bloco "depois" com os outros eventos da área, agrupados por fonte. Verificar: teste com lutas nas duas fontes confere a ordem dos blocos e a saída da luta marcada.
- [x] 4.4 Publicar a fila no tópico do quadro por área e oferecer o estado inicial por `GET`, sem login. Verificar: teste do handler devolve a fila de `?mat=A,B`; uma reordenação no syncer publica uma nova mensagem no tópico.

## 5. Página do quadro (warmup-board)

- [x] 5.1 Criar `web/board.html` com as colunas por área, lendo `?mat=` separado por vírgula; sem `mat`, todas as áreas em ordem de nome. Verificar: no navegador, com dados de `mocks.js` ou da fonte fictícia, `?mat=A`, `?mat=A,B` e sem `mat` mostram as áreas esperadas; uma área sem lutas mostra o aviso.
- [x] 5.2 Mostrar a luta atual em destaque, com tempo e placar do tópico de área existente, reaproveitando a leitura do overlay. Sem Timing, a primeira da fila aparece sem placar. Verificar: com o Timing simulado (`internal/timing/testdata/session.json`), o relógio e o placar mudam ao vivo; desligado, o placar some e a fila continua.
- [x] 5.3 Mostrar cada linha no formato `106 | FS - 65 KG - Seniors | Nome (Clube) x Nome (Clube)`, sem parênteses quando falta o clube, e o bloco "Depois: …" identificado pela fonte. Verificar: conferir no navegador os dois casos e o bloco.
- [x] 5.4 Fazer o leiaute para telão: tela cheia, colunas de largura igual, tamanhos relativos, rolagem só vertical dentro da área, cores de `ui.css`, sem nenhum controle que altere dados. Verificar: em 1920×1080, com 4 áreas, reduzir o zoom a 50% mantém as áreas lado a lado sem rolagem horizontal.
- [x] 5.5 Ligar a home (`web/index.html`) ao quadro e documentar a URL e os filtros no `README.md` e no `README.en.md`. Verificar: o link da home abre o quadro e os READMEs citam `?mat=A` e `?mat=A,B`.

## 6. Ensaio integrado

- [ ] 6.1 Com dados fictícios, rodar o Arena local e o cbw-teams com tapetes A e B, o cbw-live com as duas fontes e o quadro aberto. Fluxo: o diretor reordena no cbw-teams; a luta atual recebe `wmh` pelo Timing simulado; o cbw-teams cai e volta. Verificar: a reordenação aparece sem recarregar, a luta sai na hora do `wmh` e as filas do Arena continuam com o cbw-teams fora do ar.
- [ ] 6.2 Rodar `go vet ./...` e `go test -race ./...`. Verificar: os dois passam.

## Workflow follow-up

- Arquivar a change depois da revisão e do ensaio.
