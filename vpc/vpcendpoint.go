package vpc

import (
	"fmt"
	"strings"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type vpcEndpointArgs struct {
	gatewayEndpoints   []string
	interfaceEndpoints []string
	routeTableIDs      []pulumi.StringInput
	subnetIDs          pulumi.StringArrayInput
	securityGroupIDs   pulumi.StringArrayInput
	privateDnsEnabled  bool
}

type vpcEndpoints struct {
	gatewayIDs            pulumi.StringArrayOutput
	gatewayServiceNames   pulumi.StringArrayOutput
	interfaceIDs          pulumi.StringArrayOutput
	interfaceServiceNames pulumi.StringArrayOutput
}

func newVPCEndpoints(b buildCtx, resName string, vpcID pulumi.StringInput, a vpcEndpointArgs) (*vpcEndpoints, error) {
	l := b.labels
	prefix := l.prefix()
	out := &vpcEndpoints{}

	rtIDs := pulumi.StringArray{}

	for _, id := range a.routeTableIDs {
		rtIDs = append(rtIDs, id)
	}

	gwIDs := pulumi.StringArray{}
	gwSvc := pulumi.StringArray{}
	for i, svc := range a.gatewayEndpoints {
		st := "Gateway"
		res, err := ec2.LookupVpcEndpointService(b.ctx, &ec2.LookupVpcEndpointServiceArgs{
			Service:     pulumi.StringRef(svc),
			ServiceType: pulumi.StringRef(st),
		})
		if err != nil {
			return nil, err
		}
		ep, err := ec2.NewVpcEndpoint(b.ctx, fmt.Sprintf("%s-gw-%d", resName, i), &ec2.VpcEndpointArgs{
			ServiceName:     pulumi.String(res.ServiceName),
			VpcEndpointType: pulumi.String("Gateway"),
			VpcId:           vpcID,
			RouteTableIds:   rtIDs,
			Tags: b.tags(pulumi.StringMap{
				"Name": pulumi.String(fmt.Sprintf("%s-gw-%s-%s", prefix, svc, l.Env)),
			}),
		}, b.opts()...)
		if err != nil {
			return nil, err
		}
		gwIDs = append(gwIDs, ep.ID().ToStringOutput())
		gwSvc = append(gwSvc, ep.ServiceName.Elem().ToStringOutput())
	}
	out.gatewayIDs = gwIDs.ToStringArrayOutput()
	out.gatewayServiceNames = gwSvc.ToStringArrayOutput()

	ifIDs := pulumi.StringArray{}
	ifSvc := pulumi.StringArray{}
	for i, svc := range a.interfaceEndpoints {
		st := "Interface"
		res, err := ec2.LookupVpcEndpointService(b.ctx, &ec2.LookupVpcEndpointServiceArgs{
			Service:     pulumi.StringRef(svc),
			ServiceType: pulumi.StringRef(st),
		})
		if err != nil {
			return nil, err
		}
		ep, err := ec2.NewVpcEndpoint(b.ctx, fmt.Sprintf("%s-int-%d", resName, i), &ec2.VpcEndpointArgs{
			ServiceName:       pulumi.String(res.ServiceName),
			VpcEndpointType:   pulumi.String("Interface"),
			VpcId:             vpcID,
			SubnetIds:         a.subnetIDs,
			SecurityGroupIds:  a.securityGroupIDs,
			PrivateDnsEnabled: pulumi.Bool(a.privateDnsEnabled),
			Tags: b.tags(pulumi.StringMap{
				"Name": pulumi.String(fmt.Sprintf("%s-int-%s-%s", prefix, strings.ReplaceAll(svc, ".", "-"), l.Env)),
			}),
		}, b.opts()...)
		if err != nil {
			return nil, err
		}
		ifIDs = append(ifIDs, ep.ID().ToStringOutput())
		ifSvc = append(ifSvc, ep.ServiceName.Elem().ToStringOutput())
	}
	out.interfaceIDs = ifIDs.ToStringArrayOutput()
	out.interfaceServiceNames = ifSvc.ToStringArrayOutput()

	return out, nil
}
