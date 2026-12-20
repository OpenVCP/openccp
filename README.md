# OpenCCP: Open Cloud Computing Platform

**Cloud Computing · Multi-Tenancy · IaaS**

OpenCCP é o appliance de cloud do ecossistema OpenVCP: o plano de controle da nuvem multi-tenant, gerenciando a distribuição, a disponibilidade, a comercialização e o isolamento dos recursos. Ele não executa diretamente as máquinas virtuais dos clientes: consome as APIs dos demais appliances e oferece infraestrutura como serviço com catálogo, quotas, medição e faturamento.

> **Situação: desenvolvimento iniciado.** O contrato v0 da API está congelado em [`api/openapi/v1.yaml`](api/openapi/v1.yaml), o contrato de integração com o OpenVCP está definido em [`docs/integracao-openvcp.md`](docs/integracao-openvcp.md) e o esqueleto do `openccp-manager` (loopback `127.0.0.1:8083`) responde `501 NOT_IMPLEMENTED` explícito em todos os endpoints de tenant até a implementação do v0.1.0. Marcos, contratos de comando e critérios de aceite em [ROADMAP.md](ROADMAP.md).

## Estrutura do repositório

```text
openccp/
├── api/openapi/v1.yaml          # Contrato v0 congelado (auth, clusters, orgs, pvdcs, vdcs, histórico)
├── cmd/openccp-manager/         # Esqueleto do Manager: loopback apenas, 501 explícito, health vivo
├── docs/integracao-openvcp.md   # Contrato de integração com o OpenVCP
├── internal/api/                # Boundary do contrato + testes
└── ROADMAP.md
```

## Posição no ecossistema

| Produto | Responsabilidade |
| --- | --- |
| OpenVCP | Virtualization Platform: computação com QEMU+KVM e LXC |
| **OpenCCP** | **Cloud Computing Platform: cloud multi-tenant e IaaS** |
| OpenVCP Backup | Data Protection Platform |
| OpenVCP Observability | Observability Platform |

**Somente o OpenCCP expõe cloud e multi-tenancy.** OpenVCP, OpenVCP Backup e OpenVCP Observability permanecem sem modelo de tenants e formam as camadas de computação, proteção e telemetria.

Todos os produtos compartilham a mesma base: **OpenVCP OS** (Alpine Linux endurecido, musl, OpenRC, APK) e **OpenVCP Kernel** (Linux LTS personalizado para x86_64). A CLI interna é a **ovc** em todos os appliances e a interface de terminal nativa é a **VCPUI**.

## Como funciona

O OpenCCP cadastra clusters OpenVCP e descobre os recursos disponíveis neles: CPU, memória, armazenamento, redes, GPUs e capacidade de alta disponibilidade. Esses recursos são agregados em Provider VDCs e distribuídos aos VDCs dos tenants com quotas, isolamento e auditoria.

```text
Cloud Provider             (ovc provider)
 └─ Region                 (ovc region)
     └─ Availability Zone  (ovc zone)
         └─ Provider VDC   (ovc pvdc): agrega recursos de múltiplos clusters compatíveis
             └─ Virtual Datacenter (ovc vdc): pertence a uma organização (tenant)
```

A hierarquia representa o modelo lógico de alocação. Uma organização poderá possuir diversos VDCs e um mesmo Provider VDC poderá agregar recursos de múltiplos clusters compatíveis.

No OpenCCP, `ovc mc` e `ovc ct` passam pelo controle de quotas, autorização, agendamento e isolamento do tenant. No OpenVCP, os mesmos comandos administram a infraestrutura de virtualização local.

## Multi-tenancy e isolamento

- **Organizações** com ciclo de vida habilitar, desabilitar, suspender e retomar.
- **VDCs** com quotas de CPU, memória e armazenamento por cliente.
- **RBAC com escopo de tenant.** A autorização é sempre validada no backend: ocultar um comando na CLI não constitui barreira de segurança.
- **Auditoria** de identidade, operação, recurso e resultado em cada ação.
- **Idempotência** nas operações de provisionamento e confirmação explícita nas destrutivas.

| Papel | Abrangência |
| --- | --- |
| SUPER_ADMIN | Administração global |
| PROVIDER_ADMIN | Administração do provedor |
| PROVIDER_OPERATOR | Operação da infraestrutura |
| ORG_ADMIN | Administração da organização |
| VDC_ADMIN | Administração do VDC |
| TENANT_OPERATOR | Operação dos recursos do cliente |
| TENANT_USER | Recursos autorizados |
| BILLING_ADMIN | Administração financeira |
| AUDITOR | Auditoria e leitura |
| READ_ONLY | Consulta autorizada |

## CLI nativa (ovc)

O OpenCCP usa a mesma `ovc` dos demais appliances, com perfil próprio identificado pelo `/etc/os-release` (`ID=openccp`). Perfis desconhecidos são recusados por padrão. Os namespaces ficam diretamente na raiz da CLI, mantendo o padrão do OpenVCP, com abrangência completa da OVC no OpenCCP.

