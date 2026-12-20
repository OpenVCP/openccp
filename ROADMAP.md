# Roadmap do OpenCCP — Open Cloud Computing Platform

**Cloud Computing · Multi-Tenancy · IaaS** · [Visão geral](README.md) · [Roadmap da organização](https://github.com/OpenVCP/.github/blob/main/ROADMAP.md)

O OpenCCP é o quarto appliance do ecossistema OpenVCP e o único com cloud e multi-tenancy. Ele não executa diretamente as máquinas virtuais dos clientes: consome as APIs dos demais appliances e gerencia a distribuição, a disponibilidade, a comercialização e o isolamento dos recursos.

Princípios de desenvolvimento:

1. Abrangência completa da OVC no OpenCCP, com namespaces diretamente na raiz da CLI, mantendo o mesmo padrão do OpenVCP.
2. Antes de criar um comando, analisar se a ovc existente já o abrange. Se abranger, não criar novos nem duplicados.
3. Autorização validada no backend. Ocultar um comando na CLI não constitui barreira de segurança.
4. Toda operação autorizada deixa registro auditável: identidade, operação, recurso e resultado.
5. Base OpenVCP OS (Alpine Linux, musl, OpenRC, APK) e OpenVCP Kernel, com `ovc` e VCPUI nativas.

## 1. Marcos de versão

### v0.1.0 — Cloud Foundation

Perfil OpenCCP, API, autenticação, clusters, organizações, PVDCs, VDCs e quotas.

- [ ] Identificação do appliance: `/etc/os-release` com `NAME="OpenCCP"`, `ID=openccp`, `PRETTY_NAME="Open Cloud Computing Platform"`, `ID_LIKE=alpine`.
- [x] Perfil `openccp` na CLI `ovc` com recusa por padrão para perfis e comandos desconhecidos, cobrindo os quatro IDs do ecossistema (openvcp, openccp, openvcp-backup, openvcp-observability). Validado na CLI 24824cf por testes unitários da matriz, reconstrução offline com patch e recusa fora do appliance. O boot dentro de um appliance OpenCCP depende da imagem do produto.
- [ ] API REST com autenticação por tokens com expiração e mTLS entre appliances.
- [ ] `ovc ccp`: init, status, health, version, config, upgrade, maintenance enable/disable e doctor.
- [ ] `ovc provider`, `ovc region` e `ovc zone`: provedores de nuvem, regiões geográficas e zonas de disponibilidade.
- [ ] `ovc cluster`: vincular clusters OpenVCP e descobrir CPU, memória, armazenamento, redes, GPUs e capacidade de alta disponibilidade (add, list, info, status, sync, capacity, maintenance, remove).
- [ ] `ovc org`: organizações e tenants com ciclo de vida completo (create, list, info, update, enable, disable, suspend, resume, usage, delete).
- [ ] `ovc pvdc`: Provider Virtual Datacenter agregando recursos de múltiplos clusters compatíveis, com capacity e usage.
- [ ] `ovc vdc`: VDCs de cliente com create, list, info, update, resize, usage, suspend, resume e delete.
- [ ] `ovc pool` e `ovc quota`: pools de recursos e limites de consumo por tenant.
- [ ] `ovc iam`, `ovc role` e `ovc policy`: identidades, RBAC com escopo de tenant e políticas de infraestrutura.
- [ ] `ovc task`, `ovc ev` e `ovc audit`: tarefas assíncronas com identificadores, eventos e auditoria.
- [ ] `ovc api`: administração da API com versionamento.
- [ ] Isolamento comprovado entre dois tenants em consulta de catálogo.

### v0.2.0 — Cloud Compute

Provisionamento de VMs, agendamento, imagens e políticas de recursos.

- [ ] `ovc mc` com escopo de tenant: criar, iniciar, parar, pausar e retomar máquinas dos clientes com quotas, autorização, agendamento e isolamento (list por `--org` e `--vdc`, create, start, shutdown, snapshot create).
- [ ] Agendador com placement por capacidade real dos clusters cadastrados.
- [ ] `ovc image`: imagens de sistemas por tenant e região.
- [ ] `ovc policy compute` e `ovc policy placement`: políticas de recursos e colocação.
- [ ] `ovc app`: grupos de aplicações.
- [ ] Tarefas assíncronas duráveis com idempotência de provisionamento.

### v0.3.0 — Cloud Networking

Redes isoladas, IPAM, Edge Gateway, firewall e NAT.

- [ ] `ovc net`: redes virtuais por tenant com isolamento comprovado.
- [ ] `ovc ipam`: pools e alocação/liberação de endereços.
- [ ] `ovc edge`: gateways virtuais com status e failover.
- [ ] `ovc fw rule`: regras de firewall por tenant.
- [ ] `ovc nat`: SNAT e DNAT.
- [ ] `ovc st profile`: classes de armazenamento contratáveis pelo cliente.

### v0.4.0 — Cloud Services

Catálogos, backup, observabilidade e políticas de proteção.

- [ ] `ovc catalog`: catálogo de serviços self-service.
- [ ] `ovc bk`: Backup as a Service integrado ao OpenVCP Backup.
- [ ] `ovc obs`: observabilidade por tenant integrada ao OpenVCP Observability.
- [ ] `ovc policy storage`, `ovc policy network` e `ovc policy backup`: políticas de proteção.
- [ ] `ovc st volume`: create, list, resize, attach e detach com quotas.

### v0.5.0 — Cloud Commerce

Metering, planos comerciais e faturamento.

- [ ] `ovc meter`: medição de CPU, memória, armazenamento, rede e GPU, com export.
- [ ] `ovc plan`: planos comerciais fixos e atribuição.
- [ ] `ovc billing`: report, estimate, invoice list/generate e export.
- [ ] Modelos de cobrança: recursos reservados, consumo efetivo, pagamento por uso e planos fixos.

### v1.0.0 — Enterprise Cloud

Alta disponibilidade, federação, DR e validação de segurança e isolamento.

- [ ] `ovc dr`: Disaster Recovery entre regiões.
- [ ] `ovc federation`: federação de appliances.
- [ ] `ovc lb`, `ovc vpn`, `ovc k8s` e `ovc market` conforme demanda.
- [ ] Validação de segurança e isolamento multi-tenant: dois tenants criam e isolam cargas sem sobreposição visível ou de recursos; revogação e esgotamento de quota impedem novas operações sem afetar as existentes; falha de nó não vaza estado nem capacidade.
- [ ] Alta disponibilidade do plano de controle com quorum comprovado.

## 2. Hierarquia de recursos

```text
Cloud Provider             (ovc provider)
 └─ Region                 (ovc region)
     └─ Availability Zone  (ovc zone)
         └─ Provider VDC   (ovc pvdc)
             └─ Virtual Datacenter (ovc vdc)
```

A hierarquia representa o modelo lógico de alocação. Um Provider VDC poderá agregar recursos de múltiplos clusters compatíveis, enquanto cada organização poderá possuir diversos VDCs.

## 3. Contratos de comando

Os comandos abaixo são contratos de desenvolvimento. A disponibilidade depende de implementação, autorização e testes em cada versão.

### 3.1 Administração do appliance

```sh
ovc ccp --help
ovc ccp init
ovc ccp status
ovc ccp health
ovc ccp version
ovc ccp config
ovc ccp upgrade
ovc ccp maintenance enable
ovc ccp maintenance disable
ovc ccp doctor
```

### 3.2 Provedores e regiões

```sh
ovc provider create
ovc provider list
ovc provider info
ovc provider update
ovc provider delete

ovc region create
ovc region list
ovc region info

ovc zone create
ovc zone list
ovc zone info
```

### 3.3 Integração com clusters OpenVCP

```sh
ovc cluster add
ovc cluster list
ovc cluster info
ovc cluster status
ovc cluster sync
ovc cluster capacity
ovc cluster maintenance
ovc cluster remove
```

O OpenCCP deverá descobrir os recursos disponíveis nos clusters cadastrados, incluindo CPU, memória, armazenamento, redes, GPUs e capacidade de alta disponibilidade. Analisar antes se o inventário existente da ovc já abrange estas operações; não duplicar.

### 3.4 Organizações e Multi-Tenancy

```sh
ovc org create
ovc org list
ovc org info
ovc org update
ovc org enable
ovc org disable
ovc org suspend
ovc org resume
ovc org usage
ovc org delete
```

Exemplo:

```sh
ovc org create cliente01 \
  --name "Empresa A" \
  --description "Cliente Cloud Enterprise"
```

### 3.5 Provider Virtual Datacenter

```sh
ovc pvdc create
ovc pvdc list
ovc pvdc info
ovc pvdc capacity
ovc pvdc usage
ovc pvdc update
ovc pvdc delete
```

Exemplo:

```sh
ovc pvdc create production \
  --cluster cluster01 \
  --cluster cluster02 \
  --cpu 512 \
  --memory 2048G \
  --storage 100T
```

### 3.6 Virtual Datacenter

```sh
ovc vdc create
ovc vdc list
ovc vdc info
ovc vdc update
ovc vdc resize
ovc vdc usage
ovc vdc suspend
ovc vdc resume
ovc vdc delete
```

Exemplo:

```sh
ovc vdc create cliente01-prod \
  --org cliente01 \
  --pvdc production \
  --cpu 32 \
  --memory 128G \
  --storage 2T
```

### 3.7 Máquinas virtuais e contêineres

```sh
ovc mc list --org cliente01
ovc mc list --vdc cliente01-prod

ovc mc create web01 \
  --org cliente01 \
  --vdc cliente01-prod \
  --image rocky-linux \
  --cpu 4 \
  --memory 8192 \
  --disk 100G

ovc mc start web01 --vdc cliente01-prod
ovc mc shutdown web01 --vdc cliente01-prod
ovc mc snapshot create web01 --vdc cliente01-prod
```

No OpenVCP, o comando administra a infraestrutura de virtualização. No OpenCCP, o mesmo comando passa pelo controle de quotas, autorização, agendamento e isolamento do tenant.

### 3.8 Networking e Edge Gateway

```sh
ovc net create
ovc net list
ovc net info
ovc net delete

ovc edge create
ovc edge list
ovc edge info
ovc edge status
ovc edge failover

ovc fw rule create
ovc fw rule list
ovc fw rule delete

ovc nat snat create
ovc nat dnat create
ovc nat list

ovc vpn ipsec create
ovc vpn wireguard create

ovc lb create
ovc lb pool create
ovc lb listener create

ovc ipam pool create
ovc ipam address allocate
ovc ipam address release
```

### 3.9 Armazenamento e políticas

```sh
ovc st profile create
ovc st profile list
ovc st profile info

ovc st volume create
ovc st volume list
ovc st volume resize
ovc st volume attach
ovc st volume detach

ovc policy storage create
ovc policy compute create
ovc policy network create
ovc policy backup create
ovc policy placement create
```

O cliente poderá consumir diferentes classes de armazenamento:

| Storage Profile | Tecnologia possível |
| --- | --- |
| Standard | HDD distribuído |
| Performance | SSD distribuído |
| Premium | NVMe distribuído |
| Archive | Object Storage |
| Replicated | Armazenamento replicado |
| Encrypted | Armazenamento criptografado |

### 3.10 Identidades e permissões

```sh
ovc iam user create
ovc iam user list
ovc iam group create
ovc iam group list
ovc iam token create
ovc iam token revoke
ovc iam ldap configure
ovc iam oidc configure

ovc role create
ovc role list
ovc role assign
ovc role revoke
```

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

### 3.11 Metering e Billing

```sh
ovc meter usage
ovc meter cpu
ovc meter memory
ovc meter storage
ovc meter network
ovc meter gpu
ovc meter export

ovc plan create
ovc plan list
ovc plan assign

ovc billing report
ovc billing estimate
ovc billing invoice list
ovc billing invoice generate
ovc billing export
```

O OpenCCP deverá suportar modelos comerciais baseados em recursos reservados, consumo efetivo, pagamento por uso e planos fixos.

## 4. Definição estratégica

| Produto | Responsabilidade |
| --- | --- |
| OpenVCP | Virtualization Platform |
| OpenCCP | Cloud Computing Platform |
| OpenVCP Backup | Data Protection Platform |
| OpenVCP Observability | Observability Platform |
| OVC | Unified Management CLI |

Os marcos indicam ordem de entrega. Uma caixa marcada registra apenas o cenário testado.