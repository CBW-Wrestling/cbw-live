# Design

## Context

Ver `proposal.md` para a motivação e `specs/` para os requisitos.

Estado atual do cbw-live relevante para esta mudança:

- Lê um único servidor de competição (`ARENA_URL`) com o cliente de `internal/arena`. Por tapete, chama `GET scoreboard/fight/open/{matId}` e guarda todas as lutas abertas em `MatState.openFights`. Hoje só publica a luta atual (`Fight`) e a quantidade (`OpenFights`).
- O estado fica por chave `Key(eventID, matName)`. A noção de área (`internal/live/area.go`) junta eventos pelo nome do tapete e escolhe o evento ativo por `areaRank`: evento listado, Timing conectado, última mensagem ao vivo, luta aberta.
- O ao vivo vem do UWW Timing. A conexão direta na porta 9696 (`internal/timing`, `internal/live/timingfeed.go`) traz `mch` (luta carregada, com `fightId`), relógio, placar e `wmh` (vencedor). Também chega pelo Mercure do Arena.
- `POST /webhook/arena` recebe avisos e antecipa o resync. O resync periódico (`Resync`) continua sempre ativo.
- As páginas em `web/` são servidas sem login e assinam o hub pelo proxy `/hub`.

O cbw-teams oferece as mesmas rotas de leitura (`oauth/v2/token`, `scoreboard/sport-event`, `scoreboard/fight/open/{mat}`) e envia o webhook `{"entity":"Fight","action":"update","id":"0"}` a cada gravação, inclusive quando a ordem muda. O cbw-teams ainda não tem integração com o Timing, por isso esta tela fica no cbw-live.

## Goals / Non-Goals

**Goals:**
- Ler a segunda fonte com o mesmo cliente e o mesmo formato do Arena.
- Fazer a saída da luta encerrada no Timing (`wmh`) valer para todas as telas abertas e sobreviver a uma recarga da página.
- Manter os overlays e a página de controle como estão quando só o Arena está configurado.

**Non-Goals:**
- Mudanças no cbw-teams ou no Arena.
- Horário estimado, chamada sonora ou qualquer ação a partir do quadro.
- Autenticação do quadro. Ele é público na rede do evento, como os overlays.
- Mais de duas fontes.

## Decisions

### 1. A segunda fonte é outro cliente `arena.Client`

O cbw-teams fala o mesmo protocolo de leitura que o Arena. Por isso a segunda fonte usa outra instância do mesmo cliente, com variáveis próprias:

- `TEAMS_URL`
- `TEAMS_CLIENT_ID`
- `TEAMS_CLIENT_SECRET`
- `TEAMS_API_KEY`

Os nomes ainda podem mudar na implementação. Sem `TEAMS_URL`, nada muda. O `cbwlive setup` não pergunta por essas variáveis, porque o operador as configura à mão.

- *Alternativa:* um cliente específico do cbw-teams. Foi descartada porque duplicaria código para um protocolo idêntico.

### 2. A chave do estado inclui a fonte

Os IDs de evento do Arena e do cbw-teams podem colidir. Por isso a chave interna passa a incluir a fonte, por exemplo `teams:<eventId>`, e só a fonte nova recebe o prefixo. Assim, as chaves e os tópicos que os overlays já usam com o Arena ficam iguais.

O `MatState` ganha a identificação da fonte.

- *Alternativa:* prefixar também o Arena. Foi descartada porque mudaria URLs com `&event=<id>` já em uso.

### 3. Uma sincronização por fonte, com falha isolada

Cada fonte é lida em sequência no mesmo ciclo de resync. Erro numa fonte mantém o último estado dela e não interrompe a outra. O cálculo de "evento listado" (`s.listed`) é feito por fonte. Uma fonte fora do ar não tira da lista os eventos da outra nem os seus próprios.

### 4. Qualquer webhook relê as duas fontes

A rota `POST /webhook/arena` continua sendo a única. Qualquer aviso válido dispara a releitura de todas as fontes. O cbw-teams é configurado para enviar a essa rota, com o mesmo token. O custo é pequeno: poucas chamadas por tapete.

Não se conta com o webhook do Arena quando só a ordem muda. Esse comportamento não foi verificado, e o resync periódico garante a atualização.

- *Alternativa:* uma rota por fonte. Foi descartada porque não traz ganho e cria mais uma configuração no cbw-teams.

### 5. A fonte ativa estende `areaRank`

A regra atual já escolhe o evento ativo por área. A mudança é que eventos das duas fontes passam a disputar a mesma área. Antes dos critérios atuais, entra um critério novo: a luta carregada no Timing (`mch`) pertence à fila daquele evento. Um segundo critério vale só quando a área tem as duas fontes: o evento com luta aberta vem antes de conexão e última mensagem ao vivo, para a fonte sem lutas não continuar ativa. Isso cobre o requisito "fonte ativa = a da luta carregada" sem mudar o caso de uma fonte só.

### 6. A fila da área é montada no servidor

O cbw-live monta a fila de cada área e publica no hub. O quadro não monta a fila no navegador.

A fila tem dois blocos:
- o principal, com as lutas abertas do evento ativo;
- o "depois", com as lutas abertas dos outros eventos da área, agrupados por fonte.

Cada luta é reduzida ao que o quadro mostra: `id`, nomes, clubes e categoria. O bloco principal fica sem a luta que deu `wmh`. Os blocos são publicados num tópico por área, próprio do quadro, por exemplo `…/board/{mat}`, além de um estado inicial por `GET`. O quadro com várias áreas assina um tópico por área.

