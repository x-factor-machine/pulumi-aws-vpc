package vpc

import (
	"fmt"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/cloudwatch"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/iam"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/route53"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/s3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

const (
	assumeRoleFlowLogsPolicy = `{
									"Version": "2012-10-17",
									"Statement": [{
										"Effect": "Allow",
										"Principal": {
											"Service": "vpc-flow-logs.amazonaws.com"
										},
										"Action": "sts:AssumeRole"
									}]
								}`

	flowLogsPolicy = `{
						"Version": "2012-10-17",
						"Statement": [{
							"Effect": "Allow",
							"Action": [
								"logs:CreateLogGroup",
								"logs:CreateLogStream",
								"logs:PutLogEvents",
								"logs:DescribeLogGroups",
								"logs:DescribeLogStreams"
							],
							"Resource": "*"
						}]
					}`
	assumeRoleResolverPolicy = `{
									"Version": "2012-10-17",
									"Statement": [{
										"Effect": "Allow",
										"Principal": {
											"Service": "route53resolver.amazonaws.com"
										},
										"Action": "sts:AssumeRole"
									}]
								}`

	resolverLogsPolicy = `{
						"Version": "2012-10-17",
						"Statement": [{
							"Effect": "Allow",
							"Action": [
								"logs:CreateLogGroup",
								"logs:CreateLogStream",
								"logs:PutLogEvents",
								"logs:DescribeLogGroups",
								"logs:DescribeLogStreams"
							],
							"Resource": "*"
						}]
					}`
)

type vpcCoreArgs struct {
	cidrBlock              string
	ipv6Enabled            bool
	instanceTenancy        string
	dnsHostnamesEnabled    bool
	dnsSupportEnabled      bool
	internetGatewayEnabled bool

	dhcpOptionsEnabled            bool
	dhcpOptionsDomainName         string
	dhcpOptionsDomainNameServers  []string
	dhcpOptionsNtpServers         []string
	dhcpOptionsNetbiosNameServers []string
	dhcpOptionsNetbiosNodeType    string

	enableFlowLogs        bool
	logGroupRetentionDays int

	enableSecundaryCidr bool
	secundaryCidrBlock  string

	enableResolverQueryLogs         bool
	resolverQueryLogDestinationType string
	resolverQueryLogS3BucketArn     string
	resolverQueryLogRetainInDays    int
	resolverQueryLogS3LifecycleDays int

	enableRoute53ProfileAssociation bool
	route53ProfileID                string
}

type vpcCore struct {
	vpc *ec2.Vpc
	igw *ec2.InternetGateway

	id                 pulumi.StringOutput
	arn                pulumi.StringOutput
	cidrBlock          pulumi.StringOutput
	secondaryCidrBlock pulumi.StringPtrOutput
	internetGatewayId  pulumi.StringPtrOutput

	resolverQueryLogConfigID  pulumi.StringPtrOutput
	resolverQueryLogConfigArn pulumi.StringPtrOutput
	resolverQueryLogGroupName pulumi.StringPtrOutput

	route53ProfileAssociationID  pulumi.StringPtrOutput
	route53ProfileAssociationArn pulumi.StringPtrOutput
}

func newVpcCore(b buildCtx, name string, a vpcCoreArgs) (*vpcCore, error) {
	l := b.labels
	prefix := l.prefix()
	suffix := l.suffixPart()
	env := l.Env

	vpcName := fmt.Sprintf("%s-vpc-%s%s", prefix, env, suffix)

	vpc, err := ec2.NewVpc(b.ctx, name, &ec2.VpcArgs{
		CidrBlock:                    pulumi.String(a.cidrBlock),
		AssignGeneratedIpv6CidrBlock: pulumi.Bool(a.ipv6Enabled),
		InstanceTenancy:              pulumi.String(a.instanceTenancy),
		EnableDnsHostnames:           pulumi.Bool(a.dnsHostnamesEnabled),
		EnableDnsSupport:             pulumi.Bool(a.dnsSupportEnabled),
		Tags:                         b.tags(pulumi.StringMap{"Name": pulumi.String(vpcName)}),
	}, b.opts()...)
	if err != nil {
		return nil, err
	}

	core := &vpcCore{
		vpc:       vpc,
		id:        vpc.ID().ToStringOutput(),
		arn:       vpc.Arn,
		cidrBlock: vpc.CidrBlock,
	}

	if a.internetGatewayEnabled {
		igw, err := ec2.NewInternetGateway(b.ctx, name+"-igw", &ec2.InternetGatewayArgs{
			VpcId: vpc.ID(),
			Tags:  b.tags(pulumi.StringMap{"Name": pulumi.String(fmt.Sprintf("%s-igw-%s%s", prefix, env, suffix))}),
		}, b.opts()...)
		if err != nil {
			return nil, err
		}
		core.igw = igw
		core.internetGatewayId = igw.ID().ToStringPtrOutput()
	}

	if a.dhcpOptionsEnabled {
		domainName := a.dhcpOptionsDomainName
		if domainName == "" {
			domainName = fmt.Sprintf("%s.internal", l.Region)
		}
		dhcp, err := ec2.NewVpcDhcpOptions(b.ctx, name+"-dhcp", &ec2.VpcDhcpOptionsArgs{
			DomainName:         pulumi.String(domainName),
			DomainNameServers:  pulumi.ToStringArray(a.dhcpOptionsDomainNameServers),
			NtpServers:         pulumi.ToStringArray(a.dhcpOptionsNtpServers),
			NetbiosNameServers: pulumi.ToStringArray(a.dhcpOptionsNetbiosNameServers),
			NetbiosNodeType:    pulumi.String(a.dhcpOptionsNetbiosNodeType),
			Tags:               b.tags(pulumi.StringMap{"Name": pulumi.String(fmt.Sprintf("%s-dhcp-%s%s", prefix, env, suffix))}),
		}, b.opts()...)
		if err != nil {
			return nil, err
		}
		if _, err := ec2.NewVpcDhcpOptionsAssociation(b.ctx, name+"-dhcp-assoc", &ec2.VpcDhcpOptionsAssociationArgs{
			VpcId:         vpc.ID(),
			DhcpOptionsId: dhcp.ID(),
		}, b.opts()...); err != nil {
			return nil, err
		}
	}

	if a.enableSecundaryCidr {
		assoc, err := ec2.NewVpcIpv4CidrBlockAssociation(b.ctx, name+"-secondary-cidr", &ec2.VpcIpv4CidrBlockAssociationArgs{
			VpcId:     vpc.ID(),
			CidrBlock: pulumi.String(a.secundaryCidrBlock),
		}, b.opts()...)
		if err != nil {
			return nil, err
		}
		core.secondaryCidrBlock = assoc.CidrBlock.ToStringPtrOutput()
	}

	if a.enableFlowLogs {
		role, err := iam.NewRole(b.ctx, name+"-flowlogs-role", &iam.RoleArgs{
			Name:             pulumi.String(fmt.Sprintf("%s-flow-logs-role-%s%s", prefix, env, suffix)),
			AssumeRolePolicy: pulumi.String(assumeRoleFlowLogsPolicy),
		}, b.opts()...)
		if err != nil {
			return nil, err
		}
		if _, err := iam.NewRolePolicy(b.ctx, name+"-flowlogs-policy", &iam.RolePolicyArgs{
			Name:   pulumi.String(fmt.Sprintf("%s-flow-logs-policy-%s%s", prefix, env, suffix)),
			Role:   role.ID(),
			Policy: pulumi.String(flowLogsPolicy),
		}, b.opts()...); err != nil {
			return nil, err
		}
		lg, err := cloudwatch.NewLogGroup(b.ctx, name+"-flowlogs-lg", &cloudwatch.LogGroupArgs{
			Name:            pulumi.String(fmt.Sprintf("%s-flow-logs-%s%s", prefix, env, suffix)),
			RetentionInDays: pulumi.Int(a.logGroupRetentionDays),
		}, b.opts()...)
		if err != nil {
			return nil, err
		}
		if _, err := ec2.NewFlowLog(b.ctx, name+"-flow-log", &ec2.FlowLogArgs{
			IamRoleArn:     role.Arn,
			LogDestination: lg.Arn,
			TrafficType:    pulumi.String("ALL"),
			VpcId:          vpc.ID(),
		}, b.opts()...); err != nil {
			return nil, err
		}

	}

	if a.enableResolverQueryLogs {
		useCloudwatch := a.resolverQueryLogDestinationType == "cloudwatch"
		useS3 := a.resolverQueryLogDestinationType == "s3"
		createS3 := useS3 && a.resolverQueryLogS3BucketArn == ""

		var destinationArn pulumi.StringInput

		if useCloudwatch {
			role, err := iam.NewRole(b.ctx, name+"-r53-logs-role", &iam.RoleArgs{
				Name:             pulumi.String(fmt.Sprintf("%s-r53-query-logs-role-%s%s", prefix, env, suffix)),
				AssumeRolePolicy: pulumi.String(assumeRoleResolverPolicy),
				Tags:             b.tags(pulumi.StringMap{"Name": pulumi.String(fmt.Sprintf("%s-r53-query-logs-role-%s%s", prefix, env, suffix))}),
			}, b.opts()...)
			if err != nil {
				return nil, err
			}
			if _, err := iam.NewRolePolicy(b.ctx, name+"-r53-logs-role-policy", &iam.RolePolicyArgs{
				Name:   pulumi.String(fmt.Sprintf("%s-r53-query-logs-policy-%s%s", prefix, env, suffix)),
				Role:   role.ID(),
				Policy: pulumi.String(resolverLogsPolicy),
			}, b.opts()...); err != nil {
				return nil, err
			}
			lg, err := cloudwatch.NewLogGroup(b.ctx, name+"-r53-logs-group", &cloudwatch.LogGroupArgs{
				Name:            pulumi.String(fmt.Sprintf("%s-r53-query-logs-%s%s", prefix, env, suffix)),
				RetentionInDays: pulumi.Int(a.resolverQueryLogRetainInDays),
				Tags:            b.tags(pulumi.StringMap{"Name": pulumi.String(fmt.Sprintf("%s-r53-query-logs-%s%s", prefix, env, suffix))}),
			}, b.opts()...)
			if err != nil {
				return nil, err
			}
			core.resolverQueryLogGroupName = lg.Name.ToStringPtrOutput()
			destinationArn = lg.Arn
		} else if createS3 {
			bucketName := fmt.Sprintf("%s-r53-query-logs-%s%s", prefix, env, suffix)
			bucket, err := s3.NewBucketV2(b.ctx, name+"-r53-logs-bucket", &s3.BucketV2Args{
				Bucket:       pulumi.String(bucketName),
				ForceDestroy: pulumi.Bool(true),
				Tags:         b.tags(pulumi.StringMap{"Name": pulumi.String(bucketName)}),
			}, b.opts()...)
			if err != nil {
				return nil, err
			}
			if _, err := s3.NewBucketLifecycleConfigurationV2(b.ctx, name+"-r53-logs-bucket-lifecycle", &s3.BucketLifecycleConfigurationV2Args{
				Bucket: bucket.ID(),
				Rules: s3.BucketLifecycleConfigurationV2RuleArray{
					&s3.BucketLifecycleConfigurationV2RuleArgs{
						Id:     pulumi.String("expire-resolver-query-logs"),
						Status: pulumi.String("Enabled"),
						Expiration: &s3.BucketLifecycleConfigurationV2RuleExpirationArgs{
							Days: pulumi.Int(a.resolverQueryLogS3LifecycleDays),
						},
					},
				},
			}, b.opts()...); err != nil {
				return nil, err
			}
			destinationArn = bucket.Arn
		} else {
			destinationArn = pulumi.String(a.resolverQueryLogS3BucketArn)
		}

		cfg, err := route53.NewResolverQueryLogConfig(b.ctx, name+"-r53-query-log-config", &route53.ResolverQueryLogConfigArgs{
			Name:           pulumi.String(fmt.Sprintf("%s-r53-query-log-config-%s%s", prefix, env, suffix)),
			DestinationArn: destinationArn,
			Tags:           b.tags(pulumi.StringMap{"Name": pulumi.String(fmt.Sprintf("%s-r53-query-log-config-%s%s", prefix, env, suffix))}),
		}, b.opts()...)
		if err != nil {
			return nil, err
		}
		core.resolverQueryLogConfigID = cfg.ID().ToStringPtrOutput()
		core.resolverQueryLogConfigArn = cfg.Arn.ToStringPtrOutput()

		if _, err := route53.NewResolverQueryLogConfigAssociation(b.ctx, name+"-r53-query-log-config-assoc", &route53.ResolverQueryLogConfigAssociationArgs{
			ResolverQueryLogConfigId: cfg.ID(),
			ResourceId:               vpc.ID(),
		}, b.opts()...); err != nil {
			return nil, err
		}
	}

	if a.enableRoute53ProfileAssociation {
		assoc, err := route53.NewProfilesAssociation(b.ctx, name+"-r53-profile-assoc", &route53.ProfilesAssociationArgs{
			Name:       pulumi.String(fmt.Sprintf("%s-r53-profile-assoc-%s%s", prefix, env, suffix)),
			ProfileId:  pulumi.String(a.route53ProfileID),
			ResourceId: vpc.ID(),
			Tags:       b.tags(pulumi.StringMap{"Name": pulumi.String(fmt.Sprintf("%s-r53-profile-assoc-%s%s", prefix, env, suffix))}),
		}, b.opts()...)
		if err != nil {
			return nil, err
		}
		core.route53ProfileAssociationID = assoc.ID().ToStringPtrOutput()
		core.route53ProfileAssociationArn = assoc.Arn.ToStringPtrOutput()
	}

	return core, nil
}
