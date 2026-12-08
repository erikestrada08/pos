# POS

Punto de venta de escritorio con Go + Wails v2 y Vue 3. Decisiones, comandos y
convenciones del proyecto: ver [CLAUDE.md](CLAUDE.md).

```bash
wails dev     # desarrollo
wails build   # binario en build/bin/pos
go test ./... # pruebas del backend
```

Los datos se guardan en SQLite en `~/.config/pos/pos.db`.