| Namespace | Responsabilidade | Prioridade |
| --- | --- | --- |
| `ovc ccp` | Administração do OpenCCP | P0 |
| `ovc provider` | Provedores de nuvem | P0 |
| `ovc region` | Regiões geográficas | P1 |
| `ovc zone` | Zonas de disponibilidade | P1 |
| `ovc cluster` | Clusters OpenVCP vinculados | P0 |
| `ovc org` | Organizações e tenants | P0 |
| `ovc pvdc` | Provider Virtual Datacenter | P0 |
| `ovc vdc` | Virtual Datacenter do cliente | P0 |
| `ovc pool` | Pools de recursos | P0 |
| `ovc quota` | Limites de consumo | P0 |
| `ovc iam` | Identidades e acessos | P0 |
| `ovc role` | RBAC e permissões | P0 |
| `ovc policy` | Políticas de infraestrutura | P0 |
| `ovc mc` | Máquinas virtuais dos tenants | P0 |
| `ovc ct` | Contêineres dos tenants | P1 |
| `ovc net` | Redes virtuais | P0 |
| `ovc st` | Armazenamento virtual | P0 |
| `ovc edge` | Gateways virtuais | P1 |
| `ovc fw` | Firewall | P1 |
| `ovc nat` | Tradução de endereços | P1 |
| `ovc vpn` | Redes privadas virtuais | P2 |
| `ovc lb` | Load Balancer | P2 |
| `ovc ipam` | Gerenciamento de endereços IP | P1 |
| `ovc catalog` | Catálogo de serviços | P1 |
| `ovc image` | Imagens de sistemas | P1 |
| `ovc app` | Grupos de aplicações | P1 |
| `ovc k8s` | Kubernetes as a Service | P3 |
| `ovc bk` | Backup as a Service | P1 |
| `ovc dr` | Disaster Recovery | P2 |
| `ovc meter` | Medição de consumo | P1 |
| `ovc billing` | Faturamento | P2 |
| `ovc plan` | Planos comerciais | P2 |
| `ovc market` | Marketplace | P3 |
| `ovc obs` | Observabilidade | P1 |
| `ovc federation` | Federação de appliances | P3 |
| `ovc task` | Tarefas assíncronas | P0 |
| `ovc ev` | Eventos | P0 |
| `ovc audit` | Auditoria | P0 |
| `ovc api` | Administração da API | P0 |

Antes de criar um comando, analisar se a ovc existente já o abrange. Se abranger, não criar novos nem duplicados.

## Modelos comerciais

O OpenCCP suporta modelos baseados em recursos reservados, consumo efetivo, pagamento por uso e planos fixos, com medição de CPU, memória, armazenamento, rede e GPU (`ovc meter`), planos (`ovc plan`) e faturamento (`ovc billing`).

## Requisitos obrigatórios da CLI

| Recurso | Implementação |
| --- | --- |
| Linguagem | Go |
| Binário | `/usr/bin/ovc` |
| Dependências de execução | Preferencialmente binário estático |
| Sistema base | Alpine Linux customizado (OpenVCP OS) |
| Init System | OpenRC |
| Comunicação | REST API e socket Unix local, conforme o serviço |
| Segurança entre appliances | TLS/mTLS |
| Autenticação | Tokens com expiração |
| Autorização | RBAC com escopo de tenant |
| Formatos de saída | Table, JSON e YAML |
| Autocomplete | Bash e Zsh |
| Interface TUI | `ovc tui` (VCPUI) |
| Auditoria | Identidade, operação, recurso e resultado |
| Operações destrutivas | Confirmação explícita |
| Simulação | `--dry-run` quando aplicável |
| Automação | Códigos de saída consistentes |
| Tarefas assíncronas | Identificadores de tarefas |
| Idempotência | Operações de provisionamento |
| Compatibilidade | Versionamento de APIs |

## Roadmap de versões

| Versão | Nome | Escopo |
| --- | --- | --- |
| v0.1.0 | Cloud Foundation | Perfil OpenCCP, API, autenticação, clusters, organizações, PVDCs, VDCs e quotas |
| v0.2.0 | Cloud Compute | Provisionamento de VMs, agendamento, imagens e políticas de recursos |
| v0.3.0 | Cloud Networking | Redes isoladas, IPAM, Edge Gateway, firewall e NAT |
| v0.4.0 | Cloud Services | Catálogos, backup, observabilidade e políticas de proteção |
| v0.5.0 | Cloud Commerce | Metering, planos comerciais e faturamento |
| v1.0.0 | Enterprise Cloud | Alta disponibilidade, federação, DR e validação de segurança e isolamento |

Detalhes, contratos de comando e critérios de aceite em [ROADMAP.md](ROADMAP.md).

## Identificação do appliance

```text
NAME="OpenCCP"
ID=openccp
PRETTY_NAME="Open Cloud Computing Platform"
VERSION_ID="0.1.0"
ID_LIKE=alpine
```

| ID do appliance | Perfil OVC |
| --- | --- |
| openvcp | Virtualização |
| openccp | Cloud Computing |
| openvcp-backup | Backup |
| openvcp-observability | Observabilidade |

## Links

- [Organização OpenVCP](https://github.com/OpenVCP) · [Roadmap da organização](https://github.com/OpenVCP/.github/blob/main/ROADMAP.md)
- [Appliance OpenVCP](https://github.com/OpenVCP/openvcp) · [CLI ovc](https://github.com/OpenVCP/ovc)
- [OpenVCP Backup](https://github.com/OpenVCP/openvcp-backup) · [Provedor Terraform](https://github.com/OpenVCP/provider-openvcp)