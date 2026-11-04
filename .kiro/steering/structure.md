# Estructura del proyecto y convenciones

## Árbol

```
pulumi-aws-vpc/
├── README.md
├── go.mod / go.sum
├── examples/
│   └── simple/
│       ├── main.go            # package main, pulumi.Run, consume vpc.NewVpc
│       ├── Pulumi.yaml
│       └── Pulumi.local.yaml
└── vpc/                       # biblioteca pública (package vpc)
    ├── vpc.go                 # entrada: NewVpc, VpcArgs, Vpc
    ├── vpccore.go
    ├── subnet.go
    ├── nacl.go
    ├── natgw.go
    ├── routetable.go
    ├── securitygroup.go
    ├── vpcendpoint.go
    ├── tgwattach.go
    ├── labels.go
    ├── tagging.go
    └── util.go
```

## Convenciones de código

- Todo el código de la biblioteca va en `package vpc`. El consumo es por import del
  paquete, no por binario.
- Cada subrecurso tiene su propio archivo con un trío: struct de args (`xxxArgs`),
  struct de resultado (`xxx`) y constructor (`newXxx` / `NewXxx`). Mantener ese
  patrón al agregar recursos nuevos.
- Los constructores reciben `buildCtx` como primer parámetro y un `resName` lógico;
  derivan nombres visibles (tag `Name`) desde `Labels`, y usan `resName` para el
  nombre lógico del recurso Pulumi.
- Nombres lógicos de recurso Pulumi: siempre `name + "-" + sufijo` (con guion).
  Cambiar un nombre lógico en un stack ya desplegado fuerza reemplazo del recurso,
  así que tratarlos como estables.
- Errores: envolver y retornar `(..., error)`; nunca `panic`. Los accesos a slices
  por índice van guardados (`if i < len(...)`).
- Defaults no triviales se exponen como punteros y se resuelven con `boolOr`/`intOr`.

## Reglas específicas a vigilar (lecciones de bugs reales)

- **Condiciones de guardia**: en constructores con flag `enable`, el early-return
  debe ser `if !enable { return vacío }`. Un `if enable { return vacío }` invierte
  la semántica y deja el recurso sin crear (pasó con el security group).
- **Tags `pulumi:"..."` únicos**: cada campo de output de `Vpc` debe tener un tag
  distinto. Tags duplicados sobrescriben outputs silenciosamente.
- **CIDRs vacíos en reglas**: no inyectar strings `""` en `CidrBlocks`; construir los
  slices condicionalmente (p. ej. el CIDR secundario solo si está habilitado).
- **Campos de `VpcArgs` declarados**: si se agrega un campo público, debe tener
  efecto en algún recurso o quedar documentado; no dejar flags muertos.

## Flujo al modificar la biblioteca

1. Leer el archivo del subrecurso afectado y `vpc.go` (orquestación).
2. Hacer el cambio respetando el patrón args/struct/constructor.
3. `go build ./... && go vet ./... && gofmt -w .`
4. Revisar a mano la lógica Pulumi (flags, tags, asignación de rutas).
5. Actualizar `README.md` si cambió la API pública o el comportamiento.
