# Stack técnico

## Lenguaje y toolchain

- Go 1.26 (module `github.com/x-factor-machine/pulumi-aws-vpc`). Toolchain local verificada: go 1.27.x.
- Pulumi Go SDK: `github.com/pulumi/pulumi/sdk/v3`.
- Pulumi AWS provider: `github.com/pulumi/pulumi-aws/sdk/v6`.

## Comandos

```bash
# Compilar toda la biblioteca y el ejemplo
go build ./...

# Análisis estático
go vet ./...

# Formateo
gofmt -w .

# Resolver/ordenar dependencias
go mod tidy
```

El ejemplo ejecutable vive en `examples/simple` (es un `package main` con
`pulumi.Run`). Para desplegarlo de verdad se necesita Pulumi autenticado y
credenciales + región de AWS configuradas en el stack.

## Verificación esperada antes de dar por terminado un cambio

1. `go build ./...` sin errores.
2. `go vet ./...` limpio.
3. `gofmt` aplicado.

`go build`/`go vet` NO detectan bugs lógicos de Pulumi (condiciones invertidas,
tags `pulumi:"..."` duplicados, rutas mal asignadas). Revisar esos a mano.

## Patrones y abstracciones internas del paquete `vpc/`

- `buildCtx` (shared.go): contexto común que transporta `ctx`, `labels`,
  `baseTags`, `tagger` y el `parent` ResourceOption. Usar `b.opts(...)` para
  propagar el parent a cada recurso y `b.tags(...)` para fusionar tags.
- `Tagger` (tagging.go): función `func(pulumi.StringMap) pulumi.StringMap` para
  transformar tags. `mergeTags` la aplica a la base y luego superpone los extras.
  El tagger se aplica una sola vez al construir la base de tags de un grupo;
  evitar re-aplicarlo sobre una base ya tagueada.
- Helpers de defaults en vpc.go: `boolOr`, `intOr`, `naclOr`. Los campos
  opcionales con default no trivial se modelan como punteros (`*bool`, `*int`).
- Los outputs de arrays se agregan con `pulumi.StringArray{...}.ToStringArrayOutput()`;
  `concatStringArrays` une dos `StringArrayOutput` vía `pulumi.All(...).ApplyT`.
- `sanitize` (util.go) normaliza CIDRs para usarlos como sufijos de nombres de
  recurso Pulumi (reemplaza `/ . : espacio` por `-`).

## Organización de archivos (paquete vpc/)

| Archivo            | Responsabilidad                                         |
|--------------------|---------------------------------------------------------|
| `vpc.go`           | Orquestación, `VpcArgs`, `Vpc`, validación, helpers.    |
| `vpccore.go`       | VPC, IGW, DHCP, CIDR secundario, Flow Logs, Resolver.   |
| `subnet.go`        | Subredes y DB subnet group.                             |
| `nacl.go`          | Network ACLs y reglas.                                  |
| `natgw.go`         | NAT Gateways + EIPs.                                     |
| `routetable.go`    | Tablas de rutas, rutas y asociaciones.                  |
| `securitygroup.go` | Security groups y reglas.                               |
| `vpcendpoint.go`   | Endpoints VPC Gateway e Interface.                      |
| `tgwattach.go`     | Attachments de Transit Gateway y rutas al TGW.          |
| `labels.go`        | `Labels`, validación de region/env, naming helpers.     |
| `tagging.go`       | `Tagger` y `mergeTags`.                                 |
| `util.go`          | Utilidades (`sanitize`).                                |
