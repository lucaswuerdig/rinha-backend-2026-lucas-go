# rinha-backend-2026-lucas-go

Solução em Go para a [Rinha de Backend 2026](https://github.com/zanfranceschi/rinha-de-backend-2026) — detecção de fraude por busca vetorial.

## O desafio em uma frase

Para cada transação, transformar o payload em um vetor de 14 dimensões, achar os **5 vizinhos mais próximos** num dataset de **3 milhões** de vetores rotulados (`fraud`/`legit`) e responder `approved = (#fraudes_entre_os_5 / 5) < 0.6`.

A pontuação combina **latência p99** (1 ms = +3000, satura) e **qualidade de detecção**, sob orçamento de **1 CPU + 350 MB** distribuídos entre LB + 2 réplicas da API.

Detalhes: [docs do desafio](https://github.com/zanfranceschi/rinha-de-backend-2026/blob/main/docs/br/README.md).

## Status

- [x] Pré-processamento `references.json[.gz]` → blob binário packed
- [x] Loader `mmap` com zero-copy (`unsafe.Slice`)
- [x] Comando de validação do blob
- [ ] Hot path 5-NN (brute force)
- [ ] Endpoints `POST /fraud-score` e `GET /ready`
- [ ] `docker-compose.yml` (LB + 2 réplicas, 1 CPU / 350 MB)
- [ ] Otimizações: pruning (IVF), quantização, SIMD

## Layout

```
cmd/api/           API HTTP (em construção)
cmd/preprocess/    JSON → blob binário
cmd/refstat/       smoke-test do loader
internal/refblob/  loader mmap + spec do formato
data/              dataset de entrada e blobs gerados (gitignored)
```

## Pré-requisitos

- Go 1.25+
- Linux ou macOS (mmap via `golang.org/x/sys/unix`)
- ~500 MB de disco livre (JSON ~285 MB + blob ~163 MB)
- O arquivo `references.json` (ou `references.json.gz`) do desafio em `data/`

## Como rodar

### 1. Pré-processar o dataset (uma vez)

Coloque `references.json` (ou `references.json.gz`) em `data/` e rode:

```bash
go run ./cmd/preprocess
```

Defaults: lê `data/references.json` e grava `data/references.bin`. Para outros caminhos use `-in` e `-out`. Saída esperada: `3000000 records (33.31% fraud)` em ~4 s, gera `data/references.bin` (~163 MB).

### 2. Validar o loader

```bash
go run ./cmd/refstat -in data/references.bin
```

Abre o blob via mmap, valida o header e imprime contagens + primeiros/últimos vetores. `open` deve ficar abaixo de 1 ms (não há leitura do conteúdo, só `mmap` + validação).

### 3. API

Em construção. Quando estiver pronta, vai expor `POST /fraud-score` e `GET /ready` na porta `9999`, conforme o spec.

## Formato do blob

Little-endian, alinhado pra mmap direto:

```
[0:8]    magic "RINHAREF"
[8:12]   uint32 version
[12:16]  uint32 dim (=14)
[16:24]  uint64 count
[24:32]  reserved
[32 : 32 + count*dim*4]                  vectors  (float32, row-major)
[32 + count*dim*4 : 32 + count*(dim*4+1)] labels  (uint8: 0=legit, 1=fraud)
```

## Decisões de arquitetura (até agora)

- **`mmap` + `MAP_SHARED`**: as 2 réplicas da API mapeiam o mesmo arquivo; o page cache do kernel deduplica as ~160 MB de vetores em RAM física, cabendo no orçamento de 350 MB.
- **`float32` packed row-major**: layout cache-friendly pro brute-force scan que vem a seguir, e amigável a auto-vetorização do compilador.
- **Pré-processamento offline**: startup da API custa só `mmap+validate` (~0,4 ms), sem parse de JSON em runtime.
- **Labels separadas dos vetores**: o hot path itera só sobre os vetores; labels só são lidas pros 5 vencedores, evitando que as páginas das labels disputem cache com as páginas dos vetores.
