# Producto: pulumi-aws-vpc

## Qué es

Biblioteca de componentes de Pulumi para Go (`github.com/x-factor-machine/pulumi-aws-vpc`)
que crea una VPC de AWS con una topología de red predefinida y opinada. Se consume
como dependencia Go, no como CLI ni servicio.

El punto de entrada público es un único componente `vpc.NewVpc(ctx, name, args)` que
registra un `ComponentResource` (`acme:vpc:Vpc`) y, a partir de él, crea toda la
infraestructura de red asociada.

## Qué construye el componente

- VPC con Internet Gateway y, opcionalmente, un CIDR IPv4 secundario.
- Tres tiers de subredes: **public**, **private** y **data** (db, opcional), con
  subredes secundarias opcionales por tier (solo si el CIDR secundario está habilitado).
- Tier opcional de subredes **Transit Gateway** (una por AZ): cuando `TgwCidrs` está
  definido, el attachment al TGW se hace en estas subredes en vez de las privadas.
- Una Network ACL por tier.
- NAT Gateways: compartido (single, por defecto) o uno por AZ. En modo per-AZ se crea
  una tabla de rutas por subred privada apuntando al NAT de su AZ; escala a N AZs.
- Tablas de rutas por tier, incluyendo egress centralizado vía Transit Gateway.
- Endpoints VPC Gateway e Interface; los Interface crean un security group dedicado.
- VPC Flow Logs y Route 53 Resolver query logs (destino CloudWatch o S3).
- Asociación opcional de un Route 53 Profile a la VPC
  (`EnableRoute53ProfileAssociation` + `Route53ProfileID` requerido).
- Hasta dos attachments a Transit Gateway y sus rutas.
- DB subnet group opcional para RDS a partir de las subredes data.

## Contrato público (lo que no se debe romper sin intención)

- Firma `NewVpc(ctx *pulumi.Context, name string, args *VpcArgs, opts ...pulumi.ResourceOption) (*Vpc, error)`.
- Campos exportados de `VpcArgs` y `Vpc` (y sus tags `pulumi:"..."`): son la API.
- Validaciones: `Labels` (Owner/Region/Env), `VpcCidr` requerido, mínimo 3 CIDRs en
  `PublicCidrs` y `PrivateCidrs`. `DataCidrs` y `TgwCidrs` son opcionales; si se
  definen requieren mínimo 3 CIDRs.

## Convención de nombres y entornos

- Regiones válidas: `us-east-1`, `us-east-2`, `us-west-1`, `sa-east-1`.
- Entornos válidos: `all`, `dev`, `qa`, `prod`, `stg`, `test`, `lab`, `shared`, `sdlc`.
- Naming de recursos:
  - VPC: `<owner>-<region>-vpc-<env>[-<suffix>]`
  - Subredes: `<owner>-<region>-<name>-<azletter>-<env>[-<suffix>]`
  - NACL / SG / TGW attach: `<owner>-<region>-<name>-<env>`
  - Route tables: `<owner>-<region>-<name>-<env>`; con letra de AZ cuando aplican a
    una sola subred.

## Nota de grafía intencional

Los campos `Secundary*` de `VpcArgs` (`SecundaryPublicCidrs`, `SecundaryPrivateCidrs`,
`SecundaryDbCidrs`) conservan esa grafía a propósito por compatibilidad de API. No
"corregir" a `Secondary` sin un cambio de versión deliberado.
