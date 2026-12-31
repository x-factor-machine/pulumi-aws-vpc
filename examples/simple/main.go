package main

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/x-factor-machine/pulumi-aws-vpc/vpc"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		singleNat := false

		v, err := vpc.NewVpc(ctx, "example", &vpc.VpcArgs{
			Labels: vpc.Labels{Owner: "acme", Region: "us-east-2", Env: "sdlc"},
			Tags: map[string]string{
				"centralized-egress": "true",
			},

			VpcCidr: "10.47.192.0/18",

			PublicCidrs:  []string{"10.47.224.0/24", "10.47.225.0/24", "10.47.226.0/24"},
			PrivateCidrs: []string{"10.47.240.0/22", "10.47.244.0/22", "10.47.248.0/22"},
			// DataCidrs es opcional: si se omite, no se crean subredes data.
			DataCidrs: []string{"10.47.252.0/24", "10.47.253.0/24", "10.47.254.0/24"},
			// Tier dedicado para el attachment de Transit Gateway: una subred por AZ.
			TgwCidrs: []string{"10.47.255.0/28", "10.47.255.16/28", "10.47.255.32/28"},

			// NAT por AZ: un NAT Gateway por zona, cada subred privada rutea al de su AZ.
			SingleNatGateway: &singleNat,

			EnableCentralizedEgress:        false,
			EnableTransitGatewayAttachment: false,
		})
		if err != nil {
			return err
		}

		ctx.Export("vpcId", v.VpcID)
		ctx.Export("publicSubnetIds", v.PublicSubnetsIDs)
		ctx.Export("privateSubnetIds", v.PrivateSubnetsIDs)
		ctx.Export("dataSubnetIds", v.DataSubnetsIDs)
		ctx.Export("tgwSubnetIds", v.TgwSubnetsIDs)
		return nil
	})
}
