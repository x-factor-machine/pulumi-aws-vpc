package vpc

import (
	"fmt"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2transitgateway"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type tgwAttachArgs struct {
	labels               Labels
	transitGatewayID     pulumi.StringInput
	subnetIDs            pulumi.StringArrayInput
	vpcID                pulumi.StringInput
	transitGatewayCidrs  []string
	addAllSubnets        bool
	addPublicSubnets     bool
	addPrivateSubnets    bool
	addDataSubnets       bool
	publicRouteTableID   pulumi.StringInput
	privateRouteTableIDs []pulumi.StringInput
	dataRouteTableID     pulumi.StringInput
	tgwRouteTableIDs     []pulumi.StringInput
}

type tgwAttachment struct {
	attachment *ec2transitgateway.VpcAttachment
	id         pulumi.StringOutput
}

func newTGWAttachment(b buildCtx, resName string, a tgwAttachArgs) (*tgwAttachment, error) {
	l := a.labels

	att, err := ec2transitgateway.NewVpcAttachment(b.ctx, resName, &ec2transitgateway.VpcAttachmentArgs{
		SubnetIds:        a.subnetIDs,
		TransitGatewayId: a.transitGatewayID,
		VpcId:            a.vpcID,
		Tags: b.tags(pulumi.StringMap{
			"Name": pulumi.String(fmt.Sprintf("%s-%s-tgw-attach-%s", l.Owner, l.Region, l.Env)),
		}),
	}, b.opts()...)
	if err != nil {
		return nil, err
	}

	type rtEntry struct {
		key  string
		rtID pulumi.StringInput
	}
	var entries []rtEntry
	if a.addPublicSubnets || a.addAllSubnets {
		entries = append(entries, rtEntry{"public", a.publicRouteTableID})
	}
	if a.addPrivateSubnets || a.addAllSubnets {
		for idx, id := range a.privateRouteTableIDs {
			entries = append(entries, rtEntry{fmt.Sprintf("private-%d", idx), id})
		}
	}
	if a.addDataSubnets || a.addAllSubnets {
		entries = append(entries, rtEntry{"data", a.dataRouteTableID})
	}
	for idx, id := range a.tgwRouteTableIDs {
		entries = append(entries, rtEntry{fmt.Sprintf("tgw-%d", idx), id})
	}

	cidrs := append([]string{}, a.transitGatewayCidrs...)

	for _, e := range entries {
		if e.rtID == nil {
			continue
		}
		for _, cidr := range cidrs {
			if _, err := ec2.NewRoute(b.ctx, fmt.Sprintf("%s-route-%s-%s", resName, e.key, sanitize(cidr)), &ec2.RouteArgs{
				RouteTableId:         e.rtID,
				TransitGatewayId:     a.transitGatewayID,
				DestinationCidrBlock: pulumi.String(cidr),
			}, b.opts(pulumi.DependsOn([]pulumi.Resource{att}))...); err != nil {
				return nil, err
			}
		}
	}

	return &tgwAttachment{attachment: att, id: att.ID().ToStringOutput()}, nil
}
