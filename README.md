# fctech-stress-test

Aplicação CLI em Go para realizar testes de carga simples em um endpoint HTTP.

Parâmetros via CLI:

- --url: URL do serviço a ser testado.
- --requests: Número total de requests.
- --concurrency: Número de chamadas simultâneas.

Exemplo local:

    go build -o stresstest ./cmd/cli
    ./stresstest --url=http://example.com --requests=100 --concurrency=10

Exemplo Docker:

    docker build -t fctech-stresstest:latest .
    docker run --rm fctech-stresstest:latest --url=http://example.com --requests=1000 --concurrency=10

Observações:

- O relatório contém tempo total, total de requests e distribuição por código de status HTTP.
- Erros de rede são reportados como "error" com código 0 internamente.
# fctech-stress-test
Sistema CLI em Go para realizar testes de carga em um serviço web. O usuário deverá fornecer a URL do serviço, o número total de requests e a quantidade de chamadas simultâneas.
