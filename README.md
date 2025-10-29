# fctech-stress-test

Aplicação CLI em Go para realizar testes de carga simples em um endpoint HTTP.

Descrição
---------

Esta pequena ferramenta envia um número total de requests HTTP para uma URL informada
utilizando um nível de concorrência configurável. Ao final, imprime um relatório com:

- Tempo total gasto na execução
- Quantidade total de requests realizados
- Quantidade de requests com status HTTP 200
- Distribuição de outros códigos de status (404, 500, etc.)
- Erros de rede são reportados como `error` (internamente mapeados para código 0)

Flags / Parâmetros (CLI)
-----------------------

- `--url` (string) — URL do serviço a ser testado. Ex: `https://example.com`
- `--requests` (int) — Número total de requests a executar. Ex: `1000`
- `--concurrency` (int) — Número de chamadas concorrentes/threads. Ex: `10`

Como buildar e executar (PowerShell)
-----------------------------------

1) Build local (Windows / PowerShell):

```powershell
cd /d D:\Workspace\FCTECH\fctech-stress-test
go build -o stresstest ./cmd/cli
.
./stresstest --url=https://example.com --requests=100 --concurrency=10
```

Se quiser gerar um binário Windows explicitamente:

```powershell
$env:GOOS='windows'; go build -o stresstest.exe ./cmd/cli
.\stresstest.exe --url=https://example.com --requests=100 --concurrency=10
```

Como usar com Docker
--------------------

O projeto já contém um `Dockerfile` multi-stage. Para construir e executar a imagem:

```powershell
# build da imagem (no diretório do projeto)
docker build -t fctech-stresstest:latest .

Sistema CLI em Go para realizar testes de carga em um serviço web. O usuário deverá fornecer a URL do serviço, o número total de requests e a quantidade de chamadas simultâneas.
docker run --rm fctech-stresstest:latest --url=https://example.com --requests=1000 --concurrency=10
```

Exemplo de saída esperada
-------------------------

Ao fim da execução o CLI imprime algo como:

```
--- Relatório de Load Test ---
Tempo total: 2.345s
Total de requests realizados: 100
Status 0 (error): 0
Status 200: 95
Status 301: 5
```

Notas e dicas
-------------

- O `Dockerfile` copia apenas `go.mod` inicialmente para acelerar cache; se quiser, rode `go mod tidy` e commit um `go.sum` para melhorar o cache de dependências no build.
- Cada request tem timeout (configurado no cliente). Erros de rede e timeouts são contabilizados como `error`.
- A versão atual do relatório é intencionalmente simples (contagem por status). Se desejar, posso adicionar:
    - métricas de latência (min/avg/p50/p90/p99),
    - contagem por host/path,
    - suporte a métodos POST/headers/payload,
    - testes unitários para a lógica de distribuição de requests.

Próximos passos sugeridos (opcionais)
-----------------------------------

1. Adicionar coleta de latências por request e calcular percentis.
2. Implementar testes unitários (mock do client HTTP) para validar contagens.
3. Adicionar `golangci-lint` e um workflow CI para build/test/lint.

Contribuições e uso
-------------------

Sinta-se livre para abrir issues ou PRs com melhorias. Este projeto é intencionalmente simples
para servir como ponto de partida para testes de carga menores.

