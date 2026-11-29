package main

import (
	"bytes"
	"testing"
)

var servicesPrices = &Prices{Source: "test prices", AsOf: "2026-10-20", Regions: map[string]map[string]float64{
	"us-east-1": {
		"codebuild|Linux:Reserved:x86-64.g1.small": 0.003, "appstream|stream.standard.medium": 0.1,
		"wsi|m5.large": 0.116, "ebs|EBS:VolumeUsage.gp3": 0.08, "ec2|t3.small": 0.0208, "ec2|c5.large": 0.085, "ec2|p5.48xlarge": 55.04,
		"ec2|i4i.metal": 10.982, "evs|EVSUsage": 0.92,
		"pcs|PCSController:Slurm:Small:RunningHours": 0.5825, "pcs|PCSAccountingUsage:Slurm:Small:RunningHours": 0.17,
		"pcs|PCSInstance:Slurm:StdNode:RunningHours": 0.08, "pcs|PCSInstance:Slurm:AdvNode:RunningHours": 0.64,
		"m2|m5.largeBluAgeRuntime": 0.31, "m2|m5.largeEnterpriseServer": 5.55,
		"medialive|INACTIVE_INPUT": 0.01, "medialive|INACTIVE_MULTIPLEX": 0.01, "ssm|IM-ResponsePlan-Months-Tier1": 7,
		"paycrypto|ActiveKeys": 1, "b2bi|PartnershipMonths": 8, "billingconductor|Proforma-Accounts": 8.25,
		"lightsail|LoadBalancerUsage": 0.024193548, "lightsail|DiskUsage": 0.1, "lightsail|UnusedStaticIP": 0.005,
		"lightsail|ContainerSvcUsage:Micro-0.25CPU-1GB": 0.01344086, "lightsail|Storage-BundleUsage:100GB": 3,
		"lightsail|CDN-BundleUsage:50GB": 2.5,
		"lightsail|BundleUsage:2GB":      0.01612, "lightsail|BundleUsage:4GB_win": 0.05913, "lightsail|BundleUsage:0.5GB_IPv6": 0.0047,
		"lightsail|DatabaseUsage:1GB_ha": 0.04032, "apiportal|APIGateway-APIPortal-DocumentationPortal-Months": 125,
		"apiportal|APIGateway-APIPortal-DiscoveryMinimum-Months": 40,
		"elb|LoadBalancer-Envoy":                                 0.0275, "medialive|INACTIVE_CHANNEL": 0.01,
		"quicksight|Amazon-Q-QS-Fee": 250, "twinmaker|IoTTwinMaker-Entities": 0.05,
		"appstreamfleet|stream.standard.medium:Windows": 0.1, "appstreamfleet|stream.standard.medium:Amazon Linux": 0.084,
		"appstreamfleet|StoppedInstance-fl": 0.025, "appstreamfleet|Storage-fl": 0.1, "ec2win|t3.small": 0.0392, "elb|Load Balancer": 0.025,
		"elb|Load Balancer-Application": 0.0225, "vpc|PublicIPv4:InUseAddress": 0.005,
	},
}}

// CodeBuild reserved fleets, AppStream image builders, WorkSpaces Core, Cloud9,
// Deadline, PCS, EVS, Mainframe Modernization, MediaLive idle charges, Incident
// Manager, Payment Cryptography, B2B Data Interchange, Billing Conductor,
// CloudFront flat-rate plans, End User Messaging, Lightsail, ELB for Envoy,
// MediaLive channels, AppStream fleets and Elastic Beanstalk environments.
func TestServicesRules(t *testing.T) {
	stacks, err := LoadInputs([]string{"testdata/services.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	stacks[0].Region = "us-east-1"
	var b bytes.Buffer
	NewReport(stacks, Estimate(stacks, servicesPrices), servicesPrices).WriteText(&b)
	golden(t, "services.yaml", b.String())
}

// A ruled type under a Condition that does not resolve has no line when it
// would be $0, and says "depends on Condition" when it would bill.
func TestUnresolvedCondition(t *testing.T) {
	p := &Prices{Source: "test prices", AsOf: "2026-10-20", Regions: map[string]map[string]float64{
		"us-east-1": {"vpc|VPCEncryptionControls-hours": 0.15},
	}}
	stacks, err := LoadInputs([]string{"testdata/conditions.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	stacks[0].Region = "us-east-1"
	var b bytes.Buffer
	NewReport(stacks, Estimate(stacks, p), p).WriteText(&b)
	golden(t, "conditions.yaml", b.String())
}
