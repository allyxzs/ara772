# ARA 772 — Kubernetes Auditor

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" align="right" alt="logo ARA 772">

**A torre de controle do seu cluster.** O ARA 772 audita manifests Kubernetes
em JSON e devolve nota de 0 a 100, achados por severidade e custo mensal
estimado — segurança, custo e saúde num radar só, 100% local e privado:
nada sai da sua máquina.

## O que ele audita

- **Segurança:** container `privileged` (crítica), `runAsUser: 0`/root,
  `hostNetwork`, falta de `runAsNonRoot` e de `allowPrivilegeEscalation: false`.
- **Saúde:** sem `limits`/`requests` de CPU e memória, `replicas: 1`
  (ponto único de falha), sem probes de liveness/readiness, imagem
  `:latest` ou sem tag, sem namespace próprio e sem labels.
- **Custo:** requests de CPU altos, `limits` inflado (>4× o request),
  `requests` maior que `limits`, Service `LoadBalancer` dedicado e uma
  estimativa mensal fictícia (R$ 90 por núcleo-mês + R$ 18 por GiB-mês
  sobre os requests, R$ 120 por LoadBalancer) para comparar workloads.

Aceita um objeto, uma lista de manifests ou o formato `{"items": [...]}`
do `kubectl get ... -o json`. Kinds entendidos: Deployment, StatefulSet,
DaemonSet, Job, CronJob, Pod, Service e afins (parser simplificado).

## Demo

Saída real de `./bin/ara772 demo` (manifests fictícios fixos, idênticos a
[`exemplo/manifests.json`](exemplo/manifests.json)):

```text
ARA 772 — Kubernetes Auditor (torre de controle)
nota 7/100 · saúde 7% · emergência no pátio
recursos 4 · containers 3 · custo estimado fictício R$ 732.00/mês
achados 15 (crítica 1 · alta 3 · média 7 · baixa 4)
  ✈ Deployment/checkout ns=producao replicas=3 pior=ok custo=R$ 81.00/mês
  ✈ Deployment/relatorios ns= replicas=1 pior=critica custo=R$ 27.00/mês
  ✈ Deployment/busca ns=producao replicas=2 pior=media custo=R$ 504.00/mês
  ✈ Service/checkout-lb ns=producao replicas=1 pior=media custo=R$ 120.00/mês
  [CRITICA] Deployment/relatorios privileged — container worker roda privileged → remova privileged; conceda só a capability necessária
  [ALTA] Deployment/relatorios host-network — hostNetwork=true expõe a rede do nó → remova hostNetwork ou justifique e isole o nó
  [ALTA] Deployment/relatorios sem-limits — container worker sem limits de cpu/memória completos → defina resources.limits.cpu e .memory
  [ALTA] Deployment/relatorios run-as-root — container worker roda como root (runAsUser=0) → use runAsUser != 0 e runAsNonRoot=true
  [MEDIA] Deployment/relatorios sem-namespace — namespace ausente ou 'default' → defina metadata.namespace próprio (isolamento e quotas)
  [MEDIA] Deployment/relatorios replicas-1 — replicas=1: ponto único de falha → use ao menos 2 réplicas com anti-affinity/PDB
  [MEDIA] Deployment/relatorios imagem-latest — container worker usa imagem "loja/relatorios:latest" sem tag fixa → fixe tag imutável ou digest (ex.: app:1.4.2)
  [MEDIA] Deployment/relatorios sem-requests — container worker sem requests de cpu/memória completos → defina resources.requests para o scheduler e o custo
  [MEDIA] Deployment/relatorios sem-probes — container worker sem liveness/readiness probe → adicione readinessProbe (tráfego) e livenessProbe (reinício)
  [MEDIA] Deployment/busca imagem-latest — container engine usa imagem "loja/busca" sem tag fixa → fixe tag imutável ou digest (ex.: app:1.4.2)
  [MEDIA] Service/checkout-lb loadbalancer-custo — Service LoadBalancer gera custo fixo de LB → prefira Ingress compartilhado quando possível
  [BAIXA] Deployment/relatorios sem-labels — sem labels em metadata → adicione labels app/equipe/ambiente para rastrear custo e dono
  [BAIXA] Deployment/relatorios privilege-escalation — container worker sem allowPrivilegeEscalation=false → defina allowPrivilegeEscalation=false
  [BAIXA] Deployment/busca limits-inflado — container engine: limits cpu 10.00 é >4x o request 2.00 → aproxime limits do uso real para evitar contenção surpresa
  [BAIXA] Deployment/busca custo-cpu-alto — container engine pede 2.0 CPU por réplica → revise sizing; CPU reservada é o maior custo
```

![print da torre de controle](assets/print.png)

![achados por regra](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```sh
./bin/ara772 demo                              # auditoria de exemplo
./bin/ara772 auditar exemplo/manifests.json    # audita um arquivo (exit 2 se nota < 45)
./bin/ara772 auditar --json manifests.json     # relatório em JSON
kubectl get deploy,svc -o json | ./bin/ara772 auditar   # via stdin
./bin/ara772 grafico assets/grafico.svg        # gráfico determinístico
./bin/ara772 serve                             # torre de controle web
```

A interface web — cabine envidraçada, radar circular com varredura e um
blip por workload colorido pela pior severidade, painel de voos e a
“Pista 09” para colar manifests — roda em <http://127.0.0.1:7720>,
somente em localhost.

## API JSON

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara772","porta":7720,...}` |
| `GET /api/demo` | relatório da demo |
| `POST /api/auditar` | corpo `{"manifests": "<json>"}` ou os manifests crus |

## Testes

```sh
make check   # go vet + testes + grafico com diff + demo
```

13 testes cobrem o núcleo (parsers de CPU/memória, regras, nota 100 de um
manifest saudável, JSON inválido), a demo/gráfico determinísticos e o
servidor (health, demo, POST e página).

## Privacidade

Local e privado por desenho: servidor só em `127.0.0.1:7720`, sem rede
externa, sem CDN, sem telemetria e sem dependências. Seus manifests nunca
saem da máquina. O custo é uma estimativa fictícia para comparação, não
uma fatura nem recomendação financeira.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
