# NetPulse

<p>
  <img alt="Go" src="https://img.shields.io/badge/Go-1.22+-00D4FF?style=flat-square&logo=go&logoColor=white" />
  <img alt="Dependencies" src="https://img.shields.io/badge/Dependencies-Zero%20(stdlib)-2DD4BF?style=flat-square" />
  <img alt="License" src="https://img.shields.io/badge/License-MIT-ffffff?style=flat-square" />
</p>

> 🇧🇷 **CLI ultrarrápido em Go puro** para diagnóstico de latência TCP/HTTP, jitter, perda de pacotes e scanner concorrente de portas usando goroutines.  
> 🇺🇸 **Fast zero-dependency Go CLI** for TCP/HTTP latency diagnostics, jitter, packet loss, and concurrent port scanning with goroutines.

## Uso / Usage

```bash
# Compilar / Build
go build -o netpulse .

# Latência TCP + jitter (padrão 1.1.1.1:443)
./netpulse -host 1.1.1.1 -port 443 -count 5

# Latência HTTP/HTTPS
./netpulse -http https://github.com -count 4

# Scanner concorrente de portas
./netpulse -host 127.0.0.1 -scan 22,80,443,3306,8080

# Saída em JSON para scripts/automação
./netpulse -host 1.1.1.1 -port 443 -json
```

## Testes / Tests

```bash
go test -v ./...
```

## Licença / License
MIT — Copyright (c) 2026 Caddinsk.
