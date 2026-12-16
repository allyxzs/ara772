package main

// ManifestsDemo é idêntico a exemplo/manifests.json (conferido em teste).
const ManifestsDemo = `[
  {
    "apiVersion": "apps/v1",
    "kind": "Deployment",
    "metadata": {
      "name": "checkout",
      "namespace": "producao",
      "labels": {
        "app": "checkout",
        "equipe": "pagamentos"
      }
    },
    "spec": {
      "replicas": 3,
      "template": {
        "spec": {
          "containers": [
            {
              "name": "api",
              "image": "loja/checkout:1.4.2",
              "resources": {
                "requests": {
                  "cpu": "250m",
                  "memory": "256Mi"
                },
                "limits": {
                  "cpu": "500m",
                  "memory": "512Mi"
                }
              },
              "securityContext": {
                "runAsNonRoot": true,
                "runAsUser": 1000,
                "allowPrivilegeEscalation": false
              },
              "livenessProbe": {
                "httpGet": {
                  "path": "/healthz",
                  "port": 8080
                }
              },
              "readinessProbe": {
                "httpGet": {
                  "path": "/ready",
                  "port": 8080
                }
              }
            }
          ]
        }
      }
    }
  },
  {
    "apiVersion": "apps/v1",
    "kind": "Deployment",
    "metadata": {
      "name": "relatorios"
    },
    "spec": {
      "replicas": 1,
      "template": {
        "spec": {
          "hostNetwork": true,
          "containers": [
            {
              "name": "worker",
              "image": "loja/relatorios:latest",
              "securityContext": {
                "privileged": true,
                "runAsUser": 0
              }
            }
          ]
        }
      }
    }
  },
  {
    "apiVersion": "apps/v1",
    "kind": "Deployment",
    "metadata": {
      "name": "busca",
      "namespace": "producao",
      "labels": {
        "app": "busca"
      }
    },
    "spec": {
      "replicas": 2,
      "template": {
        "spec": {
          "containers": [
            {
              "name": "engine",
              "image": "loja/busca",
              "resources": {
                "requests": {
                  "cpu": "2",
                  "memory": "4Gi"
                },
                "limits": {
                  "cpu": "10",
                  "memory": "16Gi"
                }
              },
              "securityContext": {
                "runAsNonRoot": true,
                "allowPrivilegeEscalation": false
              },
              "readinessProbe": {
                "httpGet": {
                  "path": "/ready",
                  "port": 9200
                }
              }
            }
          ]
        }
      }
    }
  },
  {
    "apiVersion": "v1",
    "kind": "Service",
    "metadata": {
      "name": "checkout-lb",
      "namespace": "producao",
      "labels": {
        "app": "checkout"
      }
    },
    "spec": {
      "type": "LoadBalancer",
      "ports": [
        {
          "port": 443
        }
      ]
    }
  }
]
`

func RelatorioDemo() Relatorio {
	rel, err := Auditar([]byte(ManifestsDemo))
	if err != nil {
		panic(err)
	}
	return rel
}
