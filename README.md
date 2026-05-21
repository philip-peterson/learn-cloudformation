# learn-cloudformation

A CDK in Go learning project that provisions a VPC with public/private subnets and an EC2 web server running Apache via `cfn-init`.

## What it builds

- VPC across 2 availability zones (public + private subnets, NAT gateways)
- EC2 `t3.micro` running Amazon Linux 2023
- Apache (`httpd`) installed and started via CloudFormation init
- `/var/www/html/index.html` with a hello-world page

## Prerequisites

- [Node.js](https://nodejs.org) 18, 20, or 22 (required by the jsii runtime)
- [AWS CDK CLI](https://docs.aws.amazon.com/cdk/v2/guide/cli.html): `npm install -g aws-cdk`
- AWS credentials configured

## Usage

**Synthesize** (generates `cdk.out/MyStack.template.json` — no AWS calls):
```bash
go run main.go
```

**Bootstrap** (one-time per AWS account/region):
```bash
cdk bootstrap
```

**Preview changes:**
```bash
cdk diff
```

**Deploy:**
```bash
cdk deploy
```

## Notes

- `cdk.out/` is generated and should not be committed.
- The synthesized template requires CDK bootstrap version 6+. If deployment fails with a bootstrap error, run `cdk bootstrap` first.
