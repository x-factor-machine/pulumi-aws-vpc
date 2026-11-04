package vpc

import (
	"fmt"
	"sort"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type SecurityGroupRule struct {
	Number         int
	Description    string
	Protocol       string
	FromPort       int
	ToPort         int
	CidrBlocks     []string
	Ipv6CidrBlocks []string
	PrefixListIds  []string
	SourceSgId     pulumi.StringInput
	Self           bool
}

type securityGroupArgs struct {
	enable              bool
	name                string
	VpcID               pulumi.StringInput
	revokeRulesOnDelete bool
	ingressRules        []SecurityGroupRule
	egressRules         []SecurityGroupRule
}

type securityGroup struct {
	sg *ec2.SecurityGroup
	id pulumi.StringOutput
}

func newSecurityGroup(b buildCtx, resName string, a securityGroupArgs) (*securityGroup, error) {
	if !a.enable {
		return &securityGroup{}, nil
	}
	l := b.labels
	name := fmt.Sprintf("%s-%s-%s", l.prefix(), a.name, l.Env)

	sg, err := ec2.NewSecurityGroup(b.ctx, resName, &ec2.SecurityGroupArgs{
		VpcId:               a.VpcID,
		Name:                pulumi.String(name),
		Description:         pulumi.String("Managed by Pulumi (check tags)"),
		RevokeRulesOnDelete: pulumi.Bool(a.revokeRulesOnDelete),
		Tags: b.tags(
			pulumi.StringMap{"resource": pulumi.String(name)},
			pulumi.StringMap{"Name": pulumi.String(name)},
		),
	}, b.opts()...)
	if err != nil {
		return nil, err
	}

	if err := createSGRules(b, resName, sg, "ingress", a.ingressRules); err != nil {
		return nil, err
	}

	if err := createSGRules(b, resName, sg, "egress", a.egressRules); err != nil {
		return nil, err
	}

	return &securityGroup{sg: sg, id: sg.ID().ToStringOutput()}, nil
}

func createSGRules(b buildCtx, resName string, sg *ec2.SecurityGroup, ruleType string, rules []SecurityGroupRule) error {
	byNum := map[int]SecurityGroupRule{}
	for _, r := range rules {
		byNum[r.Number] = r
	}
	nums := make([]int, 0, len(byNum))
	for n := range byNum {
		nums = append(nums, n)
	}
	sort.Ints(nums)

	for _, n := range nums {
		r := byNum[n]
		desc := r.Description
		if desc == "" {
			desc = "Managed by Pulumi"
		}
		args := &ec2.SecurityGroupRuleArgs{
			SecurityGroupId: sg.ID(),
			Type:            pulumi.String(ruleType),
			Description:     pulumi.String(desc),
			Protocol:        pulumi.String(r.Protocol),
			FromPort:        pulumi.Int(r.FromPort),
			ToPort:          pulumi.Int(r.ToPort),
		}
		if len(r.CidrBlocks) > 0 {
			args.CidrBlocks = pulumi.ToStringArray(sortedCompact(r.CidrBlocks))
		}
		if len(r.Ipv6CidrBlocks) > 0 {
			args.Ipv6CidrBlocks = pulumi.ToStringArray(sortedCompact(r.Ipv6CidrBlocks))
		}
		if len(r.PrefixListIds) > 0 {
			args.PrefixListIds = pulumi.ToStringArray(sortedCompact(r.PrefixListIds))
		}
		if r.SourceSgId != nil {
			args.SourceSecurityGroupId = r.SourceSgId
		}
		if r.Self {
			args.Self = pulumi.Bool(true)
		}
		if _, err := ec2.NewSecurityGroupRule(b.ctx, fmt.Sprintf("%s-%s-%d", resName, ruleType, n), args, b.opts()...); err != nil {
			return err
		}
	}
	return nil
}

func sortedCompact(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s != "" {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}
