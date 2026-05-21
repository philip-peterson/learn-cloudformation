package main

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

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
	defer jsii.Close()

	app := awscdk.NewApp(nil)
	NewMyStack(app, "MyStack", &MyStackProps{
		StackProps: awscdk.StackProps{
			Env: &awscdk.Environment{
				Account: jsii.String("123456789012"),
				Region:  jsii.String("us-west-2"),
			},
		},
	})
	app.Synth(nil)
}
