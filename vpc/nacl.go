package vpc

import (
	"fmt"
	"sort"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type NacRule struct {
	Action        string
	Protocol      string
	FromPort      int
	ToPort        int
	CidrBlock     string
	Ipv6CidrBlock string
	IcmpType      *int
	IcmpCode      *int
}

type NaclRules map[int]NacRule

func DefaultAllowAllNaclRules() NaclRules {
	return NaclRules{
		100: {Action: "allow", CidrBlock: "0.0.0.0/0", FromPort: 0, ToPort: 0, Protocol: "-1"},
	}
}

type naclArgs struct {
	name         string
	subnetIDs    pulumi.StringArrayInput
	vpcID        pulumi.StringInput
	ingressRules NaclRules
	egressRules  NaclRules
}

type nacl struct {
	acl *ec2.NetworkAcl
	id  pulumi.StringOutput
	arn pulumi.StringOutput
}

func newNacl(b buildCtx, resName string, a naclArgs) (*nacl, error) {
	l := b.labels
	name := fmt.Sprintf("%s-%s-%s", l.prefix(), a.name, l.Env)

	acl, err := ec2.NewNetworkAcl(b.ctx, resName, &ec2.NetworkAclArgs{
		VpcId:     a.vpcID,
		SubnetIds: a.subnetIDs,
		Tags:      b.tags(pulumi.StringMap{"Name": pulumi.String(name)}),
	}, b.opts()...)
	if err != nil {
		return nil, err
	}

	if err := createNaclRules(b, resName, acl, false, a.ingressRules); err != nil {
		return nil, err
	}
	if err := createNaclRules(b, resName, acl, true, a.egressRules); err != nil {
		return nil, err
	}

	return &nacl{acl: acl, id: acl.ID().ToStringOutput(), arn: acl.Arn}, nil
}

func createNaclRules(b buildCtx, resName string, acl *ec2.NetworkAcl, egress bool, rules NaclRules) error {
	dir := "ingress"
	if egress {
		dir = "egress"
	}

	nums := make([]int, 0, len(rules))
	for n := range rules {
		nums = append(nums, n)
	}
	sort.Ints(nums)

	for _, n := range nums {
		r := rules[n]
		protocol := r.Protocol
		if protocol == "" {
			protocol = "-1"
		}
		args := &ec2.NetworkAclRuleArgs{
			NetworkAclId: acl.ID(),
			Egress:       pulumi.Bool(egress),
			RuleNumber:   pulumi.Int(n),
			RuleAction:   pulumi.String(r.Action),
			Protocol:     pulumi.String(protocol),
			FromPort:     pulumi.Int(r.FromPort),
			ToPort:       pulumi.Int(r.ToPort),
		}
		if r.CidrBlock != "" {
			args.CidrBlock = pulumi.String(r.CidrBlock)
		}
		if r.Ipv6CidrBlock != "" {
			args.Ipv6CidrBlock = pulumi.String(r.Ipv6CidrBlock)
		}
		if r.IcmpType != nil {
			args.IcmpType = pulumi.Int(*r.IcmpType)
		}
		if r.IcmpCode != nil {
			args.IcmpCode = pulumi.Int(*r.IcmpCode)
		}
		if _, err := ec2.NewNetworkAclRule(b.ctx, fmt.Sprintf("%s-%s-%d", resName, dir, n), args, b.opts()...); err != nil {
			return err
		}
	}
	return nil
}
