# Terraform Wrap - 基础设施即代码封装工具

**Terraform Wrap** 是一个基于 HashiCorp Terraform 的基础设施即代码（IaC）封装工具，专为混合云环境设计。通过简洁的 Go API 和 HCL 配置，实现自动化基础设施部署和管理。

---

## 🌟 特性

- **混合云支持** - 统一管理 AWS、Azure、GCP、阿里云等主流云平台
- **Go 原生 API** - 提供 Go 语言封装层，便于集成到现有项目
- **HCL 配置** - 使用 HashiCorp 配置语言，简洁易读
- **状态管理** - 自动追踪基础设施状态，支持远程后端
- **模块化设计** - 可复用模块库，快速搭建标准架构
- **安全合规** - 内置策略检查，确保符合企业安全标准

---

## 🚀 快速开始

### 安装

```bash
# 使用 Go Modules
go get github.com/q15004040209-creator/terraform-wrap

# 或下载预编译二进制
# 访问 Releases 页面获取最新版本
```

### 基础示例

#### 1. Go API 方式

```go
package main

import (
    "fmt"
    "log"
    
    tfwrap "github.com/q15004040209-creator/terraform-wrap"
)

func main() {
    // 初始化 Terraform 工作区
    workspace, err := tfwrap.NewWorkspace("production", "./infra")
    if err != nil {
        log.Fatal(err)
    }
    
    // 配置云提供商
    err = workspace.SetProvider("aws", map[string]interface{}{
        "region": "us-west-2",
        "profile": "default",
    })
    if err != nil {
        log.Fatal(err)
    }
    
    // 定义资源
    err = workspace.AddResource("aws_instance", "web_server", map[string]interface{}{
        "ami": "ami-0c55b159cbfafe1f0",
        "instance_type": "t2.micro",
        "tags": map[string]string{
            "Name": "WebServer",
            "Env": "Production",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    
    // 应用变更
    plan, err := workspace.Plan()
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("计划变更：%d 个资源将被创建\n", plan.ResourcesToAdd)
    
    err = workspace.Apply()
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println("基础设施部署成功！")
}
```

#### 2. HCL 配置方式

```hcl
# main.tf

terraform {
  required_version = ">= 1.0.0"
  
  backend "s3" {
    bucket = "my-terraform-state"
    key    = "production/terraform.tfstate"
    region = "us-west-2"
  }
}

provider "aws" {
  region  = "us-west-2"
  profile = "default"
}

# VPC 网络
resource "aws_vpc" "main" {
  cidr_block           = "10.0.0.0/16"
  enable_dns_hostnames = true
  enable_dns_support   = true

  tags = {
    Name    = "production-vpc"
    Env     = "Production"
    Managed = "terraform-wrap"
  }
}

# 子网
resource "aws_subnet" "public" {
  vpc_id                  = aws_vpc.main.id
  cidr_block              = "10.0.1.0/24"
  availability_zone       = "us-west-2a"
  map_public_ip_on_launch = true

  tags = {
    Name = "public-subnet"
    Type = "Public"
  }
}

# EC2 实例
resource "aws_instance" "web" {
  ami           = "ami-0c55b159cbfafe1f0"
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.public.id

  vpc_security_group_ids = [aws_security_group.web_sg.id]

  user_data = <<-EOF
              #!/bin/bash
              yum update -y
              yum install -y httpd
              systemctl start httpd
              systemctl enable httpd
              EOF

  tags = {
    Name    = "WebServer"
    Env     = "Production"
    Project = "terraform-wrap-demo"
  }
}

# 安全组
resource "aws_security_group" "web_sg" {
  name        = "web-security-group"
  description = "Allow HTTP inbound traffic"
  vpc_id      = aws_vpc.main.id

  ingress {
    from_port   = 80
    to_port     = 80
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = {
    Name = "web-sg"
  }
}

# 输出
output "instance_public_ip" {
  description = "Public IP address of the web server"
  value       = aws_instance.web.public_ip
}

output "vpc_id" {
  description = "ID of the VPC"
  value       = aws_vpc.main.id
}
```

---

## 📖 核心功能

### 工作区管理

```go
// 创建新工作区
workspace, err := tfwrap.NewWorkspace("staging", "./environments/staging")

// 切换工作区
err = workspace.SelectWorkspace("production")

// 列出所有工作区
workspaces, err := workspace.ListWorkspaces()
```

