package main

import (
	"fmt"
	"log"

	tfwrap "github.com/q15004040209-creator/terraform-wrap/pkg/api"
)

func main() {
	fmt.Println("=== Terraform Wrap Demo ===")
	fmt.Println()

	// Step 1: Initialize workspace
	fmt.Println("Step 1: Initializing workspace...")
	workspace, err := tfwrap.NewWorkspace("demo", "./demo-infra")
	if err != nil {
		log.Fatalf("Failed to create workspace: %v", err)
	}
	fmt.Println("✓ Workspace created successfully")
	fmt.Println()

	// Step 2: Configure AWS provider
	fmt.Println("Step 2: Configuring AWS provider...")
	err = workspace.SetProvider("aws", map[string]interface{}{
		"region":  "us-west-2",
		"version": "~> 5.0",
	})
	if err != nil {
		log.Fatalf("Failed to set provider: %v", err)
	}
	fmt.Println("✓ AWS provider configured")
	fmt.Println()

	// Step 3: Add VPC resource
	fmt.Println("Step 3: Adding VPC resource...")
	err = workspace.AddResource("aws_vpc", "main", map[string]interface{}{
		"cidr_block":           "10.0.0.0/16",
		"enable_dns_hostnames": true,
		"enable_dns_support":   true,
		"tags": map[string]string{
			"Name":    "demo-vpc",
			"Env":     "Demo",
			"Managed": "terraform-wrap",
		},
	})
	if err != nil {
		log.Fatalf("Failed to add VPC: %v", err)
	}
	fmt.Println("✓ VPC resource added")
	fmt.Println()

	// Step 4: Add subnet resource
	fmt.Println("Step 4: Adding subnet resource...")
	err = workspace.AddResource("aws_subnet", "public", map[string]interface{}{
		"vpc_id":                  "${aws_vpc.main.id}",
		"cidr_block":              "10.0.1.0/24",
		"availability_zone":       "us-west-2a",
		"map_public_ip_on_launch": true,
		"tags": map[string]string{
			"Name": "demo-public-subnet",
			"Type": "Public",
		},
	})
	if err != nil {
		log.Fatalf("Failed to add subnet: %v", err)
	}
	fmt.Println("✓ Subnet resource added")
	fmt.Println()

	// Step 5: Add EC2 instance
	fmt.Println("Step 5: Adding EC2 instance...")
	err = workspace.AddResource("aws_instance", "web", map[string]interface{}{
		"ami":          "ami-0c55b159cbfafe1f0",
		"instance_type": "t2.micro",
		"subnet_id":     "${aws_subnet.public.id}",
		"user_data": `#!/bin/bash
yum update -y
yum install -y httpd
systemctl start httpd
systemctl enable httpd
echo "<h1>Hello from Terraform Wrap!</h1>" > /var/www/html/index.html`,
		"tags": map[string]string{
			"Name":    "demo-web-server",
			"Env":     "Demo",
			"Project": "terraform-wrap",
		},
	})
	if err != nil {
		log.Fatalf("Failed to add EC2 instance: %v", err)
	}
	fmt.Println("✓ EC2 instance added")
	fmt.Println()

	// Step 6: Add security group
	fmt.Println("Step 6: Adding security group...")
	err = workspace.AddResource("aws_security_group", "web", map[string]interface{}{
		"name":        "demo-web-sg",
		"description": "Security group for web server",
		"vpc_id":      "${aws_vpc.main.id}",
		"ingress": []map[string]interface{}{
			{
				"from_port":   80,
				"to_port":     80,
				"protocol":    "tcp",
				"cidr_blocks": []string{"0.0.0.0/0"},
			},
			{
				"from_port":   22,
				"to_port":     22,
				"protocol":    "tcp",
				"cidr_blocks": []string{"0.0.0.0/0"},
			},
		},
		"egress": []map[string]interface{}{
			{
				"from_port":   0,
				"to_port":     0,
				"protocol":    "-1",
				"cidr_blocks": []string{"0.0.0.0/0"},
			},
		},
		"tags": map[string]string{
			"Name": "demo-web-sg",
		},
	})
	if err != nil {
		log.Fatalf("Failed to add security group: %v", err)
	}
	fmt.Println("✓ Security group added")
	fmt.Println()

	// Step 7: Add outputs
	fmt.Println("Step 7: Adding outputs...")
	err = workspace.AddOutput("instance_public_ip", map[string]interface{}{
		"description": "Public IP of the web server",
		"value":       "${aws_instance.web.public_ip}",
	})
	if err != nil {
		log.Fatalf("Failed to add output: %v", err)
	}

	err = workspace.AddOutput("vpc_id", map[string]interface{}{
		"description": "ID of the VPC",
		"value":       "${aws_vpc.main.id}",
	})
	if err != nil {
		log.Fatalf("Failed to add output: %v", err)
	}
	fmt.Println("✓ Outputs added")
	fmt.Println()

	// Step 8: Generate plan
	fmt.Println("Step 8: Generating execution plan...")
	plan, err := workspace.Plan()
	if err != nil {
		log.Fatalf("Failed to generate plan: %v", err)
	}

	fmt.Printf("\n📊 Execution Plan Summary:\n")
	fmt.Printf("   Resources to add:     %d\n", plan.ResourcesToAdd)
	fmt.Printf("   Resources to change:  %d\n", plan.ResourcesToChange)
	fmt.Printf("   Resources to destroy: %d\n", plan.ResourcesToDelete)
	fmt.Println()

	if plan.ResourcesToAdd > 0 || plan.ResourcesToChange > 0 || plan.ResourcesToDelete > 0 {
		fmt.Println("✓ Plan generated successfully")
		fmt.Println()
		fmt.Println("Next steps:")
		fmt.Println("  - Review the plan above")
		fmt.Println("  - Run 'terraform apply' to apply changes")
		fmt.Println("  - Or call workspace.Apply() in code")
	} else {
		fmt.Println("✓ No changes needed. Infrastructure is up to date.")
	}

	fmt.Println()
	fmt.Println("=== Demo Complete ===")
}