package vpc

import (
	"fmt"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/rds"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type subnetArgs struct {
	name                   string
	vpcID                  pulumi.StringInput
	ipv4Cidrs              []string
	useAvailabilityZonesID bool
	availabilityZonesIDs   []string

	azNames              []string
	dbSubnetGroupEnabled bool

	extraTags pulumi.StringMap
}

type subnetGroup struct {
	subnets []*ec2.Subnet
	name    string
	ids     pulumi.StringArrayOutput
	arns    pulumi.StringArrayOutput
}

func newSubnetGroup(b buildCtx, resName string, a subnetArgs) (*subnetGroup, error) {
	l := b.labels
	prefix := l.prefixWith(a.name)
	suffix := l.suffixPart()

	base := mergeTags(b.tagger, b.baseTags, a.extraTags)
	groupTag := pulumi.StringMap{"subnet-group": pulumi.String(a.name)}

	subnets := make([]*ec2.Subnet, 0, len(a.ipv4Cidrs))
	idInputs := make(pulumi.StringArray, 0, len(a.ipv4Cidrs))
	arnInpunts := make(pulumi.StringArray, 0, len(a.ipv4Cidrs))

	for i, cidr := range a.ipv4Cidrs {
		azName := ""
		if i < len(a.azNames) {
			azName = a.azNames[i]
		}

		args := &ec2.SubnetArgs{
			VpcId:     a.vpcID,
			CidrBlock: pulumi.String(cidr),
			Tags: mergeTags(nil, base, groupTag, pulumi.StringMap{
				"Name": pulumi.String(fmt.Sprintf("%s-%s-%s%s", prefix, azLetter(azName), l.Env, suffix)),
			}),
		}
		if a.useAvailabilityZonesID {
			if i < len(a.availabilityZonesIDs) {
				args.AvailabilityZoneId = pulumi.String(a.availabilityZonesIDs[i])
			}
		} else {
			args.AvailabilityZone = pulumi.String(azName)
		}

		s, err := ec2.NewSubnet(b.ctx, fmt.Sprintf("%s-%d", resName, i), args, b.opts()...)
		if err != nil {
			return nil, err
		}
		subnets = append(subnets, s)
		idInputs = append(idInputs, s.ID().ToStringOutput())
		arnInpunts = append(arnInpunts, s.Arn)
	}

	grp := &subnetGroup{
		subnets: subnets,
		name:    fmt.Sprintf("%s-%s%s", prefix, l.Env, suffix),
		ids:     idInputs.ToStringArrayOutput(),
		arns:    arnInpunts.ToStringArrayOutput(),
	}

	if a.dbSubnetGroupEnabled {
		if _, err := rds.NewSubnetGroup(b.ctx, resName+"-db-subnet-group", &rds.SubnetGroupArgs{
			Name:        pulumi.String(grp.name),
			Description: pulumi.String("Managed by Pulumi (check tags)"),
			SubnetIds:   grp.ids,
			Tags: mergeTags(nil, base, groupTag, pulumi.StringMap{
				"Name": pulumi.String(fmt.Sprintf("%s-%s", prefix, l.Env)),
			}),
		}, b.opts()...); err != nil {
			return nil, err
		}
	}

	return grp, nil
}
