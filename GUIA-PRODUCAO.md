# Guia de produção: Arena em outro PC, cbw-live neste Mac

São três tipos de computador, cada um com seu IP:

| Marcador | Qual computador | O que roda nele | Porta |
|---|---|---|---|
| `<IP-ARENA>` | PC do Arena | UWW Arena (Docker) e Mercure | 8080 |
| `<IP-PLACAR>` | Cada PC de mesa (um por tapete) | UWW Timing, o placar | 9696 |
| `<IP-CBWLIVE>` | Este Mac | cbw-live | 8095 |

Quem chama quem, todos na mesma rede:

| De | Para | Para quê |
|---|---|---|
| cbw-live | `<IP-ARENA>:8080` | Buscar eventos e lutas, publicar e assinar no Mercure |
| cbw-live | `<IP-PLACAR>:9696` | Receber placar, tempo, challenge etc. |
| Arena | `<IP-CBWLIVE>:8095` | Avisar mudanças (webhook) |
| UWW Timing | `<IP-ARENA>:8080` | Operar as lutas |
| OBS / vMix / operador | `<IP-CBWLIVE>:8095` | Overlays e controle |

Nos comandos, troque cada marcador pelo número, sem os sinais `<` e `>`. Exemplo: `http://<IP-ARENA>:8080` vira `http://192.168.0.10:8080`.

### `localhost`, `host.docker.internal` ou IP?

| Endereço | O que significa | Quando usar |
|---|---|---|
| `localhost` | "O próprio computador (ou container) que está chamando" | Só no navegador ou OBS **do mesmo Mac** onde roda o cbw-live |
| `host.docker.internal` | "O computador que hospeda este Docker" | Só quando o Arena (Docker) e o cbw-live estão **no mesmo computador**, como nos testes locais |
| `<IP-CBWLIVE>` | O Mac, visto pela rede | Quando quem chama está em **outro computador**. É o caso de amanhã |

O webhook é chamado pelo Arena, de dentro do Docker, no PC do Arena. Por isso:

- `http://localhost:8095/webhook/arena`: **errado**, aponta para o próprio container do Arena.
- `http://host.docker.internal:8095/webhook/arena`: **errado amanhã**, aponta para o PC do Arena, onde o cbw-live não está.
- `http://<IP-CBWLIVE>:8095/webhook/arena`: **certo**.
- `http://<IP-ARENA>:8095/webhook/arena`: **errado**. O webhook leva o IP de quem **recebe**, não de quem envia.

## 1. Anotar os IPs

- **`<IP-CBWLIVE>` (este Mac):** Ajustes do Sistema → Wi-Fi → Detalhes → Endereço IP.
- **`<IP-ARENA>` e `<IP-PLACAR>` (Windows):** rode `ipconfig` em cada PC e anote o "Endereço IPv4".

O `ipconfig` pode mostrar vários IPs. Use o do adaptador Wi-Fi ou Ethernet que começa com os mesmos três números do `<IP-CBWLIVE>` (ex.: `192.168.0.x`). Ignore `vEthernet`, `WSL`, `Docker`, VPN, `169.254.x.x` e IPv6.

Se tiver acesso ao roteador, reserve esses IPs (DHCP). Se um IP mudar, atualize onde ele é usado:

| IP que mudou | Onde atualizar |
|---|---|
| `<IP-ARENA>` | `ARENA_URL` e `MERCURE_HUB_URL` no `.env`; configuração do UWW Timing |
| `<IP-PLACAR>` | `TIMING_ADDRS` no `.env` |
| `<IP-CBWLIVE>` | Webhook no Arena; URLs no OBS e no vMix |

Depois de mudar o `.env`, reinicie o cbw-live.

Teste no navegador do Mac:

- `http://<IP-ARENA>:8080` precisa abrir o Arena.
- `http://<IP-PLACAR>:9696/` precisa abrir a tela "UWW TV Scoreboard" (com o UWW Timing aberto naquele PC). Essa tela é do UWW Timing, não do Arena.

Se não abrir, confira se todos estão na mesma rede. Redes de convidados e alguns roteadores bloqueiam a comunicação entre aparelhos ("isolamento de clientes"). No PC do Arena, o firewall precisa liberar a porta 8080.

## 2. Pegar as credenciais no Arena de produção

Entre em `http://<IP-ARENA>:8080` como administrador.

