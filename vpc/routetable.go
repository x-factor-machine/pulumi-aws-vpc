package vpc

import (
	"fmt"
	"sort"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Route struct {
	DestinationCidrBlock   string
	CarrierGatewayId       pulumi.StringInput
	EgressOnlyGatewayId    pulumi.StringInput
	GatewayId              pulumi.StringInput
	LocalGatewayId         pulumi.StringInput
	NatGatewayId           pulumi.StringInput
	NetworkInterfaceId     pulumi.StringInput
	TransitGatewayId       pulumi.StringInput
	VpcEndpointId          pulumi.StringInput
	VpcPeeringConnectionId pulumi.StringInput
}

type routeTableArgs struct {
	name       string
	vpcID      pulumi.StringInput
	subnetsIDs []pulumi.StringInput
	azNames    []string
	ipv4Routes []Route
}

type routeTable struct {
	rt *ec2.RouteTable
	id pulumi.StringOutput
}

func newRouteTable(b buildCtx, resName string, a routeTableArgs) (*routeTable, error) {
	l := b.labels
	prefix := l.prefixWith(a.name)

	var name string
	if len(a.subnetsIDs) != 1 {
		name = fmt.Sprintf("%s-%s", prefix, l.Env)
	} else {
		az := ""
		if len(a.azNames) > 0 {
			az = a.azNames[0]
		}
		name = fmt.Sprintf("%s-%s-%s", prefix, azLetter(az), l.Env)
	}

	rt, err := ec2.NewRouteTable(b.ctx, resName, &ec2.RouteTableArgs{
		VpcId: a.vpcID,
		Tags: b.tags(
			pulumi.StringMap{"tfc-module/instance": pulumi.String(name)},
			pulumi.StringMap{"Name": pulumi.String(name)},
		),
	}, b.opts()...)
	if err != nil {
		return nil, err
	}

	byCidr := map[string]Route{}
	for _, r := range a.ipv4Routes {
		if r.DestinationCidrBlock == "" {
			continue
		}
		byCidr[r.DestinationCidrBlock] = r
	}
	cidrs := make([]string, 0, len(byCidr))
	for c := range byCidr {
		cidrs = append(cidrs, c)
	}
	sort.Strings(cidrs)

	for _, c := range cidrs {
		r := byCidr[c]
		args := &ec2.RouteArgs{
			RouteTableId:           rt.ID(),
			DestinationCidrBlock:   pulumi.String(c),
			CarrierGatewayId:       r.CarrierGatewayId,
			EgressOnlyGatewayId:    r.EgressOnlyGatewayId,
			GatewayId:              r.GatewayId,
			LocalGatewayId:         r.LocalGatewayId,
			NatGatewayId:           r.NatGatewayId,
			NetworkInterfaceId:     r.NetworkInterfaceId,
			TransitGatewayId:       r.TransitGatewayId,
			VpcEndpointId:          r.VpcEndpointId,
			VpcPeeringConnectionId: r.VpcPeeringConnectionId,
		}
		if _, err := ec2.NewRoute(b.ctx, fmt.Sprintf("%s-route-%s", resName, sanitize(c)), args, b.opts()...); err != nil {
			return nil, err
		}
	}

	for i, subnetID := range a.subnetsIDs {
		if _, err := ec2.NewRouteTableAssociation(b.ctx, fmt.Sprintf("%s-assoc-%d", resName, i), &ec2.RouteTableAssociationArgs{
			RouteTableId: rt.ID(),
			SubnetId:     subnetID,
		}, b.opts()...); err != nil {
			return nil, err
		}
	}

	return &routeTable{rt: rt, id: rt.ID().ToStringOutput()}, nil

}
