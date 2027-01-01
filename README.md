# finanzas-ar

Backend en **Go** (centavos exactos `int64`) para finanzas personales en Argentina:
- Registro de gastos en **ARS/USD**, categorías y **cuotas**.
- Resumen mensual por categoría y proyección de cuotas futuras.
- Exportación **CSV**.
- Pensado para sumar frontend React/TS + Android offline-first como [health-hub](../health-hub) y [gym-tracker](../gym-tracker).

## Uso

```bash
go run ./cmd/server -addr :8080
go test -race ./...
```