1. **Settings → Users → Add a new user:** usuário `cbwlive`, papel **SCOREBOARD**. Depois clique em **(Re)generate API key** e copie a **API Key**.
2. **Settings → Apps → Add a new app:** nome `CBW Live`, *Redirect uris* `http://localhost:8080`, *Allowed grant types* `https://arena.uww.io/grants/api_key`. Copie o **App ID** e o **Secret**.

Se o usuário e o app já existirem, use os que estão lá. Não use o app **Scoreboard**, que é do UWW Timing.

## 3. Pegar a chave do Mercure no PC do Arena

No PC do Arena, abra o terminal **na pasta do `docker-compose.yaml` do Arena** e rode:

```
docker compose exec -T caddy printenv MERCURE_PUBLISHER_JWT_KEY
```

Copie o resultado. É uma senha: não envie por grupo nem por print.

## 4. Gerar o novo `.env` no Mac

Guarde o `.env` atual (o dos testes locais):

```sh
cd /Users/wellyngson.guedes/StudioProjects/cbw-live
cp .env .env.local-backup
```

O arquivo `.env.local-backup` contém senhas. Ele já está ignorado pelo git neste Mac.

Pare o cbw-live antigo (`Ctrl+C` no terminal onde ele roda) e rode:

```sh
./bin/cbwlive setup -arena-dir ""
```

**Não esqueça o `-arena-dir ""`.** Sem ele, o assistente lê a chave do Mercure do Arena instalado neste Mac, e não a do Arena de produção.

Responda assim:

| Pergunta | Resposta |
|---|---|
| `.env já existe. Sobrescrever?` | `s` |
| `Arena URL` | `http://<IP-ARENA>:8080` |
| `App ID` | do passo 2 |
| `App Secret` | do passo 2 (não aparece ao digitar) |
| `API Key do usuário de placar` | do passo 2 (não aparece ao digitar) |
| `ID do evento` | deixe **vazio**, para a URL por área acompanhar todos os eventos |
| `IPs dos PCs do UWW Timing` | o `<IP-PLACAR>` de cada mesa, separados por vírgula (**não** é o IP do Arena) |
| `MERCURE_PUBLISHER_JWT_KEY` | do passo 3 (não aparece ao digitar) |

No `.env`, os placares ficam assim (IPs de exemplo, sem precisar informar a porta nem o tapete):

```
TIMING_ADDRS=192.168.0.11,192.168.0.12,192.168.0.13
```

Para mudar só um valor depois (um IP, por exemplo), edite o `.env` e reinicie o cbw-live.

## 5. Rodar

```sh
cd /Users/wellyngson.guedes/StudioProjects/cbw-live
caffeinate -dims ./bin/cbwlive
```

O `caffeinate` impede o Mac de dormir enquanto o cbw-live roda. Deixe o Mac na tomada, com a tampa aberta e o terminal aberto. Se o macOS perguntar se aceita conexões de entrada, permita.

No log, espere:

- `cbwlive no ar`
- `tapete atualizado` para os tapetes
- `timing: conectado` para cada `<IP-PLACAR>`

Abra `http://localhost:8095`: os eventos e tapetes de produção precisam aparecer.

## 6. Configurar o webhook no Arena

O comando `setup` gerou um token novo. Veja com:

```sh
grep WEBHOOK_TOKEN= .env
```

O cadastro pode ser feito com o cbw-live parado, mas ele só recebe os avisos rodando. Para conferir, altere algo numa luta no Arena e procure `webhook recebido` no log.

No Arena, em **Settings → Webhooks → Add a new Webhook**:

- **Url:** `http://<IP-CBWLIVE>:8095/webhook/arena` (o IP deste Mac; veja a explicação no início do guia)
- **Token:** o valor do `WEBHOOK_TOKEN`
- **Status:** Enabled
- **Eventos (insert/update/delete):** Fight, FightMat, Fighter, RefereeChallenge, Round, RoundCaution, RoundTechnicalPoint, SportEventMat

## 7. UWW Timing

No Timing, o Arena deve ser configurado com `<IP-ARENA>` e as credenciais do app e usuário **Scoreboard** (não as do cbw-live). O nome do tapete no Arena é o que vai na URL (`A`, `B`…).

## 8. OBS e vMix

Uma URL por área, fixa o dia todo, mesmo trocando de evento:

