# Spec Delta

## Purpose

Mostrar ao público da área de aquecimento, numa tela pública, a ordem de luta de cada área. A luta atual aparece em destaque, com tempo e placar ao vivo.

## ADDED Requirements

### Requirement: Acesso público
O quadro de aquecimento SHALL abrir por uma URL fixa, sem login, para qualquer navegador da rede do evento. Ele MUST NOT oferecer nenhuma ação que altere dados.

#### Scenario: Abrir sem login
- **WHEN** alguém abre a URL do quadro num navegador da rede do evento
- **THEN** o quadro aparece sem pedir usuário nem senha

#### Scenario: Somente leitura
- **WHEN** o quadro está aberto
- **THEN** nenhum controle da tela altera lutas, filas ou gráficos

### Requirement: Escolha das áreas
Sem o parâmetro `mat`, o quadro SHALL mostrar todas as áreas conhecidas, lado a lado, em ordem de nome. Com `mat`, MUST mostrar somente as áreas listadas, separadas por vírgula, na ordem informada.

#### Scenario: Todas as áreas
- **WHEN** a URL não tem o parâmetro `mat` e o evento tem as áreas A, B, C e D
- **THEN** o quadro mostra as quatro áreas lado a lado

#### Scenario: Uma área
- **WHEN** a URL tem `?mat=A`
- **THEN** o quadro mostra somente a área A

#### Scenario: Duas áreas
- **WHEN** a URL tem `?mat=A,B`
- **THEN** o quadro mostra somente as áreas A e B, nessa ordem

#### Scenario: Área sem lutas
- **WHEN** uma área pedida não tem nenhuma luta na fila
- **THEN** a coluna da área aparece com a indicação de que não há lutas

### Requirement: Leiaute para telão
O quadro SHALL funcionar em tela cheia no navegador. Ao reduzir o zoom, MUST caber mais conteúdo, sem barra de rolagem horizontal dentro de cada área.

#### Scenario: Zoom reduzido
- **WHEN** o usuário reduz o zoom do navegador com várias áreas na tela
- **THEN** as áreas continuam lado a lado e os textos ficam menores, sem cortar a fila no sentido horizontal

### Requirement: Conteúdo de cada luta
Cada luta do quadro SHALL mostrar, nesta ordem: o número da luta, a categoria (estilo, peso e classe de idade) e os dois atletas, cada um com seu clube. A linha MUST seguir o formato `número | estilo - peso - classe | Nome (Clube) x Nome (Clube)`.

#### Scenario: Luta na fila
- **WHEN** a luta 106, de estilo livre, 65 kg, Seniors, está na fila de uma área
- **THEN** a linha mostra `106 | FS - 65 KG - Seniors | Nome (Clube) x Nome (Clube)`, com os nomes e clubes dos dois atletas

#### Scenario: Nome do clube
- **WHEN** a fonte informa o código do clube e o arquivo de nomes do cbw-live tem esse código
- **THEN** a linha mostra o nome do arquivo entre parênteses

#### Scenario: Código sem nome
- **WHEN** o arquivo de nomes não tem o código informado pela fonte
- **THEN** a linha mostra o próprio código entre parênteses

#### Scenario: Campo ausente na fonte
- **WHEN** a fonte não informa o clube de um atleta
- **THEN** a linha mostra o nome do atleta sem os parênteses, e o resto da linha não muda

### Requirement: Luta atual em destaque
A primeira luta de cada área SHALL aparecer em destaque, acima das demais. Com o UWW Timing conectado à área, a luta atual MUST ser a carregada no Timing e mostrar o tempo e o placar ao vivo.

#### Scenario: Timing conectado
- **WHEN** o Timing da área carregou uma luta e o cronômetro está correndo
- **THEN** essa luta aparece em destaque, com o tempo e o placar atualizados ao vivo

#### Scenario: Timing desconectado
- **WHEN** o Timing da área não está conectado
- **THEN** a primeira luta da fila aparece em destaque, sem tempo e sem placar, e as demais continuam na ordem da fila

### Requirement: Saída da luta encerrada no Timing
Quando o Timing declarar o vencedor de uma luta, o quadro SHALL tirá-la da tela imediatamente, sem esperar a aprovação no servidor. As demais lutas MUST subir uma posição.

#### Scenario: Vencedor declarado
- **WHEN** o Timing declara o vencedor da luta atual e o servidor ainda lista a luta como aberta
- **THEN** a luta sai do quadro e a próxima da fila passa ao destaque

#### Scenario: Luta carregada de novo
- **WHEN** o Timing carrega de novo uma luta que tinha saído do quadro, e o servidor ainda a lista como aberta
- **THEN** a luta volta ao quadro em destaque

### Requirement: Ordem da fila
As lutas abaixo da atual SHALL seguir a ordem da fila do servidor de competição. Mudanças de ordem, inclusão e retirada de lutas MUST aparecer no quadro sem recarregar a página.

#### Scenario: Diretor reordena
- **WHEN** o diretor muda a ordem de lutas de uma área no servidor de competição
- **THEN** o quadro mostra a nova ordem sem que ninguém recarregue a página

#### Scenario: Resultado lançado sem Timing
- **WHEN** o Timing da área está desconectado e o resultado da luta atual é lançado no servidor
- **THEN** a luta sai do quadro quando o servidor deixar de listá-la como aberta

### Requirement: Filas de duas fontes na mesma área
Quando uma área tiver lutas abertas no Arena e no cbw-teams, o quadro SHALL mostrar primeiro a fila da fonte ativa. A fila da outra fonte MUST aparecer abaixo, num bloco separado e identificado.

#### Scenario: Individual terminando, equipes na fila
- **WHEN** a área A tem lutas abertas no Arena e no cbw-teams, e o Timing da área carregou uma luta do Arena
- **THEN** o quadro mostra primeiro a fila do Arena e, abaixo, o bloco com a fila do cbw-teams

#### Scenario: Troca de fonte
- **WHEN** o Timing da área passa a carregar uma luta do cbw-teams
- **THEN** a fila do cbw-teams sobe para o topo e a do Arena, se ainda tiver lutas, vai para o bloco de baixo

### Requirement: Sem horário estimado
O quadro MUST NOT mostrar horário previsto para as lutas. A ordem na fila é a única indicação de quando cada luta acontece.

#### Scenario: Fila longa
- **WHEN** uma área tem várias lutas na fila
- **THEN** o quadro mostra as lutas em ordem, sem horário previsto