### 状态管理

```go
// 拉取远程状态
err = workspace.PullState()

// 推送本地状态
err = workspace.PushState()

// 导入现有资源
err = workspace.ImportResource("aws_instance.web", "i-1234567890abcdef0")

// 移除资源追踪（不删除实际资源）
err = workspace.RemoveResource("aws_instance.web")
```

### 计划和执行

```go
// 生成执行计划
plan, err := workspace.Plan()
fmt.Printf("变更摘要:\n")
fmt.Printf("  创建：%d\n", plan.ResourcesToAdd)
fmt.Printf("  修改：%d\n", plan.ResourcesToChange)
fmt.Printf("  删除：%d\n", plan.ResourcesToDelete)

// 应用变更
err = workspace.Apply()

// 销毁资源
err = workspace.Destroy()

// 验证配置
err = workspace.Validate()
```

### 模块使用

```go
// 使用预定义模块
err = workspace.AddModule("vpc", "terraform-aws-modules/vpc/aws", "3.14.0", map[string]interface{}{
    "cidr": "10.0.0.0/16",
    "azs":  []string{"us-west-2a", "us-west-2b"},
    "public_subnets":  []string{"10.0.1.0/24", "10.0.2.0/24"},
    "private_subnets": []string{"10.0.10.0/24", "10.0.20.0/24"},
})
```

---

## 🔧 配置选项

### 环境变量

```bash
# 云提供商凭证
export AWS_ACCESS_KEY_ID="your_access_key"
export AWS_SECRET_ACCESS_KEY="your_secret_key"
export AWS_DEFAULT_REGION="us-west-2"

# 或使用配置文件
export AWS_PROFILE="my-profile"

# Terraform Wrap 特定配置
export TFWRAP_LOG_LEVEL="info"          # 日志级别：trace, debug, info, warn, error
export TFWRAP_STATE_BACKEND="s3"         # 状态后端类型
export TFWRAP_WORKSPACE_ROOT="./infra"   # 工作区根目录
```

### 配置文件

```yaml
# ~/.terraform-wrap/config.yaml

defaults:
  backend:
    type: s3
    bucket: my-terraform-states
    region: us-west-2
  
  providers:
    aws:
      region: us-west-2
      version: "~> 5.0"
    
    azurerm:
      features: {}
      version: "~> 3.0"
  
  logging:
    level: info
    format: json

workspaces:
  production:
    backend:
      key: production/terraform.tfstate
    providers:
      aws:
        region: us-west-2
  
  staging:
    backend:
      key: staging/terraform.tfstate
    providers:
      aws:
        region: us-west-2
```

---

## 🏗️ 项目结构

```
terraform-wrap/
├── cmd/
│   └── terraform-wrap/      # CLI 入口
├── internal/
│   ├── workspace/           # 工作区管理
│   ├── provider/            # 云提供商适配
│   ├── state/               # 状态管理
│   └── planner/             # 执行计划引擎
├── pkg/
│   ├── api/                 # Go API 封装
│   └── hcl/                 # HCL 解析生成
├── examples/                # 示例代码
│   ├── basic-ec2/
│   ├── vpc-cluster/
│   └── multi-cloud/
├── modules/                 # 预定义模块
│   ├── vpc/
│   ├── k8s/
│   └── database/
├── test/                    # 单元测试
├── docs/                    # 文档
└── README.md
```

---

## 🤝 参与贡献

欢迎提交 Issue 和 Pull Request！

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

---

## 📄 许可证