```
http://<IP-CBWLIVE>:8095/overlay.html?mat=A
http://<IP-CBWLIVE>:8095/control.html?mat=A
```

Se o OBS roda neste Mac, pode usar `localhost` no lugar de `<IP-CBWLIVE>`.

- Fonte de navegador em 1920×1080.
- As cenas da coleção `CBW 10 areas (teste)` apontam para o simulador (porta `8195`). Troque a URL para a porta `8095` ou use outra coleção.
- Um mesmo navegador ou OBS aguenta no máximo **6** conexões ao vivo com o mesmo endereço. Se precisar de mais de 6 overlays numa máquina, marque "Desligar fonte quando não visível" em cada fonte.

## 9. Checklist antes de começar a competição

- [ ] `http://<IP-CBWLIVE>:8095` abre em outro computador da rede.
- [ ] Todos os tapetes aparecem na lista, com o Timing conectado.
- [ ] Carregar uma luta no Timing atualiza o overlay da área e mostra a apresentação.
- [ ] Iniciar o cronômetro, marcar ponto e pausar refletem no overlay.
- [ ] Challenge, passividade e vitória aparecem.
- [ ] Trocar uma área para outro evento atualiza o overlay sem mudar a URL.
- [ ] Bandeiras de estados e países aparecem.

## Se algo falhar

| Sintoma | O que fazer |
|---|---|
| `invalid_client` ou `invalid_grant` no log | App ID, Secret ou API Key errados (passo 2) |
| `mercure: falha ao assinar` ou `falha ao publicar` | Chave do Mercure errada (passo 3) ou `MERCURE_HUB_URL` com IP errado |
| `sync: falha ao listar eventos` | Mac não alcança o Arena: teste `http://<IP-ARENA>:8080` |
| `não consegui abrir :8095` | O cbw-live antigo ainda está rodando |
| Placar (Timing) não conecta | IP errado em `TIMING_ADDRS` ou rede diferente: teste `http://<IP-PLACAR>:9696/` |
| Área mostra o evento errado | Carregue a luta no Timing daquela área. Em emergência, acrescente `&event=<id>` na URL |
| Overlay não muda de visual após atualizar | Atualize o cache da fonte no OBS |

## Voltar para o Arena local depois

```sh
cp .env.local-backup .env
```

## Devolver o UWW Timing ao estado anterior

**Não há um procedimento conhecido de "configuração de fábrica" do UWW Timing.** Não está documentado neste projeto e não encontrei documentação oficial. O caminho seguro é anotar como cada PC está **antes** de mexer e depois restaurar.

O cbw-live não altera nada no Timing: ele apenas lê a porta 9696. Para usar o cbw-live, não é preciso mudar o Timing. Só há o que desfazer se alguém mudar o endereço ou as credenciais do Arena, ou editar o `appsettings.json`.

### Antes de mexer (em cada PC de mesa)

1. Tire foto das telas de configuração do Timing: endereço do Arena, credenciais, evento e tapete. Fotos com senhas não devem ser compartilhadas.
2. Feche o UWW Timing.
3. Abra o PowerShell e copie o arquivo de configuração para a Área de Trabalho:

```powershell
$destino = "$([Environment]::GetFolderPath('Desktop'))\appsettings.original.json"
if (Test-Path $destino) { "Backup ja existe: $destino" } else { Copy-Item "C:\Program Files\UWWtiming\appsettings.json" $destino }
```

### Para restaurar

1. Feche o UWW Timing.
2. Abra o PowerShell **como Administrador** e rode:

```powershell
Copy-Item "$([Environment]::GetFolderPath('Desktop'))\appsettings.original.json" "C:\Program Files\UWWtiming\appsettings.json" -Force
```

Se o Windows pediu outra conta para abrir o PowerShell como Administrador, a "Área de Trabalho" será a dessa conta. Nesse caso, informe o caminho completo do backup.

3. Abra o Timing e confira, pelas fotos, o endereço do Arena e as credenciais. Não sei se essas configurações ficam todas no `appsettings.json`; o que for diferente, ajuste pela tela do Timing.

### Se não houver backup

Não apague arquivos nem desinstale o Timing no dia da competição. Não sei se reinstalar apaga as configurações. Peça o procedimento a quem instalou o Timing ou ao suporte da UWW.
