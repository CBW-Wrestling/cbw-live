# Spec Delta

## Purpose

Ler as filas de lutas do UWW Arena e do cbw-teams ao mesmo tempo e juntá-las por área, para que as telas do cbw-live acompanhem um evento com áreas nos dois sistemas.

## ADDED Requirements

### Requirement: Segunda fonte opcional
O cbw-live SHALL aceitar, além do Arena, uma segunda fonte de filas (o cbw-teams), com endereço e credenciais próprios, configurados pelo operador. Sem essa configuração, MUST funcionar como hoje, só com o Arena.

#### Scenario: Só o Arena configurado
- **WHEN** a segunda fonte não está configurada
- **THEN** as filas e os overlays funcionam como antes desta mudança

#### Scenario: Duas fontes configuradas
- **WHEN** o Arena e o cbw-teams estão configurados
- **THEN** os eventos e tapetes das duas fontes ficam disponíveis

### Requirement: Falha de uma fonte
A falha de uma fonte MUST NOT apagar nem travar as filas da outra.

#### Scenario: cbw-teams fora do ar
- **WHEN** o cbw-teams não responde e o Arena responde
- **THEN** as filas do Arena continuam atualizadas e as do cbw-teams mantêm o último estado lido até a fonte voltar

### Requirement: Área pelo nome do tapete
Tapetes de mesmo nome, em qualquer evento de qualquer fonte, SHALL formar uma única área. A comparação dos nomes MUST ignorar maiúsculas e minúsculas e espaços no início e no fim. Nenhuma outra variação de nome é tratada.

#### Scenario: Mesmo nome nas duas fontes
- **WHEN** o Arena tem um evento com o tapete "A" e o cbw-teams tem uma competição com o tapete "A"
- **THEN** os dois pertencem à área A

#### Scenario: Diferença de caixa e espaço
- **WHEN** uma fonte informa o tapete "a " e a outra informa "A"
- **THEN** os dois pertencem à área A

#### Scenario: Nome diferente
- **WHEN** uma fonte informa o tapete "Mat A" e a outra informa "A"
- **THEN** são duas áreas distintas

### Requirement: Fonte ativa da área
A fonte ativa de uma área SHALL ser a da luta carregada no UWW Timing da área. Sem essa informação, MUST ser a fonte que tem lutas abertas na área. Num empate, a escolha anterior se mantém.

#### Scenario: Timing carregou luta do cbw-teams
- **WHEN** o Timing da área A carrega uma luta que existe na fila do cbw-teams
- **THEN** o cbw-teams passa a ser a fonte ativa da área A

#### Scenario: Sem Timing e só uma fonte com lutas
- **WHEN** o Timing da área não está conectado e só o Arena tem lutas abertas na área
- **THEN** o Arena é a fonte ativa da área

### Requirement: Atualização das filas
As filas SHALL ser relidas periodicamente em todas as fontes. Um aviso de alteração recebido por webhook MUST provocar a releitura imediata de todas as fontes, sem depender de qual fonte enviou o aviso.

#### Scenario: Aviso do cbw-teams
- **WHEN** o cbw-teams envia o aviso de alteração depois de uma reordenação
- **THEN** o cbw-live relê as filas na hora e as telas mostram a nova ordem

#### Scenario: Alteração sem aviso
- **WHEN** a ordem muda numa fonte que não envia aviso
- **THEN** a nova ordem aparece na próxima releitura periódica
