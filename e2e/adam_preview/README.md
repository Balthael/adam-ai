# Pruebas del ejecutable Adam-AI

La suite Linux de U1 y las pruebas PTY de U2 se ejecutan juntas en
[`cmd/adam-ai/e2e`](../../cmd/adam-ai/e2e). Desde la raíz:

```sh
go -C cmd/adam-ai test -count=1 ./...
```

Se necesitan Go 1.26+, `strace`, un PTY Linux y las dependencias del módulo
disponibles localmente. La compilación que se traza no descarga dependencias.
La suite pertenece al módulo de Adam para que `go test ./...` del configurador
clásico conserve su contrato Go 1.25.10 sin omitir pruebas condicionalmente.
