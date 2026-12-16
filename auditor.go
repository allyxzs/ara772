package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Achado é um problema encontrado num manifest.
type Achado struct {
	Recurso    string `json:"recurso"`
	Regra      string `json:"regra"`
	Severidade string `json:"severidade"` // critica | alta | media | baixa
	Detalhe    string `json:"detalhe"`
	Correcao   string `json:"correcao"`
}

// Workload resume um recurso auditado (para o radar da UI).
type Workload struct {
	Nome      string  `json:"nome"`
	Kind      string  `json:"kind"`
	Namespace string  `json:"namespace"`
	Replicas  int     `json:"replicas"`
	Pior      string  `json:"pior_severidade"` // ok | baixa | media | alta | critica
	Achados   int     `json:"achados"`
	CustoMes  float64 `json:"custo_mes_estimado"`
}

// Relatorio é o resultado completo da auditoria.
type Relatorio struct {
	Nota          int            `json:"nota"`
	Veredito      string         `json:"veredito"`
	Saude         int            `json:"saude_pct"`
	Recursos      int            `json:"recursos"`
	Containers    int            `json:"containers"`
	CustoMes      float64        `json:"custo_mes_estimado"`
	PorSeveridade map[string]int `json:"por_severidade"`
	Workloads     []Workload     `json:"workloads"`
	Achados       []Achado       `json:"achados"`
}

var desconto = map[string]int{"critica": 20, "alta": 10, "media": 5, "baixa": 2}
var ordemSev = map[string]int{"ok": 0, "baixa": 1, "media": 2, "alta": 3, "critica": 4}