基于 [Terraform BUSL 1.1 许可证](https://github.com/hashicorp/terraform/blob/main/LICENSE)

---

## 🔗 相关链接

- [Terraform 官方文档](https://developer.hashicorp.com/terraform)
- [Terraform 提供商注册表](https://registry.terraform.io)
- [HashiCorp 学习平台](https://learn.hashicorp.com/terraform)
- [Terraform 认证考试](https://www.hashicorp.com/certification/)

---

## 📬 联系方式

- **作者**: q15004040209-creator
- **仓库**: https://github.com/q15004040209-creator/terraform-wrap
- **问题反馈**: https://github.com/q15004040209-creator/terraform-wrap/issues

---

<p align="center">
  <em>如果这个工具对你有帮助，请⭐ Star 支持一下！</em>
</p>

# Terraform Wrap

**Terraform Wrap** is an Infrastructure as Code (IaC) wrapper tool built on HashiCorp Terraform, designed for hybrid cloud environments. Through a concise Go API and HCL configuration, it enables automated infrastructure deployment and management.

---

## 🌟 Features

- **Hybrid Cloud Support** - Unified management for AWS, Azure, GCP, Alibaba Cloud, and more
- **Go Native API** - Provides Go language wrapper layer for easy integration
- **HCL Configuration** - Uses HashiCorp Configuration Language, simple and readable
- **State Management** - Automatically tracks infrastructure state, supports remote backends
- **Modular Design** - Reusable module library for rapid standard architecture setup
- **Security & Compliance** - Built-in policy checks to ensure enterprise security standards

---

## 🚀 Quick Start

### Installation

```bash
# Using Go Modules
go get github.com/q15004040209-creator/terraform-wrap

# Or download pre-compiled binary
# Visit the Releases page for the latest version
```

### Basic Example

#### 1. Go API Approach

```go
package main

import (
    "fmt"
    "log"
    
    tfwrap "github.com/q15004040209-creator/terraform-wrap"
)

func main() {
    // Initialize Terraform workspace
    workspace, err := tfwrap.NewWorkspace("production", "./infra")
    if err != nil {
        log.Fatal(err)
    }
    
    // Configure cloud provider
    err = workspace.SetProvider("aws", map[string]interface{}{
        "region": "us-west-2",
        "profile": "default",
    })
    if err != nil {
        log.Fatal(err)
    }
    
    // Define resources
    err = workspace.AddResource("aws_instance", "web_server", map[string]interface{}{
        "ami": "ami-0c55b159cbfafe1f0",
        "instance_type": "t2.micro",
        "tags": map[string]string{
            "Name": "WebServer",
            "Env": "Production",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    
    // Apply changes
    plan, err := workspace.Plan()
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Plan: %d resources to be created\n", plan.ResourcesToAdd)
    
    err = workspace.Apply()
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println("Infrastructure deployed successfully!")
}
```

#### 2. HCL Configuration Approach

```hcl
# main.tf

terraform {
  required_version = ">= 1.0.0"
  
  backend "s3" {
    bucket = "my-terraform-state"
    key    = "production/terraform.tfstate"
    region = "us-west-2"
  }
}

provider "aws" {
  region  = "us-west-2"
  profile = "default"
}

# VPC Network
resource "aws_vpc" "main" {
  cidr_block           = "10.0.0.0/16"
  enable_dns_hostnames = true
  enable_dns_support   = true

  tags = {
    Name    = "production-vpc"
    Env     = "Production"
    Managed = "terraform-wrap"
  }
}

# Subnet
resource "aws_subnet" "public" {
  vpc_id                  = aws_vpc.main.id
  cidr_block              = "10.0.1.0/24"
  availability_zone       = "us-west-2a"
  map_public_ip_on_launch = true

  tags = {
    Name = "public-subnet"
    Type = "Public"
  }
}

# EC2 Instance
resource "aws_instance" "web" {
  ami           = "ami-0c55b159cbfafe1f0"
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.public.id

  vpc_security_group_ids = [aws_security_group.web_sg.id]

  user_data = <<-EOF
              #!/bin/bash
              yum update -y
              yum install -y httpd
              systemctl start httpd
              systemctl enable httpd
              EOF

  tags = {
    Name    = "WebServer"
    Env     = "Production"
    Project = "terraform-wrap-demo"
  }
}

# Security Group
resource "aws_security_group" "web_sg" {
  name        = "web-security-group"
  description = "Allow HTTP inbound traffic"
  vpc_id      = aws_vpc.main.id

  ingress {
    from_port   = 80
    to_port     = 80
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = {
    Name = "web-sg"
  }
}

# Outputs
output "instance_public_ip" {
  description = "Public IP address of the web server"
  value       = aws_instance.web.public_ip
}

output "vpc_id" {
  description = "ID of the VPC"
  value       = aws_vpc.main.id
}
```

---

## 📖 Core Functionality

### Workspace Management

```go
// Create new workspace
workspace, err := tfwrap.NewWorkspace("staging", "./environments/staging")

// Switch workspace
err = workspace.SelectWorkspace("production")

// List all workspaces
workspaces, err := workspace.ListWorkspaces()
```

### State Management

```go
// Pull remote state
err = workspace.PullState()

// Push local state
err = workspace.PushState()

// Import existing resources
err = workspace.ImportResource("aws_instance.web", "i-1234567890abcdef0")

// Remove resource tracking (without deleting actual resource)
err = workspace.RemoveResource("aws_instance.web")
```

### Plan and Execution

```go
// Generate execution plan
plan, err := workspace.Plan()
fmt.Printf("Change Summary:\n")
fmt.Printf("  Add: %d\n", plan.ResourcesToAdd)
fmt.Printf("  Change: %d\n", plan.ResourcesToChange)
fmt.Printf("  Destroy: %d\n", plan.ResourcesToDelete)

// Apply changes
err = workspace.Apply()

// Destroy resources
err = workspace.Destroy()

// Validate configuration
err = workspace.Validate()
```

### Module Usage

```go
// Use predefined module
err = workspace.AddModule("vpc", "terraform-aws-modules/vpc/aws", "3.14.0", map[string]interface{}{
    "cidr": "10.0.0.0/16",
    "azs":  []string{"us-west-2a", "us-west-2b"},
    "public_subnets":  []string{"10.0.1.0/24", "10.0.2.0/24"},
    "private_subnets": []string{"10.0.10.0/24", "10.0.20.0/24"},
})
```

---

## 🔧 Configuration Options

### Environment Variables

```bash
# Cloud provider credentials
export AWS_ACCESS_KEY_ID="your_access_key"
export AWS_SECRET_ACCESS_KEY="your_secret_key"
export AWS_DEFAULT_REGION="us-west-2"

# Or use profile
export AWS_PROFILE="my-profile"

# Terraform Wrap specific configuration
export TFWRAP_LOG_LEVEL="info"          # Log level: trace, debug, info, warn, error
export TFWRAP_STATE_BACKEND="s3"         # State backend type
export TFWRAP_WORKSPACE_ROOT="./infra"   # Workspace root directory
```

### Configuration File

```yaml
# ~/.terraform-wrap/config.yaml

defaults:
  backend:
    type: s3
    bucket: my-terraform-states
    region: us-west-2
  
  providers:
    aws:
      region: us-west-2
      version: "~> 5.0"
    
    azurerm:
      features: {}
      version: "~> 3.0"
  
  logging:
    level: info
    format: json

workspaces:
  production:
    backend:
      key: production/terraform.tfstate
    providers:
      aws:
        region: us-west-2
  
  staging:
    backend:
      key: staging/terraform.tfstate
    providers:
      aws:
        region: us-west-2
```

---

## 🏗️ Project Structure

```
terraform-wrap/
├── cmd/
│   └── terraform-wrap/      # CLI entry point
├── internal/
│   ├── workspace/           # Workspace management
│   ├── provider/            # Cloud provider adapters
│   ├── state/               # State management
│   └── planner/             # Execution plan engine
├── pkg/
│   ├── api/                 # Go API wrapper
│   └── hcl/                 # HCL parser/generator
├── examples/                # Example code
│   ├── basic-ec2/
│   ├── vpc-cluster/
│   └── multi-cloud/
├── modules/                 # Predefined modules
│   ├── vpc/
│   ├── k8s/
│   └── database/
├── test/                    # Unit tests
├── docs/                    # Documentation
└── README.md
```

---

## 🤝 Contributing

Issues and Pull Requests are welcome!

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

---

## 📄 License

Based on [Terraform BUSL 1.1 License](https://github.com/hashicorp/terraform/blob/main/LICENSE)

---

## 🔗 Related Links

- [Terraform Official Documentation](https://developer.hashicorp.com/terraform)
- [Terraform Provider Registry](https://registry.terraform.io)
- [HashiCorp Learning Platform](https://learn.hashicorp.com/terraform)
- [Terraform Certification Exam](https://www.hashicorp.com/certification/)

---

## 📬 Contact

- **Author**: q15004040209-creator
- **Repository**: https://github.com/q15004040209-creator/terraform-wrap
- **Issues**: https://github.com/q15004040209-creator/terraform-wrap/issues

---

<p align="center">
  <em>If this tool helps you, please ⭐ Star to support!</em>
</p>