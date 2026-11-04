package vpc

import (
	"fmt"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type VpcArgs struct {
	Labels Labels
	Tags   map[string]string

	Tagger Tagger

	VpcCidr string

	PublicCidrs  []string
	PrivateCidrs []string
	DataCidrs    []string
	TgwCidrs     []string

	SecundaryPublicCidrs  []string
	SecundaryPrivateCidrs []string
	SecundaryDbCidrs      []string
	SecundaryTgwCidrs     []string

	EnableSecondaryCidr bool
	SecondaryCidrBlock  string

	UseAvailabilityZoneID bool
	AvailabilityZoneIDs   []string

	IsShortSubnetName *bool

	SingleNatGateway        *bool
	CreateNatGateway        *bool
	EnableCentralizedEgress bool

	EnableCentralizedEgressDb bool

	DbSubnetGroupEnabled bool

	PublicNaclIngress  NaclRules
	PublicNaclEgress   NaclRules
	PrivateNaclIngress NaclRules
	PrivateNaclEgress  NaclRules
	DataNaclIngress    NaclRules
	DataNaclEgress     NaclRules
	TgwNaclIngress     NaclRules
	TgwNaclEgress      NaclRules

	PublicTableRoutes  map[string]string
	PrivateTableRoutes map[string]string
	DataTableRoutes    map[string]string
	TgwTableRoutes     map[string]string

	PublicSubnetTags     map[string]string
	SecPublicSubnetTags  map[string]string
	PrivateSubnetTags    map[string]string
	SecPrivateSubnetTags map[string]string
	TgwSubnetTags        map[string]string
	SecTgwSubnetTags     map[string]string

	GatewayVpcEndpoints   []string
	InterfaceVpcEndpoints []string

	EnableFlowLogs        bool
	LogGroupRetentionDays *int

	EnableResolverQueryLogs         bool
	ResolverQueryLogDestinationType string
	ResolverQueryLogRetentionDays   *int

	EnableRoute53ProfileAssociation bool
	Route53ProfileID                string

	EnableTransitGatewayAttachment        bool
	TransitGatewayID                      string
	TransitGatewayCidrs                   []string
	TransitGatewayAddRoutesAllSubnets     bool
	TransitGatewayAddRoutesPublicSubnets  bool
	TransitGatewayAddRoutesPrivateSubnets bool
	TransitGatewayAddRoutesDataSubnets    bool

	EnableSecondTransitGatewayAttachment        bool
	SecondTransitGatewayID                      string
	SecondTransitGatewayLabels                  *Labels
	SecondTransitGatewayCidrs                   []string
	SecondTransitGatewayAddRoutesAllSubnets     bool
	SecondTransitGatewayAddRoutesPublicSubnets  bool
	SecondTransitGatewayAddRoutesPrivateSubnets bool
	SecondTransitGatewayAddRoutesDataSubnets    bool
}

type Vpc struct {
	pulumi.ResourceState

	VpcID                pulumi.StringOutput      `pulumi:"vpcID"`
	CidrBlock            pulumi.StringOutput      `pulumi:"cidrBlock"`
	SecondaryCidrBlock   pulumi.StringPtrOutput   `pulumi:"secondaryCidrBlock"`
	PublicSubnetsIDs     pulumi.StringArrayOutput `pulumi:"publicSubnetsIds"`
	SecPublicSubnetsIDs  pulumi.StringArrayOutput `pulumi:"secPublicSubnetsIds"`
	PrivateSubnetsIDs    pulumi.StringArrayOutput `pulumi:"privateSubnetsIds"`
	SecPrivateSubnetsIDs pulumi.StringArrayOutput `pulumi:"secPrivateSubnetsIds"`
	AllPrivateSubnets    pulumi.StringArrayOutput `pulumi:"allPrivateSubnets"`
	DataSubnetsIDs       pulumi.StringArrayOutput `pulumi:"dataSubnetsIds"`
	SecDataSubnetIDs     pulumi.StringArrayOutput `pulumi:"secDataSubnetsIds"`
	TgwSubnetsIDs        pulumi.StringArrayOutput `pulumi:"tgwSubnetsIds"`
	SecTgwSubnetsIDs     pulumi.StringArrayOutput `pulumi:"secTgwSubnetsIds"`
	DataSubnetGroup      pulumi.StringOutput      `pulumi:"dbSubnetGroupName"`

	GatewayEndpointServiceNames   pulumi.StringArrayOutput `pulumi:"gatewayVpcEndpointsServiceName"`
	GatewayEndpointIDs            pulumi.StringArrayOutput `pulumi:"gatewayVpcEndpointsId"`
	InterfaceEndpointServiceNames pulumi.StringArrayOutput `pulumi:"interfaceVpcEndpointsServiceName"`
	InterfaceEndpointIDs          pulumi.StringArrayOutput `pulumi:"interfaceVpcEndpointsId"`

	TransitGatewayCidrs pulumi.StringArrayOutput `pulumi:"transitGatewayCidrs"`

	ResolverQueryLogConfigID  pulumi.StringPtrOutput `pulumi:"resolverQueryLogConfigId"`
	ResolverQueryLogConfigArn pulumi.StringPtrOutput `pulumi:"resolverQueryLogConfigArn"`
	ResolverQueryLogGroupName pulumi.StringPtrOutput `pulumi:"resolverQueryLogGroupName"`

	Route53ProfileAssociationID  pulumi.StringPtrOutput `pulumi:"route53ProfileAssociationId"`
	Route53ProfileAssociationArn pulumi.StringPtrOutput `pulumi:"route53ProfileAssociationArn"`
}

func boolOr(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func intOr(p *int, def int) int {
	if p == nil {
		return def
	}
	return *p
}

func naclOr(r NaclRules) NaclRules {
	if r == nil {
		return DefaultAllowAllNaclRules()
	}
	return r
}

func toStringMap(m map[string]string) pulumi.StringMap {
	out := pulumi.StringMap{}
	for k, v := range m {
		out[k] = pulumi.String(v)
	}
	return out
}

func (a *VpcArgs) validate() error {
	if err := a.Labels.Validate(); err != nil {
		return err
	}
	if a.VpcCidr == "" {
		return fmt.Errorf("VpcCidr is required")
	}
	for name, c := range map[string][]string{
		"PublicCidrs":  a.PublicCidrs,
		"PrivateCidrs": a.PrivateCidrs,
	} {
		if len(c) < 3 {
			return fmt.Errorf("%s: must contain CIDRs for 3 or more subnets", name)
		}
	}
	// DataCidrs and TgwCidrs are optional. When provided they must cover the
	// same spread of AZs as the mandatory tiers (3 or more subnets).
	for name, c := range map[string][]string{
		"DataCidrs": a.DataCidrs,
		"TgwCidrs":  a.TgwCidrs,
	} {
		if len(c) > 0 && len(c) < 3 {
			return fmt.Errorf("%s: when set, must contain CIDRs for 3 or more subnets", name)
		}
	}
	if a.ResolverQueryLogDestinationType != "" &&
		a.ResolverQueryLogDestinationType != "cloudwatch" &&
		a.ResolverQueryLogDestinationType != "s3" {
		return fmt.Errorf("ResolverQueryLogDestinationType must be 'cloudwatch' or 's3'")
	}
	if a.EnableRoute53ProfileAssociation && a.Route53ProfileID == "" {
		return fmt.Errorf("Route53ProfileID is required when EnableRoute53ProfileAssociation is true")
	}
	return nil
}

func subnetIDInputs(subs []*ec2.Subnet) []pulumi.StringInput {
	out := make([]pulumi.StringInput, 0, len(subs))
	for _, s := range subs {
		out = append(out, s.ID())
	}
	return out
}

func NewVpc(ctx *pulumi.Context, name string, args *VpcArgs, opts ...pulumi.ResourceOption) (*Vpc, error) {
	if args == nil {
		return nil, fmt.Errorf("args must not be nil")
	}
	if err := args.validate(); err != nil {
		return nil, err
	}

	isShort := boolOr(args.IsShortSubnetName, true)
	singleNat := boolOr(args.SingleNatGateway, true)
	createNat := boolOr(args.CreateNatGateway, true)
	logRetention := intOr(args.LogGroupRetentionDays, 30)
	resolverType := args.ResolverQueryLogDestinationType
	if resolverType == "" {
		resolverType = "cloudwatch"
	}
	resolverRetention := intOr(args.ResolverQueryLogRetentionDays, 30)

	component := &Vpc{}
	if err := ctx.RegisterComponentResource("acme:vpc:Vpc", name, component, opts...); err != nil {
		return nil, err
	}
	parent := pulumi.Parent(component)

	b := buildCtx{
		ctx:      ctx,
		labels:   args.Labels,
		baseTags: toStringMap(args.Tags),
		tagger:   args.Tagger,
		parent:   parent,
	}

	azResult, err := aws.GetAvailabilityZones(ctx, &aws.GetAvailabilityZonesArgs{
		State: pulumi.StringRef("available"),
	})
	if err != nil {
		return nil, err
	}
	azNames := azResult.Names

	createSecPublic := len(args.SecundaryPublicCidrs) > 0 && args.EnableSecondaryCidr
	createSecPrivate := len(args.SecundaryPrivateCidrs) > 0 && args.EnableSecondaryCidr
	createSecDB := len(args.SecundaryDbCidrs) > 0 && args.EnableSecondaryCidr
	createData := len(args.DataCidrs) > 0
	createTgw := len(args.TgwCidrs) > 0
	createSecTgw := len(args.SecundaryTgwCidrs) > 0 && args.EnableSecondaryCidr && createTgw
	EnablePrivateLink := len(args.InterfaceVpcEndpoints) > 0

	core, err := newVpcCore(b, name, vpcCoreArgs{
		cidrBlock:                       args.VpcCidr,
		ipv6Enabled:                     false,
		instanceTenancy:                 "default",
		dnsHostnamesEnabled:             true,
		dnsSupportEnabled:               true,
		internetGatewayEnabled:          true,
		enableFlowLogs:                  args.EnableFlowLogs,
		logGroupRetentionDays:           logRetention,
		enableSecundaryCidr:             args.EnableSecondaryCidr,
		secundaryCidrBlock:              args.SecondaryCidrBlock,
		enableResolverQueryLogs:         args.EnableResolverQueryLogs,
		resolverQueryLogDestinationType: resolverType,
		resolverQueryLogRetainInDays:    resolverRetention,
		resolverQueryLogS3LifecycleDays: 180,
		enableRoute53ProfileAssociation: args.EnableRoute53ProfileAssociation,
		route53ProfileID:                args.Route53ProfileID,
	})
	if err != nil {
		return nil, err
	}

	subnetName := func(short, full string) string {
		if isShort {
			return short
		}
		return full
	}

	mkSubnet := func(res, subName string, cidrs, azIDs []string, extra map[string]string, dbGroup bool) (*subnetGroup, error) {
		return newSubnetGroup(b, res, subnetArgs{
			name:                   subName,
			vpcID:                  core.id,
			ipv4Cidrs:              cidrs,
			useAvailabilityZonesID: args.UseAvailabilityZoneID,
			availabilityZonesIDs:   azIDs,
			azNames:                azNames,
			dbSubnetGroupEnabled:   dbGroup,
			extraTags:              toStringMap(extra),
		})
	}

	azIDs := args.AvailabilityZoneIDs

	public, err := mkSubnet(name+"-public", subnetName("public", "snet-public"), args.PublicCidrs, azIDs, args.PublicSubnetTags, false)
	if err != nil {
		return nil, err
	}
	var secPublic *subnetGroup
	if createSecPublic {
		secPublic, err = mkSubnet(name+"-sec-public", "sec-public", args.SecundaryPublicCidrs, azIDs, args.SecPublicSubnetTags, false)
		if err != nil {
			return nil, err
		}
	}
	publicSubnetAll := public.subnets
	publicIDsForNacl := public.ids
	if secPublic != nil {
		publicSubnetAll = append(append([]*ec2.Subnet{}, public.subnets...), secPublic.subnets...)
		publicIDsForNacl = concatStringArrays(public.ids, secPublic.ids)
	}
	if _, err := newNacl(b, name+"-nacl-public", naclArgs{
		name: "nacl-public", subnetIDs: publicIDsForNacl, vpcID: core.id,
		ingressRules: naclOr(args.PublicNaclIngress), egressRules: naclOr(args.PublicNaclEgress),
	}); err != nil {
		return nil, err
	}

	natEnabled := createNat && !args.EnableCentralizedEgress
	var natSingle, natPerAz *natgws
	if singleNat {
		natSingle, err = NewNatGateways(b, name+"-ngw-single", natgwArgs{
			createNatGateway: natEnabled,
			subnetIDs:        []pulumi.StringInput{public.subnets[0].ID()},
			azNames:          firstN(azNames, 1),
		})
		if err != nil {
			return nil, err
		}
	} else {
		natPerAz, err = NewNatGateways(b, name+"-ngw-per-az", natgwArgs{
			createNatGateway: natEnabled,
			subnetIDs:        subnetIDInputs(public.subnets),
			azNames:          azNames,
		})
		if err != nil {
			return nil, err
		}
	}

	publicRT, err := newRouteTable(b, name+"-rt-public", routeTableArgs{
		name: "rt-public", vpcID: core.id, subnetsIDs: subnetIDInputs(publicSubnetAll),
		ipv4Routes: []Route{defaultInternetRoute(core, args.PublicTableRoutes)},
	})
	if err != nil {
		return nil, err
	}

	private, err := mkSubnet(name+"-private", subnetName("private", "snet-private"), args.PrivateCidrs, azIDs, args.PrivateSubnetTags, false)
	if err != nil {
		return nil, err
	}
	var secPrivate *subnetGroup
	if createSecPrivate {
		secPrivate, err = mkSubnet(name+"-sec-private", "sec-private", args.SecundaryPrivateCidrs, azIDs, args.SecPrivateSubnetTags, false)
		if err != nil {
			return nil, err
		}
	}
	privateSubnetsAll := private.subnets
	privateIDsForNacl := private.ids
	if secPrivate != nil {
		privateSubnetsAll = append(append([]*ec2.Subnet{}, private.subnets...), secPrivate.subnets...)
		privateIDsForNacl = concatStringArrays(private.ids, secPrivate.ids)
	}
	if _, err := newNacl(b, name+"-nacl-private", naclArgs{
		name: "nacl-private", subnetIDs: privateIDsForNacl, vpcID: core.id,
		ingressRules: naclOr(args.PrivateNaclIngress), egressRules: naclOr(args.PrivateNaclEgress),
	}); err != nil {
		return nil, err
	}

	var privateRouteTableIDs []pulumi.StringInput
	createPrivateSingle := args.EnableCentralizedEgress || (singleNat && !args.EnableCentralizedEgress)
	if createPrivateSingle {
		var routes []Route
		if args.EnableCentralizedEgress {
			routes = []Route{applyExtra(Route{
				DestinationCidrBlock: "0.0.0.0/0",
				TransitGatewayId:     pulumi.String(args.TransitGatewayID),
			}, args.PrivateTableRoutes)}
		} else if createNat && natSingle != nil && len(natSingle.gateways) > 0 {
			routes = []Route{applyExtra(Route{
				DestinationCidrBlock: "0.0.0.0/0",
				NatGatewayId:         natSingle.gateways[0].ID(),
			}, args.PrivateTableRoutes)}
		}
		rt, err := newRouteTable(b, name+"-rt-private", routeTableArgs{
			name: "rt-private", vpcID: core.id, subnetsIDs: subnetIDInputs(privateSubnetsAll), ipv4Routes: routes,
		})
		if err != nil {
			return nil, err
		}
		privateRouteTableIDs = []pulumi.StringInput{rt.id}
	} else {
		// One route table per private subnet, each pointing to the NAT Gateway
		// in its own AZ. Scales to any number of AZs/subnets. Secondary-CIDR
		// private subnets reuse the AZ (and NAT) of their positional peer.
		natCount := 0
		if createNat && natPerAz != nil {
			natCount = len(natPerAz.gateways)
		}

		type rtSubnet struct {
			subnet *ec2.Subnet
			azIdx  int
			label  string
		}
		var ordered []rtSubnet
		for i, s := range private.subnets {
			ordered = append(ordered, rtSubnet{s, i, fmt.Sprintf("%d", i)})
		}
		if secPrivate != nil {
			for i, s := range secPrivate.subnets {
				ordered = append(ordered, rtSubnet{s, i, fmt.Sprintf("sec-%d", i)})
			}
		}

		privateRouteTableIDs = make([]pulumi.StringInput, 0, len(ordered))
		for _, rs := range ordered {
			var routes []Route
			if natCount > 0 {
				ngw := natPerAz.gateways[rs.azIdx%natCount]
				routes = []Route{applyExtra(Route{
					DestinationCidrBlock: "0.0.0.0/0",
					NatGatewayId:         ngw.ID(),
				}, args.PrivateTableRoutes)}
			}
			rt, err := newRouteTable(b, fmt.Sprintf("%s-rt-private-%s", name, rs.label), routeTableArgs{
				name:       fmt.Sprintf("rt-private-%s", rs.label),
				vpcID:      core.id,
				subnetsIDs: []pulumi.StringInput{rs.subnet.ID()},
				azNames:    azNamesFrom(azNames, rs.azIdx),
				ipv4Routes: routes,
			})
			if err != nil {
				return nil, err
			}
			privateRouteTableIDs = append(privateRouteTableIDs, rt.id)
		}
	}

	var db, secDB *subnetGroup
	var dataRT *routeTable
	var dataRouteTableIDPtr pulumi.StringInput
	if createData {
		db, err = mkSubnet(name+"-db", subnetName("db", "snet-db"), args.DataCidrs, azIDs, nil, args.DbSubnetGroupEnabled)
		if err != nil {
			return nil, err
		}
		if createSecDB {
			secDB, err = mkSubnet(name+"-sec-db", "sec-db", args.SecundaryDbCidrs, azIDs, nil, args.DbSubnetGroupEnabled)
			if err != nil {
				return nil, err
			}
		}
		dbSubnetsAll := db.subnets
		dbIDsForNacl := db.ids
		if secDB != nil {
			dbSubnetsAll = append(append([]*ec2.Subnet{}, db.subnets...), secDB.subnets...)
			dbIDsForNacl = concatStringArrays(db.ids, secDB.ids)
		}

		if _, err := newNacl(b, name+"-nacl-db", naclArgs{
			name: "nacl-db", subnetIDs: dbIDsForNacl, vpcID: core.id,
			ingressRules: naclOr(args.DataNaclIngress), egressRules: naclOr(args.DataNaclEgress),
		}); err != nil {
			return nil, err
		}
		var dataRoutes []Route
		if args.EnableCentralizedEgress && args.EnableCentralizedEgressDb {
			dataRoutes = []Route{applyExtra(Route{
				DestinationCidrBlock: "0.0.0.0/0",
				TransitGatewayId:     pulumi.String(args.TransitGatewayID),
			}, args.DataTableRoutes)}
		}
		dataRT, err = newRouteTable(b, name+"-rt-db", routeTableArgs{
			name: "rt-db", vpcID: core.id, subnetsIDs: subnetIDInputs(dbSubnetsAll), ipv4Routes: dataRoutes,
		})
		if err != nil {
			return nil, err
		}
		dataRouteTableIDPtr = dataRT.id
	}

	// Transit Gateway tier: one subnet per AZ dedicated to the TGW attachment.
	// When present, the attachment lives in these subnets instead of the
	// private ones. These subnets get their own NACL and a route table per AZ
	// (no default route by default; traffic to the TGW is governed by the
	// attachment and the TGW route tables).
	var tgw, secTgw *subnetGroup
	var tgwRouteTableIDs []pulumi.StringInput
	if createTgw {
		tgw, err = mkSubnet(name+"-tgw", subnetName("tgw", "snet-tgw"), args.TgwCidrs, azIDs, args.TgwSubnetTags, false)
		if err != nil {
			return nil, err
		}
		if createSecTgw {
			secTgw, err = mkSubnet(name+"-sec-tgw", "sec-tgw", args.SecundaryTgwCidrs, azIDs, args.SecTgwSubnetTags, false)
			if err != nil {
				return nil, err
			}
		}
		tgwIDsForNacl := tgw.ids
		if secTgw != nil {
			tgwIDsForNacl = concatStringArrays(tgw.ids, secTgw.ids)
		}

		if _, err := newNacl(b, name+"-nacl-tgw", naclArgs{
			name: "nacl-tgw", subnetIDs: tgwIDsForNacl, vpcID: core.id,
			ingressRules: naclOr(args.TgwNaclIngress), egressRules: naclOr(args.TgwNaclEgress),
		}); err != nil {
			return nil, err
		}

		type rtSubnet struct {
			subnet *ec2.Subnet
			azIdx  int
			label  string
		}
		var ordered []rtSubnet
		for i, s := range tgw.subnets {
			ordered = append(ordered, rtSubnet{s, i, fmt.Sprintf("%d", i)})
		}
		if secTgw != nil {
			for i, s := range secTgw.subnets {
				ordered = append(ordered, rtSubnet{s, i, fmt.Sprintf("sec-%d", i)})
			}
		}
		tgwRouteTableIDs = make([]pulumi.StringInput, 0, len(ordered))
		for _, rs := range ordered {
			var routes []Route
			if len(args.TgwTableRoutes) > 0 {
				routes = []Route{applyExtra(Route{}, args.TgwTableRoutes)}
			}
			rt, err := newRouteTable(b, fmt.Sprintf("%s-rt-tgw-%s", name, rs.label), routeTableArgs{
				name:       fmt.Sprintf("rt-tgw-%s", rs.label),
				vpcID:      core.id,
				subnetsIDs: []pulumi.StringInput{rs.subnet.ID()},
				azNames:    azNamesFrom(azNames, rs.azIdx),
				ipv4Routes: routes,
			})
			if err != nil {
				return nil, err
			}
			tgwRouteTableIDs = append(tgwRouteTableIDs, rt.id)
		}
	}

	// Subnets used by the Transit Gateway attachment: the dedicated TGW tier
	// when present, otherwise the private subnets (backward compatible).
	tgwAttachSubnetIDs := private.ids
	if tgw != nil {
		tgwAttachSubnetIDs = tgw.ids
	}

	var privatelinkSGIDs pulumi.StringArrayInput = pulumi.StringArray{}
	if EnablePrivateLink {
		cidrBlocks := []string{args.VpcCidr}
		if args.EnableSecondaryCidr && args.SecondaryCidrBlock != "" {
			cidrBlocks = append(cidrBlocks, args.SecondaryCidrBlock)
		}
		sgRules := []SecurityGroupRule{
			{Number: 100, Self: true, FromPort: 0, ToPort: 0, Protocol: "-1", Description: "Open to self."},
			{Number: 101, CidrBlocks: cidrBlocks, FromPort: 0, ToPort: 0, Protocol: "-1", Description: "Open to vpc cidr."},
		}
		sg, err := newSecurityGroup(b, name+"-sg-privateLink", securityGroupArgs{
			enable: true, name: "privateLink", VpcID: core.id, revokeRulesOnDelete: false,
			ingressRules: sgRules, egressRules: sgRules,
		})
		if err != nil {
			return nil, err
		}
		privatelinkSGIDs = pulumi.StringArray{sg.id}
	}

	endpointRouteTableIDs := append([]pulumi.StringInput{}, privateRouteTableIDs...)
	endpointRouteTableIDs = append(endpointRouteTableIDs, publicRT.id)
	if dataRouteTableIDPtr != nil {
		endpointRouteTableIDs = append(endpointRouteTableIDs, dataRouteTableIDPtr)
	}
	endpointRouteTableIDs = append(endpointRouteTableIDs, tgwRouteTableIDs...)
	endpoints, err := newVPCEndpoints(b, name+"-endpoint", core.id, vpcEndpointArgs{
		gatewayEndpoints:   args.GatewayVpcEndpoints,
		interfaceEndpoints: args.InterfaceVpcEndpoints,
		routeTableIDs:      endpointRouteTableIDs,
		subnetIDs:          private.ids,
		securityGroupIDs:   privatelinkSGIDs,
		privateDnsEnabled:  true,
	})
	if err != nil {
		return nil, err
	}

	tgwCidrsOut := pulumi.StringArray{}.ToStringArrayOutput()
	if args.EnableTransitGatewayAttachment {
		if _, err := newTGWAttachment(b, name+"-tgw-attach", tgwAttachArgs{
			labels:               args.Labels,
			transitGatewayID:     pulumi.String(args.TransitGatewayID),
			subnetIDs:            tgwAttachSubnetIDs,
			vpcID:                core.id,
			transitGatewayCidrs:  args.TransitGatewayCidrs,
			addAllSubnets:        args.TransitGatewayAddRoutesAllSubnets,
			addPublicSubnets:     args.TransitGatewayAddRoutesPublicSubnets,
			addPrivateSubnets:    args.TransitGatewayAddRoutesPrivateSubnets,
			addDataSubnets:       args.TransitGatewayAddRoutesDataSubnets,
			publicRouteTableID:   publicRT.id,
			privateRouteTableIDs: privateRouteTableIDs,
			dataRouteTableID:     dataRouteTableIDPtr,
			tgwRouteTableIDs:     tgwRouteTableIDs,
		}); err != nil {
			return nil, err
		}
		cidrs := append([]string{}, args.TransitGatewayCidrs...)
		tgwCidrsOut = pulumi.ToStringArray(cidrs).ToStringArrayOutput()
	}

	if args.EnableSecondTransitGatewayAttachment {
		secondLabels := args.Labels
		if args.SecondTransitGatewayLabels != nil {
			secondLabels = *args.SecondTransitGatewayLabels
		}
		if _, err := newTGWAttachment(b, name+"-tgw-second-attach", tgwAttachArgs{
			labels:               secondLabels,
			transitGatewayID:     pulumi.String(args.SecondTransitGatewayID),
			subnetIDs:            tgwAttachSubnetIDs,
			vpcID:                core.id,
			transitGatewayCidrs:  args.SecondTransitGatewayCidrs,
			addAllSubnets:        args.SecondTransitGatewayAddRoutesAllSubnets,
			addPublicSubnets:     args.SecondTransitGatewayAddRoutesPublicSubnets,
			addPrivateSubnets:    args.SecondTransitGatewayAddRoutesPrivateSubnets,
			addDataSubnets:       args.SecondTransitGatewayAddRoutesDataSubnets,
			publicRouteTableID:   publicRT.id,
			privateRouteTableIDs: privateRouteTableIDs,
			dataRouteTableID:     dataRouteTableIDPtr,
			tgwRouteTableIDs:     tgwRouteTableIDs,
		}); err != nil {
			return nil, err
		}
	}

	component.VpcID = core.id
	component.CidrBlock = core.cidrBlock
	component.SecondaryCidrBlock = core.secondaryCidrBlock
	component.PublicSubnetsIDs = public.ids
	if secPublic != nil {
		component.SecPublicSubnetsIDs = secPublic.ids
	} else {
		component.SecPublicSubnetsIDs = pulumi.StringArray{}.ToStringArrayOutput()
	}
	component.PrivateSubnetsIDs = private.ids
	if secPrivate != nil {
		component.SecPrivateSubnetsIDs = secPrivate.ids
		component.AllPrivateSubnets = concatStringArrays(private.ids, secPrivate.ids)
	} else {
		component.SecPrivateSubnetsIDs = pulumi.StringArray{}.ToStringArrayOutput()
		component.AllPrivateSubnets = private.ids
	}
	if createData && db != nil {
		component.DataSubnetsIDs = db.ids
		component.DataSubnetGroup = pulumi.String(db.name).ToStringOutput()
	} else {
		component.DataSubnetsIDs = pulumi.StringArray{}.ToStringArrayOutput()
		component.DataSubnetGroup = pulumi.String("").ToStringOutput()
	}
	if secDB != nil {
		component.SecDataSubnetIDs = secDB.ids
	} else {
		component.SecDataSubnetIDs = pulumi.StringArray{}.ToStringArrayOutput()
	}
	if tgw != nil {
		component.TgwSubnetsIDs = tgw.ids
	} else {
		component.TgwSubnetsIDs = pulumi.StringArray{}.ToStringArrayOutput()
	}
	if secTgw != nil {
		component.SecTgwSubnetsIDs = secTgw.ids
	} else {
		component.SecTgwSubnetsIDs = pulumi.StringArray{}.ToStringArrayOutput()
	}
	component.GatewayEndpointServiceNames = endpoints.gatewayServiceNames
	component.GatewayEndpointIDs = endpoints.gatewayIDs
	component.InterfaceEndpointServiceNames = endpoints.interfaceServiceNames
	component.InterfaceEndpointIDs = endpoints.interfaceIDs
	component.TransitGatewayCidrs = tgwCidrsOut
	component.ResolverQueryLogConfigID = core.resolverQueryLogConfigID
	component.ResolverQueryLogConfigArn = core.resolverQueryLogConfigArn
	component.ResolverQueryLogGroupName = core.resolverQueryLogGroupName
	component.Route53ProfileAssociationID = core.route53ProfileAssociationID
	component.Route53ProfileAssociationArn = core.route53ProfileAssociationArn

	if err := ctx.RegisterResourceOutputs(component, pulumi.Map{
		"VpcId":            component.VpcID,
		"cidrBlock":        component.CidrBlock,
		"publicSubnetIds":  component.PublicSubnetsIDs,
		"privateSubnetIds": component.PrivateSubnetsIDs,
		"dataSubnetIds":    component.DataSubnetsIDs,
	}); err != nil {
		return nil, err
	}

	return component, nil

}

func defaultInternetRoute(core *vpcCore, extra map[string]string) Route {
	r := Route{DestinationCidrBlock: "0.0.0.0/0"}
	if core.igw != nil {
		r.GatewayId = core.igw.ID()
	}
	return applyExtra(r, extra)
}

func applyExtra(r Route, extra map[string]string) Route {
	for k, v := range extra {
		switch k {
		case "cidr_block", "destination_cidr_block":
			r.DestinationCidrBlock = v
		case "carrier_gateway_id":
			r.CarrierGatewayId = pulumi.String(v)
		case "egress_only_gateway_id":
			r.EgressOnlyGatewayId = pulumi.String(v)
		case "gateway_id":
			r.GatewayId = pulumi.String(v)
		case "local_gateway_id":
			r.LocalGatewayId = pulumi.String(v)
		case "nat_gateway_id":
			r.NatGatewayId = pulumi.String(v)
		case "network_interface_id":
			r.NetworkInterfaceId = pulumi.String(v)
		case "transit_gateway_id":
			r.TransitGatewayId = pulumi.String(v)
		case "vpc_endpoint_id":
			r.VpcEndpointId = pulumi.String(v)
		case "vpc_peering_connection_id":
			r.VpcPeeringConnectionId = pulumi.String(v)
		}
	}
	return r
}

func concatStringArrays(a, b pulumi.StringArrayOutput) pulumi.StringArrayOutput {
	return pulumi.All(a, b).ApplyT(func(vs []interface{}) []string {
		out := []string{}
		for _, v := range vs {
			if arr, ok := v.([]string); ok {
				out = append(out, arr...)
			}
		}
		return out
	}).(pulumi.StringArrayOutput)
}

func firstN(s []string, n int) []string {
	if len(s) < n {
		return s
	}
	return s[:n]
}

// azNamesFrom returns a single-element slice with the AZ name at idx, or an
// empty slice if idx is out of range. Used to derive the AZ letter for a
// route table that is associated with a single subnet.
func azNamesFrom(s []string, idx int) []string {
	if idx < 0 || idx >= len(s) {
		return nil
	}
	return []string{s[idx]}
}
