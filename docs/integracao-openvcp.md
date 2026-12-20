# Contrato de integração OpenCCP ↔ OpenVCP

Congelado antes de expor qualquer recurso de tenant (marco da ordem da
organização). Define como o OpenCCP consome os appliances OpenVCP e o que a
camada de computação precisa entregar para o catálogo IaaS.

## Princípios

1. O OpenCCP não executa diretamente as máquinas virtuais ou contêineres dos
   clientes. Ele consome as APIs do OpenVCP (Manager e Engine por trás do
   Manager) e gerencia distribuição, disponibilidade, comercialização e
   isolamento dos recursos.
2. Somente o OpenCCP possui multi-tenancy. OpenVCP, Backup e Observability
   permanecem sem modelo de tenants: o isolamento de tenant é decidido e
   aplicado no backend do OpenCCP, e a autorização e auditoria de execução
   continuam no OpenVCP.
3. Contratos são versionados (`/api/v1`). Mudança destrutiva exige nova
   versão e janela de migração.
4. Nada é fabricado: capacidade, redes e armazenamento announces apenas o que
   foi observado em heartbeats ou inventários reais; ausência é reportada como
   nula ou `UNVERIFIED`.

## Endpoints consumidos hoje (contrato OpenVCP v1)

| Uso no OpenCCP | Endpoint OpenVCP | Observações |
|---|---|---|
| Autenticação de sessão | `POST /api/v1/auth/login` | JWT de 15 minutos; hoje exige conta ADMIN local |
| Inventário de nós | `GET /api/v1/cluster/nodes` | Estados ONLINE/DEGRADED/OFFLINE/MAINTENANCE e capacidade observada |
| Inventário de hosts | `GET /api/v1/hosts` | Persistido, `live=false`, sem credenciais |
| Discos locais | `GET /api/v1/disks`, `GET /api/v1/disks/{device}` | Discos do sistema exigem proteção antes de qualquer reuso |
| Redes e interfaces | `GET /api/v1/networks`, `/networks/interfaces`, `/networks/routes` | Bridges isoladas; uplinks, DHCP e NAT não existem nativamente ainda |
| Pools de armazenamento | `GET /api/v1/storage-pools`, criação e remoção | Driver dir local, com confirmação e auditoria dupla |

## Pontos de desenho abertos (fechar antes do v0.1.0 expor tenants)

- **Identidade de serviço**: o Manager OpenVCP escuta em loopback e só aceita
  JWT de ADMIN. O OpenCCP precisa de identidade própria (mTLS com URI SPIFFE,
  como o heartbeat de compute, ou conta de serviço com escopo restrito).
  Credencial compartilhada entre appliances está descartada.
- **Transporte privado**: mTLS entre appliances com CA dedicada ao par
  OpenCCP↔OpenVCP; nunca expor a porta gRPC ou o loopback do Manager a
  terceiros.
- **GPUs e alta disponibilidade**: o OpenVCP ainda não inventaria GPUs nem
  capacidade de HA. O modelo de descoberta do OpenCCP degrada para `null` /
  `highAvailability=false` até que a camada de computação anuncie esses
  recursos.
- **Mutação de cargas**: não existe endpoint nativo de criação/início/parada
  de máquinas ou contêineres via Manager. Ver dependência abaixo.

## Dependência da camada de computação

O catálogo IaaS (v0.2.0) exige mutações de cargas com autorização, tarefas
idempotentes e auditoria pelo Manager OpenVCP. Esses endpoints ainda não
existem nativamente: são o marco "Integrar o controle das cargas ao Manager e
à console com autorização, tarefas idempotentes e auditoria" da ordem da
organização. Até lá:

- `ovc mc` e `ovc ct` operam direto no Engine, dentro do appliance OpenVCP;
- o OpenCCP faz somente descoberta e reserva lógica (as reservas duráveis do
  OpenVCP não autorizam execução por si sós);
- nenhum recurso de tenant é exposto antes dessa dependência fechar.

## Isolamento e auditoria

- Quotas, catálogo, autorização e comercialização por tenant são
  responsabilidade do OpenCCP; a execução e sua auditoria local permanecem no
  OpenVCP.
- Toda operação do OpenCCP contra o OpenVCP carrega chave de idempotência
  (reserva) e deixa registro auditável nas duas camadas: identidade,
  operação, recurso e resultado.
- Falha de um nó de computação não pode vazar estado nem capacidade entre
  tenants: a agregação de capacidade por PVDC usa somente heartbeats frescos
  do próprio nó.

## Versionamento

Este contrato e o `api/openapi/v1.yaml` do OpenCCP evoluem juntos com o
`api/openapi/v1.yaml` do OpenVCP. Adições são compatíveis; remoções ou
mudanças de semântica exigem versão nova e registro no roadmap dos dois
repositórios.