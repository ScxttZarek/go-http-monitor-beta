# Go HTTP Monitor — Beta

![Status](https://img.shields.io/badge/status-BETA-orange) ![Versão](https://img.shields.io/badge/vers%C3%A3o-0.1.0--beta.1-blue)

> **EM DESENVOLVIMENTO.** Projeto experimental de portfólio. Ainda sujeito a bugs e mudanças; não recomendado para uso crítico.

Verifica uma URL HTTP/HTTPS por execução, imprime o status e o tempo até os cabeçalhos da resposta. Timeout de cinco segundos, não segue redirecionamentos, não armazena dados. Códigos fora de 2xx retornam erro de saída.

## Requisitos

Go 1.22 ou superior.

## Como executar

```bash
go run . https://example.com
```

## Testes

```bash
go test ./...
```

## Próximos passos

Histórico local e verificações periódicas opcionais.

---
Desenvolvimento: ScxttZarek · v0.1.0-beta.1
