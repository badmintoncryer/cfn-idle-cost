<p align="center">
  <img src="https://raw.githubusercontent.com/badmintoncryer/cfn-idle-cost/main/assets/logo.png" alt="cfn-idle-cost" width="104" height="104">
</p>

<h1 align="center">cfn-idle-cost</h1>

<p align="center">
  <strong>What your AWS CDK app costs with zero traffic.</strong>
</p>

<p align="center">
  <a href="https://github.com/badmintoncryer/cfn-idle-cost/actions/workflows/ci.yml"><img src="https://github.com/badmintoncryer/cfn-idle-cost/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://www.npmjs.com/package/cfn-idle-cost"><img src="https://img.shields.io/npm/v/cfn-idle-cost.svg" alt="npm version"></a>
  <a href="https://www.npmjs.com/package/cfn-idle-cost"><img src="https://img.shields.io/npm/dt/cfn-idle-cost.svg" alt="npm total downloads"></a>
</p>

<p align="center"><b>English</b> | <a href="https://github.com/badmintoncryer/cfn-idle-cost/blob/main/README.ja.md">日本語</a></p>

**For AWS CDK & CloudFormation.** Read `cdk.out` and print the monthly
**idle cost** of your app: what it costs even when nobody uses it. NAT
Gateways, load balancers, instances, databases, provisioned capacity and
storage, keys and secrets, grouped by stack and named by construct path.

```sh
cdk synth
npx cfn-idle-cost
```

```
ap-northeast-1 · 4 stacks · idle ≈ $382/mo

DataStack                                    $196/mo
  Aurora/writer                 ×0.5 ACU      $55  Serverless v2 minimum capacity
  Search                        ×1            $41  t3.small.search data nodes
  Search                        ×20 GB gp3  $2.93  EBS storage
  Db                            ×1            $36  db.t4g.micro postgres Multi-AZ
  Db                            ×20 GB gp3  $5.52  storage
  ...

NetworkStack                                  $69/mo
  Vpc/PublicSubnet1/NATGateway  ×1            $45  NAT Gateway
  Vpc/SsmEndpoint               ×2 AZ         $20  interface endpoint
  Vpc/PublicSubnet1/EIP         ×1          $3.65  public IPv4 address

? could not estimate: 1
  AppStack  ParamInstance  InstanceType is Parameter WorkerType

prices: bundled snapshot 2026-10-15 · on-demand list prices, 730 h/mo, USD, free tier ignored
```

It runs offline and needs no AWS credentials: prices come from a snapshot of
the public [AWS Bulk Price List](https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/using-the-aws-price-list-bulk-api.html)
bundled in the package and refreshed weekly. The same `cdk.out` always gives
the same numbers for a given version.

## Usage

```sh
npx cfn-idle-cost [flags] [cdk.out | template ...]
```

Inputs are `cdk.out` directories (default: `./cdk.out`, including Stages and
nested stacks) or CloudFormation templates (JSON or YAML).

