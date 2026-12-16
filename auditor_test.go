package main

import (
	"os"
	"strings"
	"testing"
)

func temRegra(r Relatorio, regra string) bool {
	for _, a := range r.Achados {
		if a.Regra == regra {
			return true
		}
	}
	return false
}

func TestParseCPUeMem(t *testing.T) {
	if v, ok := ParseCPU("500m"); !ok || v != 0.5 {
		t.Fatal(v, ok)
	}
	if v, ok := ParseCPU("2"); !ok || v != 2 {
		t.Fatal(v, ok)
	}
	if v, ok := ParseMem("512Mi"); !ok || v != 0.5 {
		t.Fatal(v, ok)
	}
	if v, ok := ParseMem("4Gi"); !ok || v != 4 {
		t.Fatal(v, ok)
	}
	if _, ok := ParseCPU(""); ok {
		t.Fatal("vazio deveria falhar")
	}
}

func TestImagemSemTag(t *testing.T) {
	for img, esperado := range map[string]bool{
		"app": true, "app:latest": true, "reg:5000/app": true,
		"app:1.2.3": false, "app@sha256:abc": false,
	} {
		if imagemSemTag(img) != esperado {
			t.Fatal(img)
		}
	}
}

func TestDemoRegras(t *testing.T) {
	r := RelatorioDemo()
	if r.Recursos != 4 || r.Containers != 3 {
		t.Fatalf("recursos=%d containers=%d", r.Recursos, r.Containers)
	}
	for _, regra := range []string{"privileged", "run-as-root", "host-network", "sem-limits",
		"sem-requests", "imagem-latest", "replicas-1", "sem-namespace", "sem-labels",
		"sem-probes", "loadbalancer-custo", "custo-cpu-alto", "limits-inflado"} {
		if !temRegra(r, regra) {
			t.Fatal("faltou regra", regra)
		}
	}
	if r.PorSeveridade["critica"] != 1 {
		t.Fatal("esperava 1 crítica", r.PorSeveridade)
	}
	if r.Nota >= 45 || r.CustoMes <= 0 {
		t.Fatalf("nota=%d custo=%.2f", r.Nota, r.CustoMes)
	}
	// checkout saudável não gera achados
	for _, w := range r.Workloads {
		if w.Nome == "checkout" && w.Achados != 0 {
			t.Fatal("checkout deveria estar limpo", w)
		}
	}
}

func TestManifestSaudavelNota100(t *testing.T) {
	bom := `{"kind":"Deployment","metadata":{"name":"api","namespace":"prod","labels":{"app":"api"}},
	"spec":{"replicas":2,"template":{"spec":{"containers":[{"name":"api","image":"loja/api:2.0.0",
	"resources":{"requests":{"cpu":"100m","memory":"128Mi"},"limits":{"cpu":"250m","memory":"256Mi"}},
	"securityContext":{"runAsNonRoot":true,"allowPrivilegeEscalation":false},
	"livenessProbe":{},"readinessProbe":{}}]}}}}`
	r, err := Auditar([]byte(bom))
	if err != nil || r.Nota != 100 || len(r.Achados) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestRequestsMaiorLimitsEItems(t *testing.T) {
	in := `{"items":[{"kind":"Pod","metadata":{"name":"p","namespace":"x","labels":{"a":"b"}},
	"spec":{"containers":[{"name":"c","image":"app:1",
	"resources":{"requests":{"cpu":"2","memory":"2Gi"},"limits":{"cpu":"1","memory":"1Gi"}},
	"securityContext":{"runAsNonRoot":true,"allowPrivilegeEscalation":false},
	"livenessProbe":{}}]}}]}`
	r, err := Auditar([]byte(in))
	if err != nil || !temRegra(r, "requests-maior-limits") {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestJSONInvalido(t *testing.T) {
	if _, err := Auditar([]byte("{quebrado")); err == nil {
		t.Fatal("esperava erro")
	}
	if _, err := Auditar([]byte("[]")); err == nil {
		t.Fatal("lista vazia deveria dar erro")
	}
}

func TestExemploIgualDemo(t *testing.T) {
	dados, err := os.ReadFile("exemplo/manifests.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(dados) != ManifestsDemo {
		t.Fatal("exemplo/manifests.json difere da demo")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g1, g2 := GraficoSVG(), GraficoSVG()
	if g1 != g2 || !strings.Contains(g1, "ARA 772") || !strings.Contains(g1, "privileged") {
		t.Fatal("grafico instável ou sem conteúdo")
	}
	dados, err := os.ReadFile("assets/grafico.svg")
	if err == nil && string(dados) != g1 {
		t.Fatal("assets/grafico.svg desatualizado; rode make grafico")
	}
}

func TestResumoTexto(t *testing.T) {
	s := RelatorioDemo().ResumoTexto()
	for _, trecho := range []string{"ARA 772", "nota", "privileged", "R$"} {
		if !strings.Contains(s, trecho) {
			t.Fatal("resumo sem", trecho)
		}
	}
}