// ParseCPU converte "500m", "2", "1.5" em núcleos.
func ParseCPU(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	if strings.HasSuffix(s, "m") {
		v, err := strconv.ParseFloat(strings.TrimSuffix(s, "m"), 64)
		return v / 1000, err == nil
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

// ParseMem converte "512Mi", "1Gi", "1024Ki", "2G", "500M" em GiB.
func ParseMem(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	mult := map[string]float64{"Ki": 1.0 / 1048576, "Mi": 1.0 / 1024, "Gi": 1, "Ti": 1024,
		"K": 1000.0 / 1073741824, "M": 1e6 / 1073741824, "G": 1e9 / 1073741824, "T": 1e12 / 1073741824}
	for suf, m := range mult {
		if strings.HasSuffix(s, suf) {
			v, err := strconv.ParseFloat(strings.TrimSuffix(s, suf), 64)
			return v * m, err == nil
		}
	}
	v, err := strconv.ParseFloat(s, 64) // bytes
	return v / 1073741824, err == nil
}

func imagemSemTag(img string) bool {
	if strings.Contains(img, "@") { // digest fixa a imagem
		return false
	}
	ultimo := img[strings.LastIndex(img, "/")+1:]
	i := strings.LastIndex(ultimo, ":")
	if i < 0 {
		return true
	}
	return ultimo[i+1:] == "latest" || ultimo[i+1:] == ""
}

// extrairRecursos aceita objeto único, lista JSON ou {"items":[...]}.
func extrairRecursos(dados []byte) ([]map[string]any, error) {
	var bruto any
	if err := json.Unmarshal(dados, &bruto); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	var lista []any
	switch v := bruto.(type) {
	case []any:
		lista = v
	case map[string]any:
		if items, ok := v["items"].([]any); ok {
			lista = items
		} else {
			lista = []any{v}
		}
	default:
		return nil, fmt.Errorf("esperado objeto ou lista de manifests")
	}
	out := []map[string]any{}
	for _, it := range lista {
		if m, ok := it.(map[string]any); ok {
			out = append(out, m)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("nenhum manifest encontrado")
	}
	return out, nil
}

func mapa(m map[string]any, chave string) map[string]any {
	if v, ok := m[chave].(map[string]any); ok {
		return v
	}
	return nil
}
func texto(m map[string]any, chave string) string {
	if v, ok := m[chave].(string); ok {
		return v
	}
	return ""
}

// podSpec localiza o spec do pod conforme o kind (simplificado).
func podSpec(rec map[string]any) map[string]any {
	kind := texto(rec, "kind")
	spec := mapa(rec, "spec")
	if spec == nil {
		return nil
	}
	switch kind {
	case "Pod":
		return spec
	case "CronJob":
		jt := mapa(spec, "jobTemplate")
		return podSpec(map[string]any{"kind": "Job", "spec": mapa(jt, "spec")})
	default: // Deployment, StatefulSet, DaemonSet, Job, ReplicaSet...
		tmpl := mapa(spec, "template")
		return mapa(tmpl, "spec")
	}
}

func containersDe(ps map[string]any) []map[string]any {
	out := []map[string]any{}
	if ps == nil {
		return out
	}
	for _, chave := range []string{"containers", "initContainers"} {
		if arr, ok := ps[chave].([]any); ok {
			for _, c := range arr {
				if m, ok := c.(map[string]any); ok {
					out = append(out, m)
				}
			}
		}
	}
	return out
}

// Auditar aplica as regras de segurança, custo e saúde aos manifests JSON.
func Auditar(dados []byte) (Relatorio, error) {
	recursos, err := extrairRecursos(dados)
	if err != nil {
		return Relatorio{}, err
	}
	rel := Relatorio{PorSeveridade: map[string]int{}, Workloads: []Workload{}, Achados: []Achado{}}
	nota := 100
	add := func(w *Workload, regra, sev, detalhe, correcao string) {
		rel.Achados = append(rel.Achados, Achado{w.Kind + "/" + w.Nome, regra, sev, detalhe, correcao})
		rel.PorSeveridade[sev]++
		nota -= desconto[sev]
		w.Achados++
		if ordemSev[sev] > ordemSev[w.Pior] {
			w.Pior = sev
		}
	}
	for _, rec := range recursos {
		kind := texto(rec, "kind")
		if kind == "" {
			kind = "Desconhecido"
		}
		meta := mapa(rec, "metadata")
		w := Workload{Nome: texto(meta, "name"), Kind: kind, Namespace: texto(meta, "namespace"), Replicas: 1, Pior: "ok"}
		if w.Nome == "" {
			w.Nome = "(sem nome)"
		}
		spec := mapa(rec, "spec")
		if r, ok := spec["replicas"].(float64); ok {
			w.Replicas = int(r)
		}
		rel.Recursos++
		if w.Namespace == "" || w.Namespace == "default" {
			add(&w, "sem-namespace", "media", "namespace ausente ou 'default'", "defina metadata.namespace próprio (isolamento e quotas)")
		}
		if labels := mapa(meta, "labels"); len(labels) == 0 {
			add(&w, "sem-labels", "baixa", "sem labels em metadata", "adicione labels app/equipe/ambiente para rastrear custo e dono")
		}
		if (kind == "Deployment" || kind == "StatefulSet") && w.Replicas <= 1 {
			add(&w, "replicas-1", "media", fmt.Sprintf("replicas=%d: ponto único de falha", w.Replicas), "use ao menos 2 réplicas com anti-affinity/PDB")
		}
		if kind == "Service" && texto(spec, "type") == "LoadBalancer" {
			add(&w, "loadbalancer-custo", "media", "Service LoadBalancer gera custo fixo de LB", "prefira Ingress compartilhado quando possível")
			w.CustoMes += 120
		}
		ps := podSpec(rec)
		if ps != nil && ps["hostNetwork"] == true {
			add(&w, "host-network", "alta", "hostNetwork=true expõe a rede do nó", "remova hostNetwork ou justifique e isole o nó")
		}
		for _, c := range containersDe(ps) {
			rel.Containers++
			nome := texto(c, "name")
			if nome == "" {
				nome = "(container)"
			}
			img := texto(c, "image")
			if imagemSemTag(img) {
				add(&w, "imagem-latest", "media", fmt.Sprintf("container %s usa imagem %q sem tag fixa", nome, img), "fixe tag imutável ou digest (ex.: app:1.4.2)")
			}
			res := mapa(c, "resources")
			limits, requests := mapa(res, "limits"), mapa(res, "requests")
			limCPU, okLC := ParseCPU(texto(limits, "cpu"))
			limMem, okLM := ParseMem(texto(limits, "memory"))
			reqCPU, okRC := ParseCPU(texto(requests, "cpu"))
			reqMem, okRM := ParseMem(texto(requests, "memory"))
			if !okLC || !okLM {
				add(&w, "sem-limits", "alta", fmt.Sprintf("container %s sem limits de cpu/memória completos", nome), "defina resources.limits.cpu e .memory")
			}
			if !okRC || !okRM {
				add(&w, "sem-requests", "media", fmt.Sprintf("container %s sem requests de cpu/memória completos", nome), "defina resources.requests para o scheduler e o custo")
			}
			if okRC && okLC && reqCPU > limCPU {
				add(&w, "requests-maior-limits", "alta", fmt.Sprintf("container %s: requests cpu %.2f > limits %.2f", nome, reqCPU, limCPU), "requests deve ser <= limits")
			}
			if okRM && okLM && reqMem > limMem {
				add(&w, "requests-maior-limits", "alta", fmt.Sprintf("container %s: requests memória %.2fGi > limits %.2fGi", nome, reqMem, limMem), "requests deve ser <= limits")
			}
			if okRC && okLC && reqCPU > 0 && limCPU > 4*reqCPU {
				add(&w, "limits-inflado", "baixa", fmt.Sprintf("container %s: limits cpu %.2f é >4x o request %.2f", nome, limCPU, reqCPU), "aproxime limits do uso real para evitar contenção surpresa")
			}
			if okRC && reqCPU >= 2 {
				add(&w, "custo-cpu-alto", "baixa", fmt.Sprintf("container %s pede %.1f CPU por réplica", nome, reqCPU), "revise sizing; CPU reservada é o maior custo")
			}
			// Custo fictício: R$ 90/núcleo-mês + R$ 18/GiB-mês sobre requests
			// (sem request, assume 0,25 CPU / 0,25 GiB).
			cpu, mem := reqCPU, reqMem
			if !okRC {
				cpu = 0.25
			}
			if !okRM {
				mem = 0.25
			}
			w.CustoMes += float64(max(w.Replicas, 1)) * (cpu*90 + mem*18)
			sc := mapa(c, "securityContext")
			if sc != nil && sc["privileged"] == true {
				add(&w, "privileged", "critica", fmt.Sprintf("container %s roda privileged", nome), "remova privileged; conceda só a capability necessária")
			}
			if sc != nil {
				if u, ok := sc["runAsUser"].(float64); ok && u == 0 {
					add(&w, "run-as-root", "alta", fmt.Sprintf("container %s roda como root (runAsUser=0)", nome), "use runAsUser != 0 e runAsNonRoot=true")
				} else if sc["runAsNonRoot"] != true {
					add(&w, "sem-run-as-non-root", "media", fmt.Sprintf("container %s sem runAsNonRoot=true", nome), "defina securityContext.runAsNonRoot=true")
				}
				if sc["allowPrivilegeEscalation"] != false {
					add(&w, "privilege-escalation", "baixa", fmt.Sprintf("container %s sem allowPrivilegeEscalation=false", nome), "defina allowPrivilegeEscalation=false")
				}
			} else {
				add(&w, "sem-security-context", "media", fmt.Sprintf("container %s sem securityContext", nome), "defina runAsNonRoot, allowPrivilegeEscalation=false")
			}
			if kind != "Job" && kind != "CronJob" && c["livenessProbe"] == nil && c["readinessProbe"] == nil {
				add(&w, "sem-probes", "media", fmt.Sprintf("container %s sem liveness/readiness probe", nome), "adicione readinessProbe (tráfego) e livenessProbe (reinício)")
			}
		}
		w.CustoMes = math.Round(w.CustoMes*100) / 100
		rel.CustoMes += w.CustoMes
		rel.Workloads = append(rel.Workloads, w)
	}
	if nota < 0 {
		nota = 0
	}
	rel.Nota = nota
	rel.Saude = nota
	rel.CustoMes = math.Round(rel.CustoMes*100) / 100
	sort.SliceStable(rel.Achados, func(i, j int) bool {
		return ordemSev[rel.Achados[i].Severidade] > ordemSev[rel.Achados[j].Severidade]
	})
	switch {
	case nota >= 90:
		rel.Veredito = "pista liberada"
	case nota >= 70:
		rel.Veredito = "decolagem com ressalvas"
	case nota >= 45:
		rel.Veredito = "segurar na pista e corrigir"
	default:
		rel.Veredito = "emergência no pátio"
	}
	return rel, nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ResumoTexto formata o relatório para o terminal.
func (r Relatorio) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 772 — Kubernetes Auditor (torre de controle)\n")
	fmt.Fprintf(&b, "nota %d/100 · saúde %d%% · %s\n", r.Nota, r.Saude, r.Veredito)
	fmt.Fprintf(&b, "recursos %d · containers %d · custo estimado fictício R$ %.2f/mês\n", r.Recursos, r.Containers, r.CustoMes)
	fmt.Fprintf(&b, "achados %d (crítica %d · alta %d · média %d · baixa %d)\n",
		len(r.Achados), r.PorSeveridade["critica"], r.PorSeveridade["alta"], r.PorSeveridade["media"], r.PorSeveridade["baixa"])
	for _, w := range r.Workloads {
		fmt.Fprintf(&b, "  ✈ %s/%s ns=%s replicas=%d pior=%s custo=R$ %.2f/mês\n",
			w.Kind, w.Nome, w.Namespace, w.Replicas, w.Pior, w.CustoMes)
	}
	for _, a := range r.Achados {
		fmt.Fprintf(&b, "  [%s] %s %s — %s → %s\n", strings.ToUpper(a.Severidade), a.Recurso, a.Regra, a.Detalhe, a.Correcao)
	}
	return b.String()
}