| Flag | What it does |
|---|---|
| `--base <path>` | Compare against another `cdk.out` (or template), e.g. one synthesized from `main`, and print only what changes. See [In pull requests](#in-pull-requests). |
| `--format <f>` | `text` (default), `md` (a pull request comment), `json`, or `html`: a page to open in a browser, with the cost by category and a table you can sort and filter (`npx cfn-idle-cost --format html > idle-cost.html`). `html` does not support `--base` yet. Also `sarif`, see [Code scanning](#code-scanning). |
| `--sarif-min <usd>` | With `--format sarif`: report only resources that idle at `usd` per month or more. |
| `--max <usd>` | Exit `3` if the total idle cost is over `usd` per month. |
| `--max <Stage>=<usd>` | Exit `3` if the idle cost of one CDK Stage (all its stacks, in every region) is over `usd` per month. Repeatable, and can be combined with the overall `--max`, e.g. `--max Dev=100 --max Prod=2000`. `(app)` is the stacks outside any Stage. When the inputs have Stages, the report also prints a subtotal per Stage. |
| `--max-increase <usd>` | With `--base`: exit `3` if the idle cost grows by more than `usd` per month. |
| `--compare-regions <r1,r2,...>` | Price the same stacks in each region, as if all of them were deployed there, and print the totals side by side with the resources whose price differs most (`?` where a resource can't be estimated in that region, e.g. a type not offered there). The first region is the reference. `text` or `md`; not with `--base`, `--live` or the budget flags. |
| `--region <r>` | Region for stacks that have none: env-agnostic CDK stacks and plain templates. Stacks with an `env` keep their own region. Without it, such stacks are an error. |
| `--parameter [Stack:]Key=Value` | Value of a template parameter, for every stack that has it or only `Stack`. Repeat it for more. Parameters without one use their `Default`. |
| `--os <Key>=<linux\|windows>` | The OS of the instances whose `ImageId` doesn't say it, where `Key` is an AMI ID, an SSM parameter path, a logical ID or a construct path, e.g. `--os ami-0abc12=windows`. Repeatable. See [Assumptions](#assumptions). |
| `--assume none` | Leave the lines that rest on an assumption (marked `≈`) out of the total and list them under `? could not estimate`, for a total with no guesses. Default `defaults`: count them. |
| `--hours <n>` | Price hour-based charges (instances, NAT Gateways, load balancers, …) for `n` hours a month instead of 730, for environments that only run part of the time: `220` is weekdays 8:00–18:00. Monthly fees and storage stay whole. |
| `--suggest` | Show cheaper settings the template could use and what each saves. See [Cheaper settings](#cheaper-settings). Not with `--base`. |
| `--live` | Fetch current prices from the [Price List Query API](https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/using-price-list-query-api.html) instead of the bundled snapshot. Needs AWS credentials with `pricing:GetProducts`. |
| `--pricing reserved-1y` | Price EC2, RDS, ElastiCache, OpenSearch Service, Redshift and MemoryDB instances at the 1-year, no-upfront, standard Reserved Instance rate, to see the idle cost you would commit to. Those lines say `1-yr RI`; everything else stays on-demand. Uses the bundled snapshot only (not with `--live`). Default `on-demand`. |
| `--discount <pct>` | Take `pct` percent off every price, for an Enterprise Discount Program or other private pricing, e.g. `--discount 10`. The footer says which discounts were taken. |
| `--discount <Service>=<pct>` | Take `pct` percent off the resources of one CloudFormation service instead (`RDS` for `AWS::RDS::*`), e.g. `--discount EC2=30`. Repeatable, and overrides the overall one for that service. Suggested savings are discounted the same way. |
| `--version` | Print the version, the date of the bundled prices, and when each hand-kept table (support calendars, list prices not in the Price List) was last checked. |

Exit codes: `0` success (even when some resources could not be estimated), `1`
error, `2` usage error (including a stack without a region), `3` over `--max`
or `--max-increase`. When a budget flag is set and some resources could not be
estimated, a warning says the real idle cost may be higher. `--max` does not
fail on them, but `--max-increase` does when the pull request adds a resource
that can't be estimated or makes one unresolvable, since its increase can't be
checked. Resources under `? no rule` are in the warning but never fail a budget.

## With a CloudFormation template

No CDK app is needed: pass the template files instead of `cdk.out`. A plain
template names no region, so give one with `--region`:

```sh
npx cfn-idle-cost --region ap-northeast-1 template.yaml
```

```
ap-northeast-1 · 1 stack · idle ≈ $87/mo

template                  $87/mo
  Nat       ×1            $45  NAT Gateway
  Database  ×1            $36  db.t4g.micro postgres Multi-AZ (default of InstanceClass)
  Database  ×20 GB gp3  $5.52  storage (default of InstanceClass)
```

- Each template is one stack, named after its file without the extension
  (`template` above). Lines show the logical ID.
- Parameters use their `Default`. Give other values with `--parameter`, for
  every template that has the parameter or for one of them:
  `--parameter InstanceClass=db.t4g.small` or
  `--parameter template:InstanceClass=db.t4g.small`. A parameter with no
  `Default` and no `--parameter` leaves what depends on it unestimated.
- Pass several templates to price them together:
  `npx cfn-idle-cost --region ap-northeast-1 network.yaml app.yaml`.
- `--suggest`, `--format`, `--max` and the other flags work as with `cdk.out`.

To compare two versions of a template, keep the same file name on both sides,
since resources are matched by stack name (the file name) and logical ID:

```sh
mkdir -p base && git show main:template.yaml > base/template.yaml
npx cfn-idle-cost --region ap-northeast-1 --base base/template.yaml template.yaml
```

```
ap-northeast-1 · idle ≈ $87 → $66/mo (-$21)

  ~ template  Database  $42 → $21  -$21  db.t4g.micro postgres Multi-AZ (default of InstanceClass) + 1 more → db.t4g.micro postgres Single-AZ (default of InstanceClass) + 1 more
```

The [GitHub Action](#in-pull-requests) takes templates the same way, with no
Node.js or synth step (`base` is one template):

```yaml
    steps:
      - uses: actions/checkout@v7
        with: { path: head }
      - uses: actions/checkout@v7
        with: { path: base, ref: "${{ github.base_ref }}" }
      - uses: badmintoncryer/cfn-idle-cost@v1
        with:
          base: base/template.yaml
          path: head/template.yaml
          max-increase: 50
          args: --region ap-northeast-1
```

## At `cdk synth`

The npm package also has a CDK
[validation plugin](https://docs.aws.amazon.com/cdk/v2/guide/policy-validation-synthesis.html),
so the idle cost shows up at every `cdk synth`, with no CI to set up:

```ts
import { IdleCost } from 'cfn-idle-cost';

const app = new App();
// ... your stacks
IdleCost.apply(app, { max: 200, warnAbove: 20 });
```

- `max`: fail the synth when the total idle cost is over this many USD a month.
- `warnAbove`: report each resource that idles at this many USD a month or
  more as a warning, at its construct.
- `region`: region for env-agnostic stacks (default `CDK_DEFAULT_REGION`, then `AWS_REGION`).
- `args`: more flags, e.g. `['--parameter', 'Env=prod']`.

`IdleCost.apply` needs an aws-cdk-lib with `Validations`; on older versions pass
`new IdleCostValidation({ ... })` in `new App({ policyValidationBeta1: [...] })`.
The plugin sees each stack's template, so resources in nested stacks are not
counted at synth; run the CLI on `cdk.out` for those.

## In pull requests

`--base` shows what a change does to the idle cost:

```sh
npx cfn-idle-cost --base cdk.out.main cdk.out
```

```
ap-northeast-1 · idle ≈ $382 → $682/mo (+$300)

  ~ DataStack     Db                              $42 →  $322   +$280  db.t4g.micro postgres Multi-AZ + 1 more → db.t4g.large postgres Multi-AZ + 1 more
  + NetworkStack  Vpc/PublicSubnet2/NATGateway  $0.00 →   $45    +$45  NAT Gateway
  - DataStack     Stream                          $28 → $0.00    -$28  provisioned shards
  + NetworkStack  Vpc/PublicSubnet2/EIP         $0.00 → $3.65  +$3.65  public IPv4 address
```

Resources are matched by stack name and logical ID. Each line is the whole
resource, named by its most expensive charge; `+ 1 more` says the amount also
includes other charges, such as the storage of a database. A resource that becomes
(or stops being) unresolvable shows `?`, and is left out of both totals, so it
never reads as a saving; the heading then says how many changes could not be
estimated.

In GitHub Actions, synthesize both sides, post the Markdown as a comment, and
fail the check when the increase is over budget:

```yaml
name: idle-cost
on: pull_request
permissions: { contents: read, pull-requests: write }
jobs:
  idle-cost:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with: { path: head }
      - uses: actions/checkout@v7
        with: { path: base, ref: "${{ github.base_ref }}" }
      - uses: actions/setup-node@v7
        with: { node-version: 22 }
      - run: npm ci && npx cdk synth -q
        working-directory: head
      - run: npm ci && npx cdk synth -q
        working-directory: base
      - uses: badmintoncryer/cfn-idle-cost@v1
        with: { base: base/cdk.out, path: head/cdk.out, max-increase: 50 }
```

The action posts one comment and updates it on every push, writes the same
Markdown to the job summary, and fails the job when a budget is exceeded. On
pull requests from forks and Dependabot the token is read-only, so it only
warns that it could not comment. It needs a Linux or macOS runner: the npm
packages have no Windows binary yet.

| Input | What it does |
|---|---|
| `path` | `cdk.out` or templates (space-separated) of the pull request. Default `cdk.out`. |
| `base` | `cdk.out` or template of the base branch. Without it, the comment shows the total idle cost. |
| `max`, `max-increase` | Same as the flags. |
| `args` | More flags, e.g. `--region us-east-1 --parameter Env=prod`. |
| `comment` | `false` to skip the comment. Default `true`. |
| `github-token` | Token used to comment. Default `github.token`. |

`@v1` runs the latest 1.x release; `@v1.0.0` pins that version.

`cdk synth` reads context from `cdk.context.json`; commit it, or the synth
needs AWS credentials for lookups.

### Code scanning

`--format sarif` writes the resources that idle at `--sarif-min` dollars a
month or more (default: every one that costs anything) as
[SARIF](https://docs.github.com/en/code-security/code-scanning/integrating-with-code-scanning/sarif-support-for-code-scanning),
at the line of their logical ID in the template, plus notes for the ones that
could not be estimated or are not counted yet. Upload it to GitHub code scanning:

```yaml
      - run: npx cdk synth
      - run: npx cfn-idle-cost --format sarif --sarif-min 10 > idle-cost.sarif
      - uses: github/codeql-action/upload-sarif@v3
        with:
          sarif_file: idle-cost.sarif
          category: idle-cost
```

The locations point at `cdk.out`, so code scanning shows the alerts but can
link to the file only if `cdk.out` is in the repository.

## Cheaper settings

`--suggest` adds, under a line, a setting that would cost less and what it
saves a month, priced from the same snapshot. The total stays the current
cost.

```
  Server      ×1              $74  ≈ m5.large on-demand (Linux assumed)
                                 → -$15/mo: m6g.large (Graviton), if the AMI and software run on arm64
  Server      ×100 GB gp2     $10  EBS gp2 storage
                                 → -$2.10/mo: gp3
  NatB        ×1              $34  NAT Gateway
                                 → -$37/mo: one NAT Gateway for the VPC instead of 2 (CDK natGateways: 1); egress then depends on one AZ

→ 3 suggestions save $54/mo
```

| Suggestion | When |
|---|---|
| gp3 | EBS gp2 volumes (instances, launch templates, `AWS::EC2::Volume`), with the IOPS and throughput gp2 gives the size as its baseline |
| gp3 for RDS | gp2 storage of RDS instances, priced the same way, only where gp3 costs less. RDS mostly prices gp3 per GB like gp2, so this shows in few regions (in the current snapshot, Multi-AZ in ap-northeast-2) |
| Graviton | x86 types of EC2 instances and Auto Scaling groups, EKS node groups, RDS (Aurora too), ElastiCache and OpenSearch, when the Graviton type of the same size exists in the region and costs less. For EC2 the AMI and software have to run on arm64 |
| ARM64 Fargate | x86 Linux tasks of ECS services, if the image is built for arm64 |
| One NAT Gateway per VPC | the second and later public NAT Gateways of a VPC (and their Elastic IPs in the template). Egress of every AZ then goes through one, so it suits development stacks |
| Single-AZ database | Multi-AZ RDS instances (not Aurora, not Multi-AZ DB clusters): the instance and its storage priced as Single-AZ. No standby, so it suits development stacks |
| One-AZ interface endpoint | interface VPC endpoints in two or more subnets. Clients in the other AZs then cross AZs to reach it, so it suits development stacks |

In `--format md` they are listed under the breakdown, in `json` each item has
`suggestion` and `saving`, and in `html` they are under their lines.

## What is counted

Only charges that run with zero traffic: hourly resources, fixed monthly fees,
and provisioned storage billed whether you use it or not.

| Resource | Counted |
|---|---|
| `AWS::EC2::NatGateway` | hourly |
| `AWS::EC2::EIP` | public IPv4 address |
| `AWS::EC2::VPCEndpoint` | Interface: hourly × subnets (AZs). Gateway Load Balancer and Resource: hourly. Gateway and ServiceNetwork: free (VPC Lattice bills the services and resources in the network) |
| `AWS::ElasticLoadBalancingV2::LoadBalancer` | ALB / NLB / GWLB hourly, plus one public IPv4 per subnet when internet-facing (none for `dualstack-without-public-ipv4`) |
| `AWS::ElasticLoadBalancing::LoadBalancer` | Classic Load Balancer hourly |
| `AWS::EC2::Instance` | instance hourly (Linux, or Windows with the license included; see [Assumptions](#assumptions) for how the OS is read), EBS volumes in `BlockDeviceMappings`, the public IPv4 it gets at launch |
| `AWS::EC2::Host` | Dedicated Host hourly for the family in `InstanceFamily` or `InstanceType`, billed from allocation whether instances run on it or not. Hosts on an Outpost are not estimated |
| `AWS::AutoScaling::AutoScalingGroup` | instance hourly × `DesiredCapacity` (or `MinSize`), EBS volumes and public IPv4 at launch, from its launch template or launch configuration. With a `MixedInstancesPolicy`: only the On-Demand part (`OnDemandBaseCapacity`, then `OnDemandPercentageAboveBaseCapacity` of the rest, rounded up) at the first override's type, and the Spot part at that type's Spot saving (see [Assumptions](#assumptions)); EBS and IPv4 are for all instances |
| `AWS::EC2::Volume` | size, gp3 IOPS / throughput above 3000 / 125 MiB/s, io1 / io2 IOPS |
| `AWS::RDS::DBInstance` | instance hourly (Single-AZ / Multi-AZ; MySQL, PostgreSQL, MariaDB, Oracle and SQL Server by license model), allocated storage (a read replica's from its source, plus `AdditionalStorageVolumes`), provisioned IOPS and throughput above the gp3 baseline. Aurora: provisioned instances, or Serverless v2 minimum ACU (I/O-Optimized aware). RDS Extended Support per vCPU (Multi-AZ standby included) or per minimum ACU when `EngineVersion` (the cluster's, for Aurora) is past the end of standard support on the date of the prices, at the year 1-2 or year 3 rate; Database Insights per vCPU or minimum ACU when `DatabaseInsightsMode` is `advanced` |
| `AWS::RDS::DBCluster` (Multi-AZ DB cluster) | cluster hourly (writer and two readable standbys), allocated storage and provisioned IOPS (gp3 IOPS and throughput not supported yet), RDS Extended Support for the three instances like a DB instance |
| `AWS::OpenSearchService::Domain`, `AWS::Elasticsearch::Domain` | data, dedicated master, UltraWarm and coordinator (`NodeOptions`) nodes, EBS storage / IOPS / throughput |
| `AWS::ElastiCache::CacheCluster`, `ReplicationGroup` | node hourly × nodes |
| `AWS::ElastiCache::ServerlessCache` | minimum data storage (1 GB, 100 MB for Valkey, or your `CacheUsageLimits` minimum), and the `ECPUPerSecond` minimum when set |
| `AWS::DynamoDB::Table` | provisioned RCU / WCU, including GSIs (Standard and Standard-IA) |
| `AWS::DynamoDB::GlobalTable` | provisioned RCU and the auto scaling minimum WCU of every replica, including GSIs (replicated WCU with two or more replicas), each priced in its own region. See [Assumptions](#assumptions) |
| `AWS::Kinesis::Stream` | provisioned shard hours (and extended retention over 24 hours), or the on-demand stream hour |
| `AWS::ECS::Service` (Fargate) | vCPU, memory, ephemeral storage above 20 GB and public IPv4 (`AssignPublicIp: ENABLED`) × `DesiredCount` (x86 and ARM Linux, and Windows with its OS license per vCPU). With a capacity provider strategy, only the FARGATE share is priced: `Base` first, then the rest by `Weight`, rounded up since ECS doesn't document how it rounds. Fargate Spot tasks are not counted, and tasks on other providers are counted through their Auto Scaling groups |
| `AWS::EFS::FileSystem` | provisioned throughput |
| `AWS::FSx::FileSystem` | storage and throughput capacity for Windows, Lustre, OpenZFS and ONTAP, SSD IOPS above the included 3 per GB (the ONTAP capacity pool is pay-per-use). Intelligent-Tiering Lustre: throughput capacity and a provisioned SSD read cache (its storage is pay-per-use) |
| `AWS::KMS::Key`, `AWS::KMS::ReplicaKey` | $1 per key. With `EnableKeyRotation`, a `↗` line under it says the key costs $3/mo after its first two rotations (2 years by default); the total uses today's $1 |
| `AWS::SecretsManager::Secret` | per secret, and per replica in its own region |
| `AWS::Route53::HostedZone` | per hosted zone |
| `AWS::EKS::Cluster` | cluster hourly, plus the extended support fee when `Version` is past the end of standard support on the date of the prices (the snapshot date, or today with `--live`) |
| `AWS::EKS::Nodegroup` | instance hourly × `DesiredSize` (or `MinSize`), on-demand, one instance type. Windows AMI types are priced at Windows license-included rates. Node volumes: `DiskSize` (20 GB, 50 GB for Windows) as gp3, marked `≈` since EKS doesn't document their type; with a launch template, its `BlockDeviceMappings` and the AMI's root volume (20 GB, `≈`) |
| `AWS::NetworkFirewall::Firewall` | endpoint hourly × subnets, plus Advanced Inspection hourly × subnets when its firewall policy (in the same template) has a TLS inspection configuration |
| `AWS::WAFv2::WebACL` | web ACL, its rules, the rules of the rule groups in the same template it references, and the monthly fee of the Bot Control, Account Takeover Prevention and Anti-DDoS AWS managed rule groups (their request fees not counted) |
| `AWS::CloudWatch::Alarm`, `CompositeAlarm` | per alarm metric (standard or high resolution; an anomaly detection band adds two), per composite alarm |
| `AWS::Lambda::Alias`, `AWS::Lambda::Version` | provisioned concurrency × function memory (x86 and ARM). Versions: the SnapStart cache per GB of memory, for a non-Java function in the same template |
| `AWS::Lambda::CapacityProvider` | Lambda Managed Instances: EC2 hourly (Linux) plus the management fee × the instances the functions that use it need at least. See [Assumptions](#assumptions). Needs `AllowedInstanceTypes` with one type |
| `AWS::CloudWatch::Dashboard` | $3 per dashboard (the list price; dashboards are not in the Price List) |
| `AWS::EC2::TransitGatewayAttachment`, `TransitGatewayVpcAttachment`, `TransitGatewayPeeringAttachment`, `TransitGatewayConnect` | attachment hourly |
| `AWS::EC2::TransitGatewayNetworkFunctionAttachment` | Gateway Load Balancer network functions: the attachment hourly at the standard attachment rate, plus a Gateway Load Balancer endpoint hourly × `AvailabilityZones`. AWS Network Firewall attachments are billed to the firewall owner and are not estimated |
| `AWS::EC2::VPNConnection` | connection hourly (the higher rate with `TunnelBandwidth: large`, the lower site rate on a VPN concentrator), plus the Transit Gateway VPN attachment |
| `AWS::EC2::ClientVpnTargetNetworkAssociation` | association hourly |
| `AWS::Route53Resolver::ResolverEndpoint` | hourly × IP addresses |
| `AWS::GlobalAccelerator::Accelerator` | fixed hourly fee |
| `AWS::DocDB::DBInstance`, `AWS::Neptune::DBInstance` | instance hourly (I/O-Optimized aware), or the cluster's serverless minimum capacity |
| `AWS::MSK::Cluster` | broker hourly, broker storage, storage throughput above 250 MiB/s (Standard and Express brokers) |
| `AWS::MSK::ServerlessCluster` | cluster hourly (partitions not counted) |
| `AWS::Redshift::Cluster` | node hourly × nodes |
| `AWS::DAX::Cluster` | node hourly × replication factor |
| `AWS::AmazonMQ::Broker` | broker hourly (ActiveMQ and RabbitMQ, single or multi-AZ) |
| `AWS::Transfer::Server` | hourly per protocol |
| `AWS::AppRunner::Service` | memory of the minimum provisioned instances |
| `AWS::RDS::DBProxy` | per vCPU of the target instances (at least 2 per instance), or per ACU of Serverless v2 targets at their minimum (targets must be in the same template) |
| `AWS::OpenSearchServerless::Collection` | minimum indexing and search OCUs (1 + 1 with standby replicas, 0.5 + 0.5 without), once per KMS key in a stack, since collections outside a group share OCUs when they use the same key. Vector search collections get their own OCUs. The key comes from `EncryptionConfig`, or from an encryption `SecurityPolicy` in the template whose rules match the collection name; otherwise the AWS owned key is assumed. Collections in a collection group in the same template are billed on the group; in another group, they are not estimated |
| `AWS::MemoryDB::Cluster` | node hourly × shards × (1 + replicas) (Redis and Valkey) |
| `AWS::SageMaker::Endpoint` | instance hourly × `InitialInstanceCount` per production variant, or × `ManagedInstanceScaling.MinInstanceCount` when it is not set (endpoints that host inference components). Serverless variants: $0 idle |
| `AWS::CodePipeline::Pipeline` | per active V1 pipeline (V2 pipelines bill per minute: $0 idle) |
| `AWS::ApiGateway::Stage` | cache cluster hourly by `CacheClusterSize` when `CacheClusterEnabled` |
| `AWS::APIPortal::Portal` | monthly fee per documentation portal (APIs beyond the included 400 not counted) |
| `AWS::APIPortal::DiscoveryEnablement` | API discovery monthly minimum, once per stack; $0 when the template also has a documentation portal, which waives it (discovered APIs beyond 400 not counted) |
| `AWS::DirectoryService::MicrosoftAD` | 2 domain controllers hourly (Standard or Enterprise). Controllers added later are not in the template |
| `AWS::DirectoryService::SimpleAD` | directory hourly (Small or Large) |
| `AWS::ACMPCA::CertificateAuthority` | monthly per CA (general-purpose or short-lived certificate mode) |
| `AWS::DMS::ReplicationInstance` | instance hourly (Single-AZ / Multi-AZ). Storage above the amount included with the class is not counted |
| `AWS::SageMaker::NotebookInstance` | instance hourly and its storage |
| `AWS::OSIS::Pipeline` | `MinUnits` Ingestion OCUs |
| `AWS::EC2::CapacityReservation` | instance hourly × `InstanceCount` (Linux, shared tenancy) |
| `AWS::Synthetics::Canary` | runs per month from a `rate()` schedule, when it starts after creation |
| `AWS::Kinesis::StreamConsumer` | enhanced fan-out per shard of a provisioned stream |
| `AWS::KafkaConnect::Connector` | MCUs × workers (provisioned, or the auto scaling minimum) |
| `AWS::MSK::Replicator` | replicator hourly (data replicated not counted) |
| `AWS::SSM::Parameter` | per advanced parameter |
| `AWS::Cassandra::Table` | provisioned RCU / WCU |
| `AWS::MWAA::Environment` | environment class hourly, plus workers, schedulers and web servers above the included ones |
| `AWS::AppSync::ApiCache` | cache hourly by `Type` |
| `AWS::HealthLake::FHIRDatastore` | data store hourly |
| `AWS::Route53RecoveryControl::Cluster`, `AWS::Route53RecoveryReadiness::ReadinessCheck` | cluster hourly, readiness check hourly |
| `AWS::VpcLattice::Service` | service hourly (requests and data not counted) |
| `AWS::DocDBElastic::Cluster` | shard vCPUs × shards × instances per shard |
| `AWS::Timestream::InfluxDBInstance` | instance hourly (Single-AZ / Multi-AZ) and allocated storage |
| `AWS::EMR::Cluster`, `AWS::EMR::InstanceGroupConfig`, `AWS::EMR::InstanceFleetConfig` | EC2 hourly (Linux), EMR fee and EBS volumes of on-demand instance groups, and of instance fleets of one instance type (`TargetOnDemandCapacity` / `WeightedCapacity` instances). Clusters that auto-terminate or end with their steps: $0 idle |
| `AWS::KinesisAnalyticsV2::Application` | KPUs (parallelism / parallelism per KPU) plus one for orchestration, and 50 GB of running storage per KPU, as if it runs (CloudFormation creates it stopped). Studio notebooks: two extra KPUs and storage for one. SQL applications are not estimated |
| `AWS::NetworkManager::CoreNetwork` | hourly per edge location in `PolicyDocument`, priced in the stack's region |
| `AWS::EC2::EC2Fleet`, `AWS::EC2::SpotFleet` | instance hourly (Linux or Windows, as for instances) × on-demand target capacity, and the EBS volumes of its launch template, when the fleet launches one instance type. Spot capacity is priced at the type's Spot saving (see [Assumptions](#assumptions)) |
| `AWS::Route53::HealthCheck` | monthly fee and optional features (HTTPS, string matching, fast interval, latency measurement). An endpoint that is a resource in the template is priced as an AWS endpoint, any other as non-AWS. Calculated and CloudWatch metric checks are priced as AWS endpoints. Private endpoint checks (`EndpointType: PRIVATE`) are priced at the private rates |
| `AWS::Route53::HealthCheckSource` | private endpoint health check source hourly × Availability Zones in `SubnetConfigurationList` |
| `AWS::Kendra::Index` | edition hourly (Developer, Enterprise, GenAI Enterprise) and additional query and storage capacity units |
| `AWS::EC2::VerifiedAccessEndpoint` | hourly per endpoint, at the HTTP or the non-HTTP (TCP, RDS, CIDR) application price |
| `AWS::CloudWatch::InsightRule` | monthly fee per enabled Contributor Insights rule (matched log events not counted) |
| `AWS::SageMaker::MlflowTrackingServer` | tracking server hourly by size (Small, Medium, Large) |
| `AWS::NeptuneGraph::Graph` | provisioned m-NCUs hourly × (1 + replicas) |
| `AWS::GameLift::Fleet` | instance hourly × desired instances (1 if not set) in the home Region, Linux or Windows from the build. Anywhere fleets: $0 idle |
| `AWS::Batch::ComputeEnvironment` | $0 idle for Fargate, unmanaged and `MinvCpus: 0` environments |
| `AWS::EC2::VPC` | VPC Encryption Controls hourly when `VpcEncryptionControl.Mode` is set |
| `AWS::EC2::TransitGateway` | with `EncryptionSupport: enable`, VPC Encryption Controls hourly × the VPCs attached to it in the same template (a VPC with its own encryption controls is counted on the VPC) |
| `AWS::NetworkFirewall::VpcEndpointAssociation` | secondary endpoint hourly |
| `AWS::RDS::DBProxyEndpoint` | interface endpoint hourly × subnets |
| `AWS::EC2::VPCEndpointService` | $0 idle, unless `SupportedRegions` lists another region (cross-Region PrivateLink, not estimated) |
| `AWS::Route53Resolver::FirewallRuleGroupAssociation` | DNS Firewall Advanced hourly when the rule group (in the same template) has a `DnsThreatProtection` rule |
| `AWS::Route53Resolver::FirewallDomainList` | monthly × `Domains` (lists imported with `DomainFileUrl` are not estimated) |
| `AWS::Route53::TrafficPolicyInstance` | monthly per Traffic Flow policy record |
| `AWS::ServiceDiscovery::Instance` | monthly per Cloud Map registered instance |
| `AWS::KinesisFirehose::DeliveryStream` | VPC delivery hourly × subnets, for OpenSearch Service, OpenSearch Serverless and Elasticsearch destinations in a VPC |
| `AWS::CloudFront::Distribution` | dedicated IP custom SSL monthly fee when `SslSupportMethod` is `vip` |
| `AWS::CloudFront::MonitoringSubscription` | 8 CloudWatch metrics when additional metrics are enabled |
| `AWS::CloudFront::AnycastIpList` | hourly × `IpCount` IPv4 addresses (BYOIP lists and IPv6: $0) |
| `AWS::WAFv2::WebACLAssociation` | Amplify Hosting firewall monthly fee when the resource is an Amplify app |
| `AWS::CertificateManager::Certificate` | $0 idle, unless `CertificateExport: ENABLED` (billed per name at issuance and renewal, not estimated) |
| `AWS::RDS::DBShardGroup` | Aurora Limitless minimum capacity (`MinACU`, by default 4 ACU per node of the `MaxACU` size) hourly, plus standby shards for `ComputeRedundancy` |
| `AWS::RDS::Deployment` | the green copy of a Blue/Green deployment, priced like its `Source` instance or cluster in the same template with the `Target*` settings |
| `AWS::AutoScaling::WarmPool` | the group's prepared instances (`MaxGroupPreparedCapacity`, by default `MaxSize`, minus `DesiredCapacity`, at least `MinSize`): EBS volumes while stopped or hibernated, instance hourly too while running |
| `AWS::GameLift::ContainerFleet` | Linux instance hourly × desired instances in the home Region (`MinSize` if not set, 1 with no locations). Scale-to-zero fleets: $0 idle |
| `AWS::GameLift::GameServerGroup` | `MinSize` × (EC2 hourly + FleetIQ fee) of the first instance type, for `ON_DEMAND_ONLY` groups (Linux assumed) |
| `AWS::ECS::ExpressGatewayService` | Fargate vCPU and memory (1 vCPU and 2 GB by default) and public IPv4 × `MinTaskCount`, plus the Application Load Balancer Express Mode services share, once per stack |
| `AWS::EKS::Capability` | hourly fee per Argo CD, ACK or kro capability (managed resources not counted) |
| `AWS::FSx::FileCache` | storage per GB-month |
| `AWS::Transfer::WebApp` | hourly per web app unit (1 if not set) |
| `AWS::AppConfig::ExperimentRun` | hourly while the experiment runs (creating it starts the run) |
| `AWS::Budgets::BudgetsAction` | daily fee of an action-enabled budget, once per budget in the stack |
| `AWS::CloudWatch::LogAlarm` | per alarm, as a standard alarm (scanned log data not counted) |
| `AWS::Glue::Trigger`, `AWS::Glue::Crawler` | $0 idle unless they run on a schedule or start a streaming job (see below) |
| `AWS::EC2::RouteServerEndpoint` | endpoint hourly |
| `AWS::EC2::VPNConcentrator` | concentrator hourly, plus its Transit Gateway attachment |
| `AWS::EC2::TrafficMirrorSession` | hourly per mirrored network interface (sessions on the same ENI in the stack are counted once) |
| `AWS::EC2::VPCEncryptionControl` | VPC Encryption Controls hourly |
| `AWS::EC2::IPAM` | $0 with `Tier: free`. The Advanced Tier (per active IP address) and a missing `Tier` are not estimated |
| `AWS::EC2::IPAMPoolCidr` | hourly × the IPv4 addresses of the block when its pool (in the same template) is Amazon-provided public IPv4. BYOIP and private pools: $0 |
| `AWS::EC2::CapacityReservationFleet` | instance hourly (Linux) × `TotalTargetCapacity` ÷ `Weight` of the highest-priority instance type |
| `AWS::DirectConnect::Connection` | dedicated port hourly by `Bandwidth` (billed from activation, or 90 days after the LOA) |
| `AWS::DirectConnect::PrivateVirtualInterface`, `AWS::DirectConnect::TransitVirtualInterface` | SiteLink hourly when `EnableSiteLink` is true |
| `AWS::DirectConnect::DirectConnectGatewayAssociation` | Transit Gateway Direct Connect attachment hourly when the gateway is a transit gateway. Virtual private gateways: $0 |
| `AWS::Interconnect::Connection` | managed connection hourly by `Bandwidth`, at the Tier 1 rate (AWS assigns the tier, so this is the lowest) |
| `AWS::NetworkManager::VpcAttachment`, `SiteToSiteVpnAttachment`, `ConnectAttachment`, `DirectConnectGatewayAttachment` | Cloud WAN attachment hourly |
| `AWS::NetworkManager::TransitGatewayPeering` | Cloud WAN peering hourly, plus the Transit Gateway peering attachment |
| `AWS::VpcLattice::ServiceNetworkResourceAssociation` | hourly per resource in a service network |
| `AWS::NeptuneGraph::PrivateGraphEndpoint`, `AWS::Deadline::LicenseEndpoint`, `AWS::MSK::VpcConnection` | interface endpoint hourly × subnets |
| `AWS::OpenSearchServerless::VpcEndpoint` | interface endpoint hourly × subnets, plus one private hosted zone |
| `AWS::Route53Profiles::ProfileAssociation` | Route 53 Profiles hourly fee, once per stack (it is billed per account and Region and covers 100 associations) |
| `AWS::Route53GlobalResolver::GlobalResolver` | hourly fee of the first two Regions and of each additional one in `Regions`, at the DNS filtering rate when a firewall rule in the same template uses one of its DNS views |
| `AWS::ServiceDiscovery::PrivateDnsNamespace`, `AWS::ServiceDiscovery::PublicDnsNamespace` | monthly fee of the namespace's hosted zone |
| `AWS::WAF::WebACL`, `AWS::WAFRegional::WebACL` | WAF Classic web ACL and the rules added to it (`WAF::Rule`, `WAFRegional::Rule` and `RateBasedRule` are counted here) |
| `AWS::FMS::Policy` | monthly fee per policy (Shield Advanced policies: $0; the resources a policy deploys are not counted) |
| `AWS::NetworkSecurityManager::Policy` | Network Security Manager hourly fee, once per stack (billed per account and Region) |
| `AWS::SES::MailManagerIngressPoint` | monthly fee of an `OPEN` or `MTLS` ingress endpoint. `AUTH`: $0 |
| `AWS::SES::DedicatedIpPool` | Dedicated IPs (managed) monthly fee for `ScalingMode: MANAGED`, once per stack (billed per account) |
| `AWS::SES::Tenant` | monthly fee per tenant |
| `AWS::InternetMonitor::Monitor` | hourly × `Resources` (inactive monitors: $0; city-networks not counted) |
| `AWS::NetworkMonitor::Probe` | Network Synthetic Monitor hourly fee per monitored subnet: probes with the same `SourceArn` and monitor are billed once. `AWS::NetworkMonitor::Monitor`: $0 |
| `AWS::ApplicationInsights::Application` | $0 idle, unless it sets up monitoring (`AutoConfigurationEnabled`, components): its alarms and metrics are not estimated |
| `AWS::ARCRegionSwitch::Plan` | monthly fee per Region switch plan |
| `AWS::RefactorSpaces::Environment` | environment hourly, plus a Transit Gateway attachment per VPC of its applications and services in the same template (`NetworkFabricType: TRANSIT_GATEWAY`) |
| `AWS::RefactorSpaces::Application` | the proxy Network Load Balancer hourly |
| `AWS::Grafana::Workspace` | one Editor license a month, the minimum every workspace pays (active users not counted) |
| `AWS::LookoutEquipment::InferenceScheduler` | scheduled inference hourly |
| `AWS::ManagedBlockchain::Member` | Hyperledger Fabric member hourly, by network edition. A member that joins an existing network is not estimated |
| `AWS::ManagedBlockchain::Node` | peer node hourly (storage not counted) |
| `AWS::DataPipeline::Pipeline` | inactive pipeline monthly with `Activate: false`. Active pipelines, billed per activity and precondition by how often they run, are not estimated |
| `AWS::HealthImaging::Datastore` | data store monthly fee |
| `AWS::OpenSearchServerless::CollectionGroup` | `MinIndexingCapacityInOcu` and `MinSearchCapacityInOcu` hourly. A `NEXTGEN` group without them scales to zero ($0 idle); other groups are not estimated when a minimum is not set |
| `AWS::Comprehend::DocumentClassifierEndpoint`, `AWS::Comprehend::EntityRecognizerEndpoint` | `DesiredInferenceUnits` × inference unit price |
| `AWS::Comprehend::DocumentClassifier`, `AWS::Comprehend::EntityRecognizer` | custom model management fee monthly (training not counted) |
| `AWS::KendraRanking::ExecutionPlan` | base capacity hourly plus `RescoreCapacityUnits` |
| `AWS::Kendra::DataSource` | on a GenAI Enterprise index in the same template, the connector fee monthly, once per index. On other editions, $0 idle; data sources with a `Schedule` are not estimated |
| `AWS::Athena::CapacityReservation` | DPU hourly × `TargetDpus` |
| `AWS::QBusiness::Index` | index unit hourly × units (1 if not set), by `Type` (user subscriptions not counted) |
| `AWS::APS::Scraper` | collector hourly (samples collected not counted) |
| `AWS::Glue::DevEndpoint` | DPU hourly × `NumberOfNodes` (5 if not set), or × `NumberOfWorkers` and the DPUs of `WorkerType` |
| `AWS::EMRServerless::Application` | $0 idle: an application starts with its first job. A $0 line notes pre-initialized capacity with auto-stop turned off |
| `AWS::EMRContainers::Endpoint` | Application Load Balancer hourly of a Jupyter Enterprise Gateway endpoint (the EMR on EKS fee of the gateway pod not counted) |
| `AWS::Timestream::InfluxDBCluster` | InfluxDB v2 node hourly × 2 (the primary and one read replica) and their storage (InfluxData read replica license not counted) |
| `AWS::DMS::ReplicationConfig`, `AWS::DMS::DataMigration`, `AWS::ResilienceHubV2::Service` | $0 idle until started or assessed outside CloudFormation. A $0 line says what bills after that |
| `AWS::ResilienceHub::App`, `AWS::ResilienceHub::AppAssessment` | application monthly fee once it is assessed: with `AppAssessmentSchedule: Daily`, or by an assessment (counted on the app when the app is in the same template) |
| `AWS::ApplicationSignals::ServiceLevelObjective` | 2 Application Signals per SLI period (60 seconds if not set). Request-based SLOs are not estimated |
| `AWS::AgentRegistry::RegistryRecord` | record monthly |
| `AWS::BedrockAgentCore::GatewayTarget` | semantic search indexing per tool listed inline, when its gateway in the same template has `SearchType: SEMANTIC` |
| `AWS::FinSpace::Environment` | user monthly for the superuser in `SuperuserParameters` |
| `AWS::AccessAnalyzer::Analyzer` | internal access: monitored resource monthly × resources listed by ARN. External access: free. Unused access, billed per IAM role and user in the account, is not estimated |
| `AWS::SSMQuickSetup::ConfigurationManager` | $0 idle unless it turns on DevOps Guru or AWS Config (not estimated) |
| `AWS::SageMaker::App` | Studio app hourly by `AppType` and instance type (Canvas: workspace hourly; JupyterServer: free) |
| `AWS::SageMaker::Space` | EBS volume of a JupyterLab or Code Editor space (5 GB if not set) |
| `AWS::SageMaker::Cluster` | HyperPod instance hourly × `InstanceCount` (`MinInstanceCount` with auto scaling), and extra EBS volumes |
| `AWS::SageMaker::FeatureGroup` | in-memory online store minimum (5 GiB) hourly, and provisioned read and write capacity |
| `AWS::SageMaker::InferenceExperiment` | shadow variant hosting hourly while the experiment runs (up to 30 days) |
| `AWS::AppFlow::Flow`, `AWS::DataBrew::Schedule`, `AWS::DataSync::Task`, `AWS::ImageBuilder::ImagePipeline`, `AWS::Timestream::ScheduledQuery` | $0 idle unless they run on a schedule (see below) |
| `AWS::Glue::Session`, `AWS::Personalize::Campaign`, `AWS::Personalize::Recommender` | not estimated. A session bills once until it times out; the rate of a campaign's minimum TPS depends on its recipe; a recommender bills every active hour at a tier set by the users in its dataset group |
| `AWS::CodeBuild::Fleet` | reserved capacity × `BaseCapacity`, billed per minute whether builds run or not (`BUILD_GENERAL1_*` sizes; `ATTRIBUTE_BASED_COMPUTE` and `CUSTOM_INSTANCE_TYPE` are not estimated) |
| `AWS::AppStream::ImageBuilder` | instance hourly, as a Windows image builder (it runs from creation). Linux images are not estimated |
| `AWS::WorkspacesInstances::WorkspaceInstance` | WorkSpaces Core managed instance hourly at the Linux / BYOL rate, and the EBS volumes in `BlockDeviceMappings` |
| `AWS::WorkspacesInstances::Volume` | EBS volume, like `AWS::EC2::Volume` |
| `AWS::Cloud9::EnvironmentEC2` | 10 GiB gp3 root volume, plus instance hourly when `AutomaticStopTimeMinutes` is 0 (never stops). Not estimated when it is not set |
| `AWS::Deadline::Fleet` | $0 idle for customer-managed fleets and service-managed fleets with `MinWorkerCount: 0`; others are not estimated (Deadline picks the instance type) |
| `AWS::PCS::Cluster` | Slurm controller hourly by `Size`, plus Slurm accounting hourly when `Accounting.Mode` is `STANDARD` (accounting storage not counted) |
| `AWS::PCS::ComputeNodeGroup` | `MinInstanceCount` × (EC2 hourly + PCS node management fee, advanced tier for P and Trn instances), for on-demand groups with one instance type |
| `AWS::EVS::Environment` | EC2 hourly and the EVS fee per host in `Hosts` (VCF licenses and VPC Route Server endpoints not counted) |
| `AWS::M2::Environment` | Blu Age or Rocket Enterprise Server (`microfocus`) runtime hourly × `HighAvailabilityConfig.DesiredCapacity` (1 if not set) |
| `AWS::MediaLive::Input` | idle push input hourly (RTP, RTMP and UDP push, MediaConnect, Elemental Link, CDI, SRT listener). Pull inputs: $0. Other types are not estimated |
| `AWS::MediaLive::Multiplex` | idle multiplex hourly (it is created idle) |
| `AWS::SSMIncidents::ResponsePlan` | Incident Manager response plan monthly |
| `AWS::PaymentCryptography::Key` | monthly per active key |
| `AWS::B2BI::Partnership` | monthly per partnership |
| `AWS::BillingConductor::BillingGroup` | monthly × `LinkedAccountIds`. Groups with `AutoAssociate` or a billing transfer are not estimated |
| `AWS::PricingPlanManager::Subscription` | $0 for the Free plan. Paid CloudFront flat-rate plans are not estimated: the fee starts once the subscription is approved, which CloudFormation leaves pending |
| `AWS::SMSVOICE::PhoneNumber` | monthly lease (built-in list prices; not in the Price List): US 10DLC $1, US toll-free $2, simulator $1, long codes in the 15 countries on the pricing page |
| `AWS::SMSVOICE::Registration` | $0 idle; 10DLC campaign registrations are not estimated (the monthly fee starts once the campaign is approved) |
| `AWS::SMSVOICE::RcsAgent` | not estimated: the $200 monthly agent maintenance fee starts once the agent is launched, after carrier testing outside CloudFormation |
| `AWS::Lightsail::LoadBalancer`, `Disk`, `Container`, `StaticIp` | load balancer hourly, disk GB-month, container service nodes hourly × `Scale` (billed while disabled too), static IP hourly while not attached |
| `AWS::Lightsail::Bucket`, `Distribution` | monthly bundle by the size in `BundleId` (`small_*`, `medium_*`, `large_*`) |
| `AWS::Lightsail::Instance` | hourly bundle named by `BundleId` (`nano` to `4xlarge`, Windows, IPv6-only). Compute- and memory-optimized bundles are not estimated |
| `AWS::Lightsail::Database` | hourly bundle named by `RelationalDatabaseBundleId` (`micro` to `large`, high-availability `_ha`); storage is part of the bundle |
| `AWS::ElasticLoadBalancingProxy::Proxy` | ELB for Envoy proxy hourly, plus a public IPv4 address per subnet when IPv4 is internet-facing (LCUs, and addresses added as the proxy scales, not counted). `CertificateAssociation`: $0 |
| `AWS::MediaLive::Channel` | idle channel hourly (it is created idle; a running channel bills per input and output instead) |
| `AWS::IoTTwinMaker::Entity` | entity fee per month, assuming the account is in the default Standard pricing mode (Basic has no entity fee; Tiered bundle bills by entity tier) |
| `AWS::QuickSight::Topic`, `AWS::QuickSight::TopicV2` | Quick Sight infrastructure fee ($250/mo, once per account and not per Region), on the first topic of the stack, assuming the account has no other topics or Pro users that already bill it |
| `AWS::AppStream::Fleet` | with `CreationPolicy` `StartFleet: true` (CloudFormation doesn't start the fleet otherwise: $0): Always-On instances hourly, or the stopped-instance fee of On-Demand instances, × `DesiredInstances` (or `DesiredSessions` ÷ `MaxSessionsPerInstance`), plus root volume storage above the included 200 GB and, for Always-On instances with `EnableDefaultInternetAccess`, a public IPv4 address each. The OS comes from the image name (AWS base images name it); other images are priced as Windows, as an assumption. Elastic fleets: $0 idle. Needs `FleetType`. Per-user fees not counted |
| `AWS::ElasticBeanstalk::Environment` | instance hourly × `MinSize` (1 for `SingleInstance`), Linux or Windows from the platform, plus the load balancer by `LoadBalancerType` (Classic by default; none for a shared load balancer or a worker environment) or the single instance's Elastic IP. Options are read from the environment and a `ConfigurationTemplate` in the same template; the first of `InstanceTypes` wins over `InstanceType`, and one of them is needed. Root volumes, other public IPv4 addresses and Spot are not counted |

Usage-only charges are left out on purpose: S3, Lambda, Aurora storage and
I/O, CloudWatch Logs, data transfer, requests.

### Not counted yet

Resources without a price still get a line in the report, under one of:

- `! not counted yet`: types that may cost money idle but are not estimated
- `? could not estimate`: resources with a rule whose settings the rule can't price
- `? no rule`: types with no rule, assumed $0 idle

The main types under `! not counted yet`, and why:

| Why | Main types |
|---|---|
| Priced by how the whole account is used | GuardDuty, Security Hub, Config recorders, Shield Advanced, Macie, DevOps Guru, Audit Manager, Inspector CIS and code scans, CodeGuru Reviewer, CloudWatch OTel enrichment, CloudWatch Logs integrations |
| Priced by resources or counts outside the template | WorkSpaces (the bundle ID doesn't say the hardware, OS or volumes), ECS gateways, EC2 application status checks, Network Flow Monitor, Network Security Manager, network performance metrics, IoT TwinMaker sync jobs (the entities they create), Bedrock imported models, CloudFront distribution tenants, Route 53 Resolver on Outposts, Service Catalog products, Launch Wizard, WorkSpaces Pools, SageMaker Partner AI Apps, Elastic Disaster Recovery plan executions, Inspector multi-cloud connectors, AppFabric, Fraud Detector, IoT SiteWise Edge gateways, Spot Instance requests |
| Priced by the data stored | snapshots and backups of EBS, Lightsail, DocumentDB elastic clusters, Redshift Serverless, Timestream for InfluxDB and Managed Service for Apache Flink, HealthOmics read sets, Storage Gateway, Lambda MicroVM images |
| Created stopped, billed once started | MediaConnect flows and router I/O, MediaTailor channels, AppStream app block builders |
| Charged once at creation | Image Builder images, Security Agent pentest jobs, DataSync task executions |
| Not in the Price List, or no published price | Connect phone numbers, Oracle Database@AWS, DataZone, SageMaker inference components and monitoring schedules, Timestream tables, Supply Chain, Transit Gateway 1:1 NAT, Global Resolver, OpenSearch Ingestion pipeline endpoints, Cloud WAN context stores, MediaConnect endpoints, Security Agent private connections |

Under `? could not estimate` are resources whose rule covers only some settings:

- Spot node groups and fleets of several instance types, EMR instance fleets with Spot or several instance types
- GameLift fleets on Spot or in remote locations, FleetIQ game server groups that use Spot
- Batch compute environments with `MinvCpus` above 0, event source mappings with provisioned pollers
- anything on a schedule (cron canaries, Glue triggers and crawlers, AppFlow flows, DataBrew, Image Builder pipelines, Timestream scheduled queries), and Glue triggers that start a streaming job
- Enhanced mode DataSync tasks, instances in Local Zones, Aurora Serverless v1 (past end of support)

Types known to cost nothing idle (IAM, S3, SQS, SNS, CloudWatch Logs, Lambda
functions, subnets and route tables, configuration-only types and so on) get no
line. That list names about 1,800 types, from a check of every CloudFormation
type. Only `Custom::` resources are matched by prefix, so a new type in an
otherwise free service still shows up under `? no rule`.

## Assumptions

- On-demand list prices in USD, 730 hours a month (or `--hours`). Savings Plans
  and the free tier are ignored, Reserved Instances are used only with
  `--pricing reserved-1y`, and discounts only with `--discount`.
- Some prices depend on a value the template doesn't say. Those lines are
  still in the total, marked `≈`, and the header says how much of the total
  rests on them (`idle ≈ $339/mo · $181 of it on assumptions`). The
  `≈ assumptions` list under the report says what was assumed, what it would
  cost otherwise, and how to set the real value. `--assume none` leaves them
  out of the total instead. In JSON they carry an `assumption` field, in SARIF
  an `assumption` note, and in Markdown a folded list.

  ```
  ≈ assumptions: 1 (in the total; set them to firm it up)
    app  Batch, Worker  Linux assumed: ImageId ami-0abc12 doesn't say the OS. +$134/mo if Windows. Set it: --os ami-0abc12=windows (or Metadata cfn-idle-cost: {os: windows})
  ```
- EC2 instances, Auto Scaling groups, warm pools and fleets read the OS from
  the `ImageId`'s public SSM parameter path, which CDK writes for
  `MachineImage.latestWindows()`, `latestAmazonLinux2023()` and the like:
  `/aws/service/ami-windows-latest/...` is Windows with the license included,
  and Amazon Linux, Ubuntu, Debian, Bottlerocket and the ECS and EKS optimized
  AMIs are Linux. A SQL Server AMI is priced as Windows and a SUSE AMI as
  Linux, marked `≈` since the SQL Server license and the SUSE subscription
  are not counted. Any other image, such as a literal AMI ID, is priced as
  Linux and marked `≈`. Set its OS with `--os ami-0abc12=windows`, or on the
  resource with Metadata, which in CDK is
  `(instance.node.defaultChild as cdk.CfnResource).addMetadata('cfn-idle-cost', { os: 'windows' })`.
  Tenancy is shared. An instance whose `InstanceMarketOptions` (or launch
  template's) says `spot` is priced as Spot.
- A line billed in another region than its stack's, such as a global table's
  replica, is priced in that region and says so (`replica in eu-west-1`). It
  is in the stack's region total, and the header says how much of it is
  billed elsewhere (`· $2.68 billed in eu-west-1`). In JSON the line has
  `billedIn`. When that region has no price, only that line is listed under
  `? could not estimate`.
- A few prices are not in the Price List and are kept by hand from AWS
  pricing pages: CloudWatch dashboards and End User Messaging number leases.
  Their lines say `list price, not in the Price List`, and in JSON they have
  `"priceSource": "list-price"`. The EKS version support and RDS Extended
  Support calendars are also kept by hand. `--version` shows when each was
  last checked. When the prices' date is past the last date such a calendar
  knows, a warning says so on stderr.
- Spot instances (Auto Scaling groups with a `MixedInstancesPolicy`, EC2
  Fleets, Spot Fleets, EKS Spot node groups of one instance type, Spot
  instances) are priced at the on-demand price minus the average saving the
  [Spot Instance Advisor](https://aws.amazon.com/ec2/spot/instance-advisor/)
  shows for the type, region and OS, kept in the snapshot (fetched with
  `--live`). Spot prices move, so those lines are marked `≈`, and the
  assumptions list says how much more they would cost at the on-demand price,
  the most Spot can cost.
- The root volume of an instance whose size comes from the AMI (no mapping
  with a `VolumeSize` for `/dev/xvda` or `/dev/sda1`) is counted at the
  usual AMI size, 8 GB, or 30 GB for Windows, as gp3 unless the mapping sets
  `VolumeType`, and marked `≈`. Set `VolumeSize` of the root device to firm
  it up.
- A public IPv4 that an instance, Auto Scaling group or Fargate task gets at
  launch is counted when `AssociatePublicIpAddress` (or `AssignPublicIp`) says
  so, or else when every subnet is in the template with `MapPublicIpOnLaunch:
  true`. When a subnet comes from elsewhere, no line is added and the rest of
  the resource is still estimated. An instance with an Elastic IP attached in
  the same template is not counted twice.
- A value that cannot be read from the template, such as a Parameter without a
  default or a reference to another stack, is never guessed: the resource is
  listed under `? could not estimate` with the reason. A Parameter with a
  `Default` is estimated with that default, and the line says so; pass
  `--parameter` to use another value.
- `Conditions` (`Fn::Equals`, `Fn::And`, `Fn::Or`, `Fn::Not`) and `Fn::If` are
  evaluated when they depend only on parameters and `AWS::Region`. A resource
  whose `Condition` is false is not created, so it is not listed. A condition
  on anything else, such as `AWS::AccountId`, makes the resource
  `? could not estimate`, unless it would cost $0 even if created (a plain
  Lambda function or VPC, for example): then it has no line.
- An Auto Scaling group uses `DesiredCapacity` when set, otherwise `MinSize`.
  DynamoDB uses the table's provisioned capacity, not an auto scaling minimum.
  Global tables are the exception: their write capacity can only be set as
  an auto scaling range, so the minimum is used.
- A Lambda Managed Instances capacity provider is priced at the instances its
  functions need at least: each function's `MinExecutionEnvironments` (3 by
  default) × its memory and vCPUs (`MemorySize` /
  `ExecutionEnvironmentMemoryGiBPerVCpu`, 2 GiB per vCPU by default), packed
  onto the instance type, and at least one instance per environment up to three
  (one per AZ). The headroom Lambda keeps for traffic to double is not counted,
  so the real cost can be higher. A provider no function uses is priced at three
  instances. Functions are found in every input stack of the same region, by
  `Ref` / `Fn::GetAtt`, `Fn::ImportValue` of its export (strong CDK references),
  `Fn::GetStackOutput` (weak CDK references) or its ARN. The
  `FunctionScalingConfig` of an `AWS::Lambda::Version` is not read. A function
  whose capacity provider is in none of the inputs (another app's ARN, for
  example) is listed under `? could not estimate`, since its instances are
  billed on that provider.
- CloudWatch dashboards are not in the Price List, so the $3 list price is
  built in and also used with `--live`.
- Plain templates have no construct paths, so lines show the logical ID.

## For AI agents

`cfn-idle-cost mcp` runs a [Model Context Protocol](https://modelcontextprotocol.io) server on
stdin/stdout with one tool, `idle_cost`, which takes the same inputs as the CLI
(`inputs`, `base`, `region`, `suggest`, `hours`, `parameters`, `discount`) and returns the
`--format json` report. An agent that writes CDK can then check what a change costs
idle after each `cdk synth`. For Claude Code:

```sh
claude mcp add idle-cost -- npx -y cfn-idle-cost mcp
```

or in any client's MCP configuration:

```json
{ "mcpServers": { "idle-cost": { "command": "npx", "args": ["-y", "cfn-idle-cost", "mcp"] } } }
```

The server runs in the client's working directory, so `inputs` defaults to its `./cdk.out`.
It needs no AWS credentials.

## How it compares to Infracost

[Infracost](https://www.infracost.io) estimates the cost of Terraform, CloudFormation, CDK and more, including usage-based charges, on AWS, Azure and Google Cloud. cfn-idle-cost answers one narrower question: what a CDK app or CloudFormation template costs a month with zero traffic.

It is not a replacement for Infracost, and it is not compatible with it: the commands, config files, usage files and JSON output are different.

| | cfn-idle-cost | Infracost CLI |
|---|---|---|
| Estimates | charges that run with zero traffic | fixed and usage-based charges |
| Input | `cdk.out`, CloudFormation templates | Terraform, Terragrunt, CloudFormation and more. For CDK, run `cdk synth` and scan `cdk.out` |
| Clouds | AWS | AWS, Azure, Google Cloud |
| Login | none | needed by default (signing up is free) |
| Prices | bundled in the package, refreshed weekly; works offline | looked up in Infracost's pricing API |
| Runs | no quota: it runs on your machine or CI runner | [free CI/CD plan](https://www.infracost.io/pricing/): 1,000 runs a month |
| Failing a pull request that costs too much | `--max-increase` (`max-increase` in the GitHub Action) | Cost Guardrails (Cloud plan), or your own check on the diff JSON |

Use Infracost when you want traffic in the estimate, other clouds, or policy checks across an organization. Use cfn-idle-cost when you want the monthly floor of a CDK app, or want to check how it grows on every push to a pull request. Both can read the same `cdk.out`, so they work side by side.

Checked in December 2026 against Infracost's public docs and CLI source. If something is out of date, please open an issue.

## Install

```sh
npm install -D cfn-idle-cost   # or: npx cfn-idle-cost
go install github.com/badmintoncryer/cfn-idle-cost@latest
```

`cdk-idle-cost` is the same tool under another name, for both the command and
the library (`import { IdleCost } from 'cdk-idle-cost'`). The npm packages cover
Linux and macOS (x64 and arm64); on Windows, use `go install` or the binary from
the GitHub Release.

To check that a binary from Releases was built by this repository (releases after v1.10.4):

```sh
gh attestation verify <file> --repo badmintoncryer/cfn-idle-cost
```

The npm packages carry provenance too; `npm audit signatures` checks it.

## License

Apache-2.0
