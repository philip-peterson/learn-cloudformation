package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

var verbose = os.Getenv("JSII_DEBUG") != ""

func logf(format string, args ...any) {
	if verbose {
		fmt.Printf(format+"\n", args...)
	}
}

func checkNodeVersion() {
	out, err := exec.Command("node", "--version").Output()
	if err != nil {
		panic("node not found in PATH — jsii requires Node.js 18, 20, or 22")
	}
	// v22.1.0 -> [22, 1, 0]
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(string(out)), "v"), ".")
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		panic(fmt.Sprintf("could not parse node version %q", string(out)))
	}
	if major < 18 || major == 19 || major == 21 || major >= 23 {
		panic(fmt.Sprintf(
			"unsupported Node.js version %s — jsii requires 18, 20, or 22 (got major %d)",
			strings.TrimSpace(string(out)), major,
		))
	}
}

type MyStackProps struct {
	awscdk.StackProps
}

func NewMyStack(scope constructs.Construct, id string, props *MyStackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	// VPC
	vpc := awsec2.NewVpc(stack, jsii.String("MyVpc"), &awsec2.VpcProps{
		MaxAzs: jsii.Number(2),
	})

	// CloudFormationInit — from the exact API in the file you linked
	init := awsec2.CloudFormationInit_FromElements(
		// Drop a file onto the instance
		awsec2.InitFile_FromString(
			jsii.String("/var/www/html/index.html"),
			jsii.String("<h1>Hello from CDK!</h1>"),
			nil,
		),
		// Install packages
		awsec2.InitPackage_Yum(jsii.String("httpd"), nil),
		// Enable + start the service via systemd
		awsec2.InitService_Enable(jsii.String("httpd"), &awsec2.InitServiceOptions{
			ServiceManager: awsec2.ServiceManager_SYSTEMD,
		}),
	)

	// EC2 Instance with the init config applied
	awsec2.NewInstance(stack, jsii.String("WebServer"), &awsec2.InstanceProps{
		Vpc:          vpc,
		InstanceType: awsec2.NewInstanceType(jsii.String("t3.micro")),
		MachineImage: awsec2.MachineImage_LatestAmazonLinux2023(nil),
		Init:         init,
		// Tells CDK to signal CloudFormation when cfn-init completes
		InitOptions: &awsec2.ApplyCloudFormationInitOptions{
			Timeout: awscdk.Duration_Minutes(jsii.Number(5)),
		},
	})

	return stack
}

func main() {
	checkNodeVersion()
	defer jsii.Close()

	logf("creating app...")
	app := awscdk.NewApp(&awscdk.AppProps{
		Outdir: jsii.String("cdk.out"),
	})
	logf("creating stack...")
	NewMyStack(app, "MyStack", &MyStackProps{
		StackProps: awscdk.StackProps{
			Env: &awscdk.Environment{
				Account: jsii.String("123456789012"),
				Region:  jsii.String("us-west-2"),
			},
		},
	})
	logf("synthesizing...")
	app.Synth(nil)
	fmt.Println("synthesized → cdk.out/")
}
