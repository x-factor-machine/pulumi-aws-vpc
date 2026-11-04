package vpc

import (
	"fmt"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type natgwArgs struct {
	createNatGateway bool
	subnetIDs        []pulumi.StringInput
	azNames          []string
}

type natgws struct {
	gateways []*ec2.NatGateway
	ids      pulumi.StringArrayOutput
}

func NewNatGateways(b buildCtx, resName string, a natgwArgs) (*natgws, error) {
	l := b.labels
	out := &natgws{}
	idInputs := pulumi.StringArray{}

	if !a.createNatGateway {
		out.ids = idInputs.ToStringArrayOutput()
		return out, nil
	}

	for i, subnetID := range a.subnetIDs {
		azName := ""
		if i < len(a.azNames) {
			azName = a.azNames[i]
		}
		letter := azLetter(azName)

		eip, err := ec2.NewEip(b.ctx, fmt.Sprintf("%s-eip-%d", resName, i), &ec2.EipArgs{
			Domain: pulumi.String("vpc"),
			Tags: b.tags(pulumi.StringMap{
				"Name": pulumi.String(fmt.Sprintf("%s-ngw-%s-%s", l.prefix(), letter, l.Env)),
			}),
		}, b.opts()...)
		if err != nil {
			return nil, err
		}

		ngw, err := ec2.NewNatGateway(b.ctx, fmt.Sprintf("%s-%d", resName, i), &ec2.NatGatewayArgs{
			AllocationId: eip.ID(),
			SubnetId:     subnetID,
			Tags: b.tags(pulumi.StringMap{
				"Name": pulumi.String(fmt.Sprintf("%s-%s-%s", l.prefix(), letter, l.Env)),
			}),
		}, b.opts()...)
		if err != nil {
			return nil, err
		}
		out.gateways = append(out.gateways, ngw)
		idInputs = append(idInputs, ngw.ID().ToStringOutput())
	}

	out.ids = idInputs.ToStringArrayOutput()
	return out, nil
}
