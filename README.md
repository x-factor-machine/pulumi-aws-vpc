# pulumi-aws-vpc

> Componente reutilizable de [Pulumi](https://www.pulumi.com/) escrito en Go que
> encapsula la topología de red completa de una VPC de AWS —subredes multi-tier,
> ruteo, NAT, Transit Gateway, endpoints y observabilidad— detrás de una única
> llamada: `vpc.NewVpc(ctx, name, args)`.

Este proyecto es parte de mi portfolio. Lo construí para demostrar cómo diseño
infraestructura como código **reutilizable y con opiniones**: una abstracción que
convierte decenas de recursos de bajo nivel de AWS en un contrato pequeño, validado
y difícil de usar mal. Más abajo documento no solo *cómo se usa*, sino *por qué está
diseñado así*.

---

## Tabla de contenidos

- [Qué resuelve](#qué-resuelve)
- [Decisiones de diseño](#decisiones-de-diseño)
- [Arquitectura del componente](#arquitectura-del-componente)
- [Requisitos](#requisitos)
- [Instalación](#instalación)
- [Uso básico](#uso-básico)
- [Opciones principales](#opciones-principales)
- [Outputs](#outputs)
- [Egress centralizado con Transit Gateway](#egress-centralizado-con-transit-gateway)
- [Naming y tagging](#naming-y-tagging)
- [Estructura del paquete](#estructura-del-paquete)
- [Verificación](#verificación)
- [Licencia](#licencia)

---

## Qué resuelve

Levantar una VPC "de verdad" en AWS implica coordinar a mano muchos recursos que
deben encajar entre sí: la VPC, un Internet Gateway, subredes repartidas por zonas de
disponibilidad en varios tiers, NACLs, NAT Gateways con sus Elastic IPs, tablas de
rutas y asociaciones, endpoints, attachments de Transit Gateway y el tooling de
observabilidad. Hacerlo recurso por recurso en cada proyecto es repetitivo y propenso
a errores sutiles de ruteo o de red.

Este componente expone un único recurso lógico, `Vpc`, que crea de forma coherente:

- una VPC con Internet Gateway y, opcionalmente, un CIDR IPv4 secundario;
- tres tiers de subredes —**public**, **private** y **data** (opcional)— con subredes
  secundarias opcionales por tier;
- un tier opcional de subredes dedicadas a **Transit Gateway** (una por AZ) donde se
  realiza el attachment;
- una Network ACL por tier;
- NAT Gateways en modo compartido (single) o uno por zona de disponibilidad,
  escalable a cualquier número de AZs;
- tablas de rutas por tier, incluido egress centralizado vía Transit Gateway;
- endpoints VPC Gateway e Interface, con un security group dedicado para los Interface;
- VPC Flow Logs y Route 53 Resolver query logs (a CloudWatch o S3);
- hasta dos attachments a Transit Gateway con sus rutas; y
- un DB subnet group opcional para RDS.

## Decisiones de diseño

Las decisiones que considero relevantes para entender el proyecto:

- **Una sola superficie pública.** Toda la complejidad vive detrás de `NewVpc` y dos
  structs (`VpcArgs` de entrada, `Vpc` de salida). El consumidor no toca recursos de
  AWS directamente, lo que hace la API pequeña y estable.

- **`ComponentResource` como frontera.** El componente se registra como
  `acme:vpc:Vpc` y todos los recursos hijos cuelgan de él vía un `parent`
  `ResourceOption`. Esto da un árbol de recursos limpio en Pulumi y un único punto de
  agregación de outputs.

- **Validación temprana y explícita.** `Labels` (Owner/Region/Env), `VpcCidr` y el
  mínimo de 3 CIDRs por tier se validan *antes* de crear nada. Los errores se
  retornan, nunca se usa `panic`. Fallar rápido con un mensaje claro es preferible a
  un plan de Pulumi a medio construir.

- **Opiniones con escape hatches.** El componente impone una topología (tiers con
  NACL por tier, NAT single por defecto) pero deja puertas de salida: rutas extra por
  tabla, reglas de NACL/SG personalizadas, NAT por AZ, CIDR secundario, doble
  attachment de TGW, tier data y tier TGW opcionales. Opinado donde ayuda, flexible
  donde hace falta.

- **Ruteo NAT por AZ escalable.** En modo `SingleNatGateway: false` el componente crea
  un NAT Gateway por zona y **una tabla de rutas por subred privada**, cada una
  apuntando al NAT de su propia AZ. Esto escala a 3, 4 o más AZs sin asumir un número
  fijo, y evita que subredes queden sin salida o que se creen NAT Gateways huérfanos.

- **Defaults expresados como punteros.** Los flags con default no trivial se modelan
  como `*bool`/`*int` y se resuelven con helpers (`boolOr`, `intOr`). Así se distingue
  "no especificado" de "false explícito", un matiz importante en IaC.

- **Un patrón uniforme por recurso.** Cada subrecurso sigue el mismo trío
  `xxxArgs` / `xxx` / `newXxx(buildCtx, ...)`. El `buildCtx` transporta el contexto
  común (parent, labels, tags base, tagger), lo que mantiene los constructores
  consistentes y fáciles de extender.

- **Naming y tagging determinista.** Los nombres de recurso se derivan de `Labels`
  con un esquema fijo, y el tagging pasa por un `Tagger` inyectable. Nombres
  predecibles y tags consistentes son lo que hace operable un parque de VPCs.

## Arquitectura del componente

```
                         vpc.NewVpc(ctx, name, args)
                                    │
                    ┌───────────────┴───────────────┐
                    │        ComponentResource        │   acme:vpc:Vpc
                    │        (parent de todo)          │
                    └───────────────┬───────────────┘
                                    │
   ┌──────────┬──────────┬─────────┼─────────┬──────────┬───────────┐
   │          │          │         │         │          │           │
 vpccore    subnet      nacl     natgw    routetable  endpoint   tgwattach
   │          │          │         │         │          │           │
 VPC/IGW   public      NACL      EIP+NGW   RT + rutas  Gateway/    VPC attach
 Flow Logs private     por       (single   por tier    Interface   en tier TGW
 Resolver  data (opc.) tier      o x AZ)   + assoc.    + SG        (o privada)
           tgw (opc.)                                              + rutas TGW
           + sec. CIDR
           DB subnet group
```

El flujo dentro de `NewVpc` (en `vpc/vpc.go`):

1. Valida `args` y resuelve defaults. `PublicCidrs` y `PrivateCidrs` son obligatorios;
   `DataCidrs` y `TgwCidrs` son opcionales (si se definen, mínimo 3 CIDRs).
2. Registra el `ComponentResource` y arma el `buildCtx` (parent + labels + tags).
3. Descubre las AZs disponibles de la región.
4. Crea el *core* (VPC, IGW, CIDR secundario, flow logs, resolver query logs).
5. Tier public: subredes → NACL → tabla de rutas con ruta al IGW.
6. NAT Gateways (single o por AZ) y su ruteo en las tablas privadas.
7. Tier private: subredes → NACL → tabla(s) de rutas (una por AZ en modo per-AZ).
8. Tier data (si `DataCidrs`): subredes → NACL → tabla de rutas → DB subnet group opcional.
9. Tier TGW (si `TgwCidrs`): subredes por AZ → NACL → tabla de rutas por AZ.
10. Endpoints VPC (con SG dedicado para Interface).
11. Attachments de Transit Gateway en el tier TGW (o privadas si no hay tier TGW).
12. Publica los outputs y llama a `RegisterResourceOutputs`.

## Requisitos

- Go 1.26 o superior.
- Una instalación de Pulumi autenticada y configurada.
- Credenciales de AWS y una región configurada para el proveedor de Pulumi AWS.

Las etiquetas `Region` y `Env` se validan. Actualmente se admiten las regiones
`us-east-1`, `us-east-2`, `us-west-1` y `sa-east-1`; los entornos válidos son `all`,
`dev`, `qa`, `prod`, `stg`, `test`, `lab`, `shared` y `sdlc`.

## Instalación

```bash
go get github.com/x-factor-machine/pulumi-aws-vpc/vpc
```

## Uso básico

Los CIDRs de los tiers `PublicCidrs`, `PrivateCidrs` y `DataCidrs` son obligatorios y
cada uno debe incluir, como mínimo, tres subredes.

```go
package main

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/x-factor-machine/pulumi-aws-vpc/vpc"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		v, err := vpc.NewVpc(ctx, "example", &vpc.VpcArgs{
			Labels:  vpc.Labels{Owner: "acme", Region: "us-east-2", Env: "dev"},
			Tags:    map[string]string{"application": "example"},
			VpcCidr: "10.47.192.0/18",

			PublicCidrs:  []string{"10.47.224.0/24", "10.47.225.0/24", "10.47.226.0/24"},
			PrivateCidrs: []string{"10.47.240.0/22", "10.47.244.0/22", "10.47.248.0/22"},
			DataCidrs:    []string{"10.47.252.0/24", "10.47.253.0/24", "10.47.254.0/24"},
		})
		if err != nil {
			return err
		}

		ctx.Export("vpcId", v.VpcID)
		ctx.Export("publicSubnetIds", v.PublicSubnetsIDs)
		ctx.Export("privateSubnetIds", v.PrivateSubnetsIDs)
		ctx.Export("dataSubnetIds", v.DataSubnetsIDs)
		return nil
	})
}
```

Hay un ejemplo completo y ejecutable en [`examples/simple`](examples/simple).

## Opciones principales

| Área | Campos de `VpcArgs` | Notas |
|---|---|---|
| Subredes obligatorias | `PublicCidrs`, `PrivateCidrs` | Obligatorios; mínimo tres CIDRs por tier (uno por AZ). |
| Subredes data (opcional) | `DataCidrs` | Opcional. Si se omite no se crean subredes data, NACL data ni DB subnet group. Si se define, mínimo tres CIDRs. |
| Subredes TGW (opcional) | `TgwCidrs`, `SecundaryTgwCidrs`, `TgwSubnetTags`, `TgwNaclIngress`, `TgwNaclEgress`, `TgwTableRoutes` | Opcional. Tier dedicado al attachment de Transit Gateway, una subred por AZ. Si se define, mínimo tres CIDRs. |
| CIDR secundario | `EnableSecondaryCidr`, `SecondaryCidrBlock`, `SecundaryPublicCidrs`, `SecundaryPrivateCidrs`, `SecundaryDbCidrs`, `SecundaryTgwCidrs` | Las subredes secundarias solo se crean al habilitar el CIDR secundario. Los nombres públicos conservan la grafía `Secundary`. |
| NAT | `CreateNatGateway`, `SingleNatGateway` | Ambos `true` por defecto. Con `SingleNatGateway: false` se crea un NAT por AZ y una tabla de rutas por subred privada apuntando al NAT de su AZ; escala a cualquier número de AZs. |
| Egress centralizado | `EnableCentralizedEgress`, `EnableCentralizedEgressDb`, `TransitGatewayID` | Desactiva el NAT local y enruta `0.0.0.0/0` al Transit Gateway. Con `EnableCentralizedEgressDb` también se enrutan las subredes data al TGW. |
| Transit Gateway | `EnableTransitGatewayAttachment`, `TransitGatewayCidrs`, `TransitGatewayAddRoutes*` | El attachment usa el tier TGW si `TgwCidrs` está definido; si no, cae a las subredes privadas. El egress centralizado no crea el attachment automáticamente. |
| Endpoints | `GatewayVpcEndpoints`, `InterfaceVpcEndpoints` | Los endpoints Interface se instalan en las subredes privadas y crean un security group dedicado. |
| Observabilidad | `EnableFlowLogs`, `LogGroupRetentionDays`, `EnableResolverQueryLogs`, `ResolverQueryLogDestinationType`, `ResolverQueryLogRetentionDays` | La retención por defecto es 30 días. Resolver admite `cloudwatch` (por defecto) o `s3`. |
| Route 53 Profile | `EnableRoute53ProfileAssociation`, `Route53ProfileID` | Asocia un Route 53 Profile a la VPC. Con el flag en `true`, `Route53ProfileID` es obligatorio (se valida antes de crear recursos). |
| RDS | `DbSubnetGroupEnabled` | Crea un DB subnet group a partir de las subredes data (requiere `DataCidrs`). |

## Outputs

| Output | Descripción |
|---|---|
| `VpcID` | ID de la VPC creada. |
| `PublicSubnetsIDs`, `PrivateSubnetsIDs`, `DataSubnetsIDs` | IDs de las subredes primarias por tier (data vacío si no se definió). |
| `TgwSubnetsIDs`, `SecTgwSubnetsIDs` | IDs de las subredes del tier Transit Gateway, si están habilitadas. |
| `SecPublicSubnetsIDs`, `SecPrivateSubnetsIDs`, `SecDataSubnetIDs` | IDs de las subredes del CIDR secundario, si están habilitadas. |
| `AllPrivateSubnets` | IDs de las subredes privadas primarias y secundarias. |
| `DataSubnetGroup` | Nombre del DB subnet group. |
| `GatewayEndpointIDs`, `InterfaceEndpointIDs` | IDs de los endpoints VPC creados. |
| `ResolverQueryLogConfigID`, `ResolverQueryLogConfigArn`, `ResolverQueryLogGroupName` | Datos de los query logs de Route 53 Resolver. |
| `Route53ProfileAssociationID`, `Route53ProfileAssociationArn` | ID y ARN de la asociación del Route 53 Profile, si está habilitada. |

## Egress centralizado con Transit Gateway

Para enviar el tráfico de salida de las subredes privadas a un Transit Gateway,
configure `EnableCentralizedEgress` y el ID del TGW. Si este componente también debe
crear el attachment, active `EnableTransitGatewayAttachment` y proporcione los CIDRs
para los que se crearán rutas.

```go
EnableCentralizedEgress:           true,
TransitGatewayID:                  "tgw-0123456789abcdef0",
EnableTransitGatewayAttachment:    true,
TransitGatewayCidrs:               []string{"10.0.0.0/8", "192.0.2.0/24"},
TransitGatewayAddRoutesAllSubnets: true,
```

> **Nota operativa.** El egress centralizado agrega la ruta `0.0.0.0/0` hacia el TGW,
> pero no crea el attachment por sí solo. Si la VPC aún no está adjunta al TGW, active
> explícitamente `EnableTransitGatewayAttachment`, o la ruta apuntará a un gateway al
> que la VPC no está conectada.

## Naming y tagging

- VPC: `<owner>-<region>-vpc-<env>[-<suffix>]`
- Subredes: `<owner>-<region>-<name>-<azletter>-<env>[-<suffix>]`
- NACL, security groups y attachments de TGW: `<owner>-<region>-<name>-<env>`
- Tablas de rutas: `<owner>-<region>-<name>-<env>`; incluyen la letra de AZ cuando
  corresponden a una sola subred.

El tagging pasa por un `Tagger` inyectable (`func(pulumi.StringMap) pulumi.StringMap`),
lo que permite imponer políticas de etiquetado transversales sin tocar cada recurso.

## Estructura del paquete

| Archivo | Responsabilidad |
|---|---|
| `vpc/vpc.go` | Orquestación del componente y argumentos públicos. |
| `vpc/vpccore.go` | VPC, IGW, DHCP, CIDR secundario, Flow Logs y Resolver query logs. |
| `vpc/subnet.go` | Subredes y DB subnet groups. |
| `vpc/nacl.go` | Network ACLs y reglas. |
| `vpc/natgw.go` | NAT Gateways y Elastic IPs. |
| `vpc/routetable.go` | Tablas de rutas, rutas y asociaciones. |
| `vpc/securitygroup.go` | Security groups y reglas. |
| `vpc/vpcendpoint.go` | Endpoints VPC Gateway e Interface. |
| `vpc/tgwattach.go` | Attachments de Transit Gateway y rutas al TGW. |
| `vpc/labels.go` | `Labels`, validación de region/env y helpers de naming. |
| `vpc/tagging.go` | `Tagger` y `mergeTags`. |
| `vpc/util.go` | Utilidades (`sanitize`). |

## Verificación

```bash
go build ./...   # compila la biblioteca y el ejemplo
go vet ./...     # análisis estático
gofmt -l .       # formateo (sin salida = OK)
```

> `go build` y `go vet` validan compilación y corrección estática, pero no detectan
> bugs lógicos de Pulumi (condiciones de guardia invertidas, tags `pulumi:"..."`
> duplicados o rutas mal asignadas). Esos se revisan leyendo el flujo de `NewVpc`.

### Prueba local con LocalStack

El ejemplo puede desplegarse contra [LocalStack](https://www.localstack.cloud/) sin
una cuenta real de AWS. Copie el stack de ejemplo y ejecútelo:

```bash
cd examples/simple
cp Pulumi.local.yaml.example Pulumi.local.yaml
pulumi stack init local
pulumi up
```

Las credenciales del ejemplo (`test`/`test`) son valores dummy que LocalStack acepta.

## Licencia

Distribuido bajo licencia [MIT](LICENSE).