O placar e o relógio continuam vindo do tópico de área que já existe. O quadro reaproveita a lógica de leitura do overlay.

- *Alternativa:* publicar as lutas brutas e filtrar no navegador. Foi descartada porque a regra do `wmh` ficaria em cada tela, que perderia o estado ao recarregar.

### 7. Lutas encerradas no Timing ficam guardadas no servidor

Ao receber `wmh`, o cbw-live marca o `fightId` carregado (do último `mch` daquela área) como encerrado. A marca sai em dois casos:
- a luta deixa de aparecer na fila da fonte, porque o resultado foi lançado;
- o Timing envia `mch` com o mesmo `fightId`, porque a luta foi carregada de novo.

A marca fica em memória. Se o cbw-live reiniciar, a luta volta até o servidor de competição parar de listá-la. Isso é aceitável.

### 8. Campos de cada linha

O formato é `número | estilo - peso - classe | Nome (Clube) x Nome (Clube)`, por exemplo `106 | FS - 65 KG - Seniors | Nome (Clube) x Nome (Clube)`.

| Parte | Campo no cbw-teams (`internal/store/broadcast.go`) | Campo no Arena |
|---|---|---|
| Número | `fightNumber` | `fightNumber` (inteiro) |
| Estilo | `sportAlternateName` | `sportAlternateName` (`FS`, `GR`, `WW`) |
| Peso | `weightCategoryName` | `weightCategoryName` (`65 kg`) |
| Classe | `audienceName` | `audienceName` (`Seniors`, `U17`) |
| Nome | `fighter1DisplayName` / `fighter2DisplayName` | `fighter1DisplayName` / `fighter2DisplayName` (já usado pelo overlay) |
| Clube | `team1AlternateName` / `team2AlternateName` (código da equipe) | `team1AlternateName` / `team2AlternateName`: **código, não o nome** (`81` num nacional, `IRI` num internacional). Nome do clube ausente |

Campos conferidos em captura local já existente (`data/mercure-all.jsonl`, `state.fight`, que é a luta crua de `fight/open`). Os tapetes aparecem como `A`, `B` e `C`. O Arena não traz o nome do clube na luta, só o código. Por decisão do usuário, o nome vem de um arquivo `clubs.json` em `ASSETS_DIR` (objeto código → nome curto), com cópia inicial embutida a partir de `LOGOS-CLUBES.md`. Vale para as duas fontes; sem entrada, o quadro mostra o código.

A redução da luta (decisão 6) já entrega as partes prontas. Assim, o quadro não conhece os nomes de campo de cada fonte.

### 9. Comparação dos nomes de tapete

A comparação ignora maiúsculas e minúsculas e os espaços nas pontas, nada além disso. A mensagem `mch` do Timing traz o tapete como `A` (exemplo em `internal/live/timingfeed.go`), e o cbw-teams usa A, B, C. Por isso não se trata "Mat A" nem números. Se um evento real usar outro padrão, o tapete é renomeado na fonte.

O nome exibido na área é o do Arena, para os tópicos dos overlays não mudarem. Sem tapete do Arena, vale o primeiro visto.

### 10. Página nova `web/board.html`

É uma página estática no mesmo padrão das demais, sem framework novo.
- A URL é `/board.html?mat=A,B`. O nome do arquivo ainda pode mudar.
- O leiaute usa colunas flexíveis de largura igual. Os tamanhos em unidades relativas fazem o zoom do navegador controlar quanto cabe.
- O destaque fica no topo de cada coluna e a fila abaixo, com rolagem vertical apenas quando a fila não couber.
- Usa as cores e os componentes de `ui.css`, das telas de operação. `themes.css` não serve: contém só os modelos de placar do overlay.

## Risks / Trade-offs

- [Nomes dos tapetes diferentes nas duas fontes, como "A" num e "Mat A" no outro] → A área não se forma. Conferir os nomes no Arena antes do evento e renomear o tapete na fonte (decisão 9).
- [Clube novo sem entrada em `clubs.json`] → O quadro mostra o código até alguém acrescentar a linha.
- [`wmh` perdido com o Timing caindo no fim da luta] → A luta fica em destaque até o resultado ser lançado no servidor, que é o mesmo comportamento sem Timing.
- [`mch` sem correspondência na fila, como uma luta já fora da fila ou de outro sistema] → O destaque usa a primeira da fila do evento ativo, como hoje (`pickFight`).
- [Hub Mercure do Arena fora do ar num dia só de equipes] → O cbw-live publica no hub configurado em `MERCURE_HUB_URL`, que hoje é o do Arena. Nesse dia, o hub precisa estar de pé ou ser trocado pelo do cbw-teams. Isso fica documentado no README.
- [Tela pública mostra nomes de atletas] → É o propósito da tela e vale só na rede local do evento, como os overlays. O quadro não mostra mais nenhum dado pessoal além de nome, clube e categoria.

## Migration Plan

- Sem a segunda fonte configurada, o comportamento continua o mesmo. Isso é verificado pelos testes atuais de `area` e `syncer`.
- Para ativar, configure as variáveis `TEAMS_*` e o webhook do cbw-teams apontando para `POST /webhook/arena` do cbw-live, e reinicie o cbw-live.
- Para reverter, remova as variáveis `TEAMS_*` e reinicie.

## Open Questions

- Nome final da página e do tópico do quadro.
