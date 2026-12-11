# Proposal

## Why

Quem está na área de aquecimento não sabe em que tapete e em que ordem vai lutar. Também não sabe quanto falta para a luta atual acabar. Hoje a ordem de luta só aparece nas telas do Arena e do cbw-teams, que exigem login e não mostram tempo nem placar. Num mesmo evento, algumas áreas rodam pelo Arena (individual) e outras pelo cbw-teams (equipes), e nenhuma tela junta as duas.

## What Changes

- Nova tela pública, sem login, na rede do evento: o **quadro de aquecimento**.
  - Sem filtro, mostra todas as áreas lado a lado. O público ajusta o tamanho com o zoom do navegador.
  - Com `?mat=A`, mostra só a área A. Com `?mat=A,B`, mostra as áreas A e B.
  - Funciona em tela cheia no navegador.
- Em cada área:
  - A luta atual fica em destaque no topo, com tempo e placar vindos do UWW Timing.
  - As demais lutas aparecem abaixo, na ordem da fila.
  - Cada linha mostra nome, clube e categoria dos dois atletas.
- Quando o Timing encerra a luta, ela sai da tela na hora, mesmo antes da aprovação no servidor, e as demais sobem.
- A fila vem do servidor de competição. Quando o diretor muda a ordem, a tela acompanha sozinha, mesmo com o Timing desconectado.
- O cbw-live passa a ler duas fontes de fila ao mesmo tempo:
  - o Arena, como já faz hoje;
  - o cbw-teams, com URL e credenciais próprias, configuradas à mão.
  - A área é identificada pelo nome do tapete nas duas fontes.
- Uma área pode ter lutas pendentes nas duas fontes ao mesmo tempo. Nesse caso, a fila da fonte ativa no Timing vem primeiro e a fila da outra fonte aparece abaixo, num bloco separado.
- O quadro não mostra horário estimado.

## Capabilities

### New Capabilities

- `warmup-board`: tela pública com a ordem de luta das áreas, a luta atual em destaque com tempo e placar, filtro por área e saída imediata da luta encerrada no Timing.
- `queue-sources`: leitura das filas de lutas do Arena e do cbw-teams ao mesmo tempo, associação por nome de tapete e escolha da fonte ativa de cada área.

### Modified Capabilities

Nenhuma. O projeto ainda não tem specs publicadas.

## Impact

- **cbw-live:**
  - configuração da segunda fonte (variáveis novas ao lado de `ARENA_URL`);
  - sincronização das filas (`internal/live/syncer.go`, `internal/live/area.go`);
  - nova página em `web/`;
  - publicação da fila completa de cada área no hub.
- **Webhook:** a rota `POST /webhook/arena` passa a disparar a releitura das duas fontes. O resync periódico continua como reserva.
- **cbw-teams:** nenhuma mudança. Ele já oferece `fight/open` e envia webhook a cada gravação.
- **Arena:** nenhuma mudança. O cbw-live só lê.
- **Overlays existentes:** a escolha da área ativa passa a considerar eventos das duas fontes. O comportamento de `?mat=A` no overlay precisa continuar o mesmo quando há uma fonte só.
