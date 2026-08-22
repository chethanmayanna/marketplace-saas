# marketplace-saas

Yes. I understand exactly what you want now.

You want a **complete README.md that acts as the starting specification for the entire project**. It should be clear enough that:

* You understand the project vision.
* An interviewer can understand what you are building.
* GitHub Copilot / Claude / ChatGPT / other AI coding assistants can read the project context.
* Future detailed documents and code can follow the same architecture.
* You can treat this as a **real Agile software project**, not just a demo application.

Copy and paste the following **entire content** into your `README.md` file.

# Marketplace SaaS

## 1. Project Overview

Marketplace SaaS is a cloud-native, multi-tenant marketplace platform designed to allow different types of businesses to create, configure, and operate their own online marketplace.

The platform should support multiple business domains, including but not limited to:

* Vegetable and grocery vendors
* Restaurants and food delivery businesses
* Jewellery stores
* Fashion and clothing stores
* Electronics stores
* Online retail businesses
* Local merchants
* Service providers

Each business operates as an independent **tenant** within the same Marketplace SaaS platform.

Every tenant should be able to manage its own business, users, products, customers, orders, pricing, inventory, deliveries, reports, analytics, and branding while maintaining strong data isolation from other tenants.

The goal of this project is not only to build a working marketplace application. The goal is to design and implement a **production-style, enterprise-grade, cloud-native system** that demonstrates modern software engineering, system design, cloud architecture, security, scalability, reliability, DevOps, and Engineering Management practices.

---

# 2. Project Vision

Build a highly scalable, secure, reliable, and cost-effective multi-tenant marketplace platform where any business can onboard as a tenant and operate its own customized online marketplace.

The platform should provide:

* Secure tenant onboarding
* Strong tenant data isolation
* User and role management
* Product and catalog management
* Inventory management
* Pricing management
* Customer management
* Shopping and ordering capabilities
* Delivery management
* Payment integration
* Notifications
* Reporting and analytics
* Tenant-specific branding and customization
* Administrative controls
* Monitoring and observability
* Cloud-native deployment on AWS

The system should be designed using real-world architectural principles and should demonstrate how a modern Engineering Manager or Solution Architect would approach the design and delivery of an enterprise SaaS platform.

---

# 3. Primary Goals

The primary goals of this project are:

1. Build a real-world multi-tenant SaaS application.
2. Apply modern system design principles.
3. Demonstrate microservices architecture.
4. Implement secure tenant data isolation.
5. Design for scalability and high availability.
6. Implement asynchronous and event-driven communication.
7. Use AWS cloud services where appropriate.
8. Implement Infrastructure as Code.
9. Implement CI/CD pipelines.
10. Implement monitoring, logging, tracing, and alerting.
11. Apply security best practices.
12. Apply cost optimization principles.
13. Follow Agile software development practices.
14. Use AI-assisted development tools to accelerate implementation.
15. Create architecture and technical documentation suitable for interviews and portfolio demonstrations.

---

# 4. Target Users

The system will support multiple types of users.

## 4.1 Platform Super Administrator

The Platform Super Administrator manages the overall Marketplace SaaS platform.

Responsibilities include:

* Managing tenants
* Viewing platform-level analytics
* Managing subscriptions and plans
* Monitoring platform health
* Managing global configurations
* Reviewing security and audit information
* Managing tenant onboarding
* Managing platform-wide policies

The Super Administrator should have access to platform-level information but should not directly bypass tenant security controls without appropriate authorization and auditing.

---

## 4.2 Tenant Owner

A Tenant Owner represents the owner of a business using the Marketplace SaaS platform.

For example:

* Vegetable shop owner
* Restaurant owner
* Jewellery store owner
* Electronics store owner

The Tenant Owner should be able to:

* Manage the tenant profile
* Manage tenant users
* Configure roles and permissions
* Manage products
* Manage inventory
* Configure pricing
* View orders
* Manage deliveries
* View reports and analytics
* Configure branding and appearance

---

## 4.3 Tenant Administrator

A Tenant Administrator manages operational aspects of the tenant.

Capabilities may include:

* Managing users
* Managing products
* Managing inventory
* Managing orders
* Viewing reports
* Configuring selected tenant settings

Permissions should be configurable using Role-Based Access Control.

---

## 4.4 Tenant Staff

Tenant Staff members perform operational activities.

Examples include:

* Adding products
* Updating inventory
* Processing orders
* Managing deliveries

Their access should be limited according to their assigned role.

---

## 4.5 Customer

Customers browse and purchase products or services from individual tenant marketplaces.

Customers should be able to:

* Register and log in
* Browse products
* Search products
* Add products to a cart
* Place orders
* Make payments
* Track orders
* Receive notifications
* View order history

---

# 5. Core Functional Requirements

## 5.1 Tenant Management

The platform must support tenant lifecycle management.

Capabilities should include:

* Tenant registration
* Tenant onboarding
* Tenant activation
* Tenant suspension
* Tenant configuration
* Tenant subscription management
* Tenant status management

Each tenant should have a unique identifier.

Example:

```text
tenant_id
```

This tenant identifier should be propagated securely through the application architecture.

---

## 5.2 Tenant Data Isolation

Tenant data isolation is one of the most important requirements of this project.

The system must ensure that:

* Tenant A cannot access Tenant B data.
* Every tenant-aware request is associated with a valid tenant context.
* Database queries are protected against accidental cross-tenant access.
* Authorization is enforced at multiple layers.
* Sensitive operations are audited.

The architecture should support different tenant isolation strategies depending on business requirements.

Possible strategies include:

1. Shared database and shared schema with tenant identifier.
2. Shared database with separate schemas.
3. Separate database per tenant.
4. Hybrid isolation model.

The initial implementation may use a shared PostgreSQL database with a tenant identifier and Row-Level Security.

The architecture should remain flexible enough to support stronger isolation models in the future.

---

## 5.3 Authentication

The system should provide secure authentication.

The architecture should support:

* User registration
* Login
* Logout
* Password management
* Token-based authentication
* Token refresh
* Multi-tenant user authentication

AWS Cognito may be used for identity management.

JWT tokens should contain sufficient identity and authorization context while avoiding unnecessary sensitive information.

---

## 5.4 Authorization and RBAC

The system should implement Role-Based Access Control.

Example roles may include:

* SUPER_ADMIN
* TENANT_OWNER
* TENANT_ADMIN
* MANAGER
* STAFF
* CUSTOMER

Authorization should be enforced consistently across APIs and services.

The system should eventually support fine-grained permissions.

Example:

```text
product:create
product:update
product:delete
order:view
order:update
report:view
user:manage
```

---

## 5.5 Tenant Customization

Each tenant should be able to customize its marketplace.

Possible customization options include:

* Business name
* Logo
* Brand colors
* Theme
* Banner images
* Custom domain
* Product categories
* Business-specific configuration

Tenant customization should not require application code changes or separate application deployments.

Configuration should be dynamically loaded based on the tenant context.

---

## 5.6 User Management

Each tenant should manage its own users.

Capabilities should include:

* Create user
* Update user
* Deactivate user
* Assign role
* Remove role
* View users
* Manage permissions

Users belonging to one tenant must not be able to manage users from another tenant.

---

## 5.7 Product Management

Tenants should be able to manage their products or services.

Capabilities should include:

* Create product
* Update product
* Delete or deactivate product
* Product categories
* Product images
* Product descriptions
* Pricing
* Inventory
* Product availability

A product should always belong to a specific tenant.

---

## 5.8 Inventory Management

The platform should support inventory management.

Capabilities may include:

* Stock quantity
* Stock updates
* Low inventory alerts
* Inventory reservation during checkout
* Inventory release if payment fails
* Inventory adjustment history

The architecture should consider concurrency problems such as multiple customers purchasing the same product simultaneously.

---

## 5.9 Shopping Cart

Customers should be able to:

* Add items to a cart
* Update quantity
* Remove items
* View cart summary

The cart architecture should consider:

* Performance
* Temporary data storage
* Expiration
* High read/write traffic

Redis may be evaluated for cart management and caching.

---

## 5.10 Order Management

The platform should support the complete order lifecycle.

Example states:

```text
CREATED
PAYMENT_PENDING
PAYMENT_COMPLETED
CONFIRMED
PROCESSING
SHIPPED
OUT_FOR_DELIVERY
DELIVERED
CANCELLED
REFUNDED
```

Order processing should be designed to support asynchronous workflows.

The system should handle:

* Duplicate requests
* Payment failures
* Retry scenarios
* Partial failures
* Idempotency

---

## 5.11 Payment Integration

The architecture should support integration with external payment providers.

Payment processing should be isolated from core business services.

The system should support concepts such as:

* Payment initiation
* Payment confirmation
* Payment failure
* Refunds
* Idempotency
* Webhook processing

Actual payment provider integration can be implemented in a later phase.

---

## 5.12 Delivery Management

The platform should support delivery-related workflows.

Capabilities may include:

* Delivery assignment
* Delivery status
* Delivery tracking
* Estimated delivery time

The architecture should support future integration with third-party delivery providers.

---

## 5.13 Notification Management

The system should support notifications through multiple channels.

Possible channels include:

* Email
* SMS
* Push notifications
* In-application notifications

Notifications should be processed asynchronously wherever possible.

Examples:

```text
Order Confirmed
Payment Successful
Order Shipped
Delivery Completed
Low Inventory Alert
Password Reset
```

AWS SNS, SQS, SES, or other appropriate services may be evaluated based on the use case.

---

## 5.14 Reporting and Analytics

Each tenant should be able to view analytics related to its own business.

Possible metrics include:

* Total orders
* Revenue
* Top-selling products
* Customer activity
* Inventory status
* Order trends

The Platform Super Administrator may access platform-level aggregated analytics.

Tenant isolation must also apply to reporting and analytics.

---

# 6. Non-Functional Requirements

The application must be designed with the following quality attributes.

## 6.1 Scalability

The system should support horizontal scaling.

Design considerations include:

* Stateless application services
* Load balancing
* Container orchestration
* Database scaling
* Caching
* Asynchronous processing
* Queue-based load leveling

The system should be capable of scaling individual services independently.

---

## 6.2 High Availability

The architecture should target high availability.

Initial target:

```text
99.9% availability
```

Design considerations include:

* Multiple application instances
* Health checks
* Load balancing
* Automatic recovery
* Multi-AZ database deployment in production architecture
* Failure isolation

Because the project will initially use local infrastructure and AWS Free Tier, some high-availability components may initially be simulated or documented rather than continuously deployed.

---

## 6.3 Reliability

The system should handle failures gracefully.

Important patterns include:

* Retry mechanisms
* Exponential backoff
* Dead Letter Queues
* Idempotency
* Circuit breakers
* Timeouts
* Graceful degradation
* Event replay where applicable

---

## 6.4 Performance

The system should consider:

* API response times
* Database query optimization
* Caching
* CDN usage
* Pagination
* Asynchronous processing
* Connection pooling

Performance testing and load testing should be included in later project phases.

---

## 6.5 Security

Security should be implemented as a core design requirement.

The system should consider:

* Authentication
* Authorization
* Tenant isolation
* Encryption in transit
* Encryption at rest
* Secrets management
* API protection
* Input validation
* Rate limiting
* Audit logging
* Dependency security
* Least privilege IAM policies

Security should follow a defense-in-depth approach.

---

## 6.6 Observability

The system should provide sufficient visibility into its behavior.

Observability should include:

### Logging

Structured application logs.

### Metrics

Examples:

* Request count
* Error rate
* Latency
* CPU usage
* Memory usage
* Queue depth
* Database connections

### Distributed Tracing

Requests should eventually be traceable across multiple services.

AWS CloudWatch and AWS X-Ray or OpenTelemetry-compatible solutions may be evaluated.

---

## 6.7 Cost Optimization

The project should be designed with cost awareness.

Development will primarily happen locally.

AWS services should be used selectively for learning and deployment demonstrations.

The architecture should consider:

* AWS Free Tier eligibility
* Right-sizing
* Auto scaling
* Serverless services where appropriate
* Resource shutdown when not in use
* Cost monitoring
* Budget alerts

The goal is to demonstrate production architecture without unnecessarily generating cloud costs.

---

# 7. High-Level Architecture

The initial architecture will evolve incrementally.

The target architecture will include the following logical layers.

```text
                        ┌─────────────────────┐
                        │      Customers      │
                        │ Tenant Users/Admins │
                        └──────────┬──────────┘
                                   │
                                   ▼
                        ┌─────────────────────┐
                        │ CDN / Edge Layer    │
                        │ CloudFront / WAF    │
                        └──────────┬──────────┘
                                   │
                                   ▼
                        ┌─────────────────────┐
                        │ Frontend            │
                        │ React Application   │
                        └──────────┬──────────┘
                                   │
                                   ▼
                        ┌─────────────────────┐
                        │ API Gateway /       │
                        │ Load Balancer       │
                        └──────────┬──────────┘
                                   │
        ┌──────────────────────────┼──────────────────────────┐
        │                          │                          │
        ▼                          ▼                          ▼
┌──────────────┐          ┌──────────────┐          ┌──────────────┐
│ Identity /   │          │ Tenant /     │          │ Product      │
│ User Service │          │ User Service │          │ Service      │
└──────────────┘          └──────────────┘          └──────────────┘

        │                          │                          │

        ▼                          ▼                          ▼

┌──────────────┐          ┌──────────────┐          ┌──────────────┐
│ Order        │          │ Inventory    │          │ Payment      │
│ Service      │          │ Service      │          │ Service      │
└──────────────┘          └──────────────┘          └──────────────┘

        │                          │                          │

        └──────────────────────────┼──────────────────────────┘
                                   │
                                   ▼
                        ┌─────────────────────┐
                        │ Event / Messaging   │
                        │ SQS / SNS /         │
                        │ EventBridge         │
                        └──────────┬──────────┘
                                   │
        ┌──────────────────────────┼──────────────────────────┐
        │                          │                          │
        ▼                          ▼                          ▼
┌──────────────┐          ┌──────────────┐          ┌──────────────┐
│ Notification │          │ Analytics    │          │ Search       │
│ Service      │          │ Service      │          │ Service      │
└──────────────┘          └──────────────┘          └──────────────┘
```

The exact architecture will be refined through Architecture Decision Records.

---

# 8. Initial Technology Direction

The technology choices will be finalized through documented architecture decisions.

The initial direction is:

| Area                        | Initial Technology                 |
| --------------------------- | ---------------------------------- |
| Frontend                    | React + TypeScript                 |
| Backend Services            | Python, Go, and Node.js            |
| API Communication           | REST initially                     |
| Authentication              | AWS Cognito                        |
| Primary Database            | PostgreSQL                         |
| Cache                       | Redis                              |
| Object Storage              | Amazon S3                          |
| Messaging                   | Amazon SQS / SNS                   |
| Event Architecture          | Amazon EventBridge                 |
| Containers                  | Docker                             |
| Local Container Environment | Docker Compose                     |
| Local Kubernetes            | Minikube                           |
| AWS Container Platform      | Initially evaluate ECS, later EKS  |
| Container Registry          | Amazon ECR                         |
| Infrastructure as Code      | Terraform                          |
| CI/CD                       | GitHub Actions                     |
| Monitoring                  | Amazon CloudWatch                  |
| Distributed Tracing         | AWS X-Ray / OpenTelemetry          |
| Search                      | Evaluate OpenSearch in later phase |
| Secrets                     | AWS Secrets Manager                |
| DNS                         | Amazon Route 53                    |
| CDN                         | Amazon CloudFront                  |
| Security Edge               | AWS WAF                            |

These technologies are not final architectural commitments.

Every major technology decision should consider:

* Business requirement
* Scalability
* Reliability
* Security
* Operational complexity
* Cost
* Team capability
* Learning value

---

# 9. Microservices Strategy

The project will not immediately start with many microservices.

The implementation should evolve incrementally.

Potential services include:

```text
identity-service
tenant-service
user-service
product-service
inventory-service
cart-service
order-service
payment-service
delivery-service
notification-service
analytics-service
```

However, the project should avoid unnecessary distributed-system complexity during the initial phase.

The first implementation may start with a small number of well-defined services.

Additional services should be extracted when there is a clear architectural or business reason.

The goal is to demonstrate thoughtful microservice boundaries rather than simply creating many services.

---

# 10. Multi-Tenancy Architecture Principles

Every component should consider tenant awareness.

Important principles include:

1. Every tenant has a unique tenant identifier.
2. Tenant context must be validated.
3. Tenant identity should not be trusted solely from client input.
4. Authorization must validate tenant membership.
5. Database access should enforce tenant isolation.
6. Logs should contain tenant context where appropriate.
7. Sensitive tenant information must not leak into logs.
8. Background jobs must preserve tenant context.
9. Events must contain appropriate tenant metadata.
10. Cross-tenant access must be prevented by design.

---

# 11. System Design Concepts to Demonstrate

This project is intentionally designed to demonstrate important system design concepts.

The project should eventually cover:

* Multi-tenancy
* Horizontal scaling
* Load balancing
* API Gateway
* Reverse proxy concepts
* Authentication
* Authorization
* RBAC
* JWT
* OAuth 2.0 concepts
* Caching
* Redis
* Database indexing
* Database transactions
* Database replication concepts
* Partitioning
* Sharding concepts
* Event-driven architecture
* Message queues
* Pub/Sub
* Eventual consistency
* Idempotency
* Retry patterns
* Dead Letter Queues
* Circuit breakers
* Rate limiting
* API versioning
* High availability
* Disaster recovery
* Backup and recovery
* Observability
* Distributed tracing
* Infrastructure as Code
* CI/CD
* Containerization
* Kubernetes concepts
* Security
* Cost optimization

Not every concept needs to be implemented on day one.

The project should evolve gradually so that each architectural decision has a clear reason.

---

# 12. Development Approach

The project will follow an Agile-inspired delivery model.

Development will be organized into phases and sprints.

Every sprint should include:

1. Sprint Goal
2. User Stories
3. Acceptance Criteria
4. Architecture or Design Decisions
5. Implementation
6. Testing
7. Documentation
8. Demonstration
9. Sprint Review
10. Retrospective
11. Next Sprint Planning

At the end of every meaningful development session, there should ideally be a demonstrable output.

Examples include:

* Working feature
* Architecture diagram
* API contract
* Database design
* Terraform infrastructure
* Automated test
* CI/CD pipeline
* Deployment
* Monitoring dashboard

---

# 13. AI-Assisted Development Strategy

AI coding assistants may be used to accelerate development.

Possible tools include:

* GitHub Copilot
* ChatGPT
* Claude or other AI coding assistants

AI may be used for:

* Boilerplate generation
* API implementation
* Unit tests
* Integration tests
* Docker configuration
* Terraform configuration
* Documentation
* Refactoring
* Code review assistance

However, AI-generated code must be reviewed.

The project owner remains responsible for:

* Architecture decisions
* Requirements
* Security
* Code review
* Validation
* Testing
* Deployment decisions

AI should accelerate delivery but should not replace engineering judgment.

---

# 14. Repository Strategy

The project will initially use a monorepo structure.

The repository will gradually evolve.

A potential structure is:

```text
marketplace-saas/

├── README.md
│
├── docs/
│   ├── product/
│   ├── architecture/
│   ├── adr/
│   ├── api/
│   ├── database/
│   ├── security/
│   └── operations/
│
├── frontend/
│
├── services/
│   ├── tenant-service/
│   ├── user-service/
│   ├── product-service/
│   ├── order-service/
│   └── notification-service/
│
├── infrastructure/
│   ├── local/
│   └── aws/
│
├── docker/
│
├── scripts/
│
└── .github/
    └── workflows/
```

The repository structure should remain simple initially and evolve only when required.

---

# 15. Branching Strategy

The initial branching strategy will be:

```text
main
```

Main represents stable and reviewable code.

Development work should initially happen through:

```text
develop
```

Feature work may later use branches such as:

```text
feature/tenant-management
feature/user-management
feature/product-management
feature/order-management
```

The preferred workflow is:

```text
feature branch
        ↓
develop
        ↓
main
```

This strategy may be simplified or changed if it creates unnecessary complexity for the project.

---

# 16. Definition of Done

A feature should not be considered complete simply because the code compiles.

The Definition of Done should include, where applicable:

* Requirements understood
* Acceptance criteria satisfied
* Code implemented
* Code reviewed
* Tests executed
* Error handling implemented
* Logging added
* Security considerations reviewed
* Documentation updated
* API contract updated
* Deployment verified
* Demo completed

---

# 17. Project Phases

The project will be implemented incrementally.

## Phase 0 — Product and Architecture Foundation

Focus:

* Product requirements
* Architecture vision
* System design
* Repository setup
* Documentation
* Development environment
* Agile planning

---

## Phase 1 — Platform Foundation

Focus:

* React application
* Backend foundation
* PostgreSQL
* Docker
* Local development environment
* Basic CI pipeline

---

## Phase 2 — Identity and Multi-Tenancy

Focus:

* Authentication
* Tenant onboarding
* Tenant context
* RBAC
* PostgreSQL tenant isolation

---

## Phase 3 — Marketplace Core

Focus:

* Product management
* Inventory
* Customer experience
* Shopping cart
* Orders

---

## Phase 4 — Event-Driven Architecture

Focus:

* SQS
* SNS
* EventBridge
* Asynchronous processing
* Notifications
* Retry mechanisms
* Dead Letter Queues

---

## Phase 5 — AWS Deployment

Focus:

* AWS architecture
* ECR
* ECS or EKS
* API Gateway or Application Load Balancer
* S3
* RDS
* CloudWatch

Deployment should initially use cost-conscious configurations.

---

## Phase 6 — Scalability and Reliability

Focus:

* Load testing
* Caching
* Auto scaling concepts
* Database optimization
* Failure handling
* High availability design

---

## Phase 7 — Observability and Security

Focus:

* Logging
* Metrics
* Distributed tracing
* Dashboards
* Alerts
* Security hardening
* IAM
* Secrets management

---

## Phase 8 — Advanced Features

Possible future features:

* Search
* Recommendations
* AI assistant
* Business insights
* AI-powered analytics
* Demand forecasting
* Personalized recommendations

---

# 18. Architecture Decision Records

Major technical decisions should be documented using Architecture Decision Records.

Examples:

```text
ADR-001: Monorepo vs Multi-Repository
ADR-002: ECS vs EKS
ADR-003: PostgreSQL Multi-Tenancy Strategy
ADR-004: SQS vs Kafka
ADR-005: REST vs gRPC
ADR-006: Cognito Authentication Strategy
ADR-007: Shared Database vs Database Per Tenant
ADR-008: Redis Usage Strategy
```

Each ADR should document:

* Context
* Problem
* Options considered
* Decision
* Advantages
* Disadvantages
* Consequences

---

# 19. Key Architecture Principles

The following principles should guide the project.

### Keep the initial implementation simple.

Do not introduce complexity without a clear requirement.

### Design for evolution.

The architecture should allow the system to grow.

### Prefer managed services where appropriate.

Managed services reduce operational overhead.

### Security is not an afterthought.

Security should be considered during design.

### Design for failure.

Networks, databases, services, and external dependencies can fail.

### Observability is mandatory.

If a system cannot be observed, it cannot be reliably operated.

### Automate repeatable work.

Infrastructure, testing, and deployment should increasingly become automated.

### Document important decisions.

Architecture decisions should have clear reasoning.

### Optimize for learning and demonstration.

Every major component should provide practical learning value and be explainable during an Engineering Manager or System Design interview.

---

# 20. Success Criteria

The project will be considered successful when it demonstrates the ability to:

* Onboard multiple tenants
* Maintain secure tenant isolation
* Support tenant users and RBAC
* Allow tenants to manage products and inventory
* Support customer ordering
* Process asynchronous events
* Deploy application components using containers
* Deploy selected components to AWS
* Manage infrastructure using Terraform
* Implement CI/CD
* Monitor application behavior
* Handle failures gracefully
* Demonstrate security best practices
* Explain architecture trade-offs
* Demonstrate scalability and high availability strategies
* Present the complete project as an enterprise-grade Engineering Manager portfolio project

---

# 21. Current Project Status

**Project Status:** Initiation

**Current Phase:** Phase 0 — Product and Architecture Foundation

**Current Objective:** Establish the project vision, requirements, architecture principles, development workflow, and repository structure before beginning implementation.

---

# 22. Next Immediate Steps

The immediate next steps are:

1. Finalize the project README.
2. Commit the initial README to the `develop` branch.
3. Create the project documentation structure.
4. Create the Product Requirements Document.
5. Define personas and user journeys.
6. Define functional requirements in detail.
7. Define non-functional requirements and measurable targets.
8. Create the high-level system architecture.
9. Document the first Architecture Decision Records.
10. Define the first sprint backlog.
11. Set up the local development environment.
12. Begin implementation incrementally.

---

# 23. Guiding Principle

> Build this project as if it were the first version of a real SaaS company platform.

Every important decision should consider:

**Business Value → Requirements → Architecture → Security → Scalability → Reliability → Cost → Implementation → Testing → Deployment → Observability → Continuous Improvement**

This project is intended to be a continuous learning and delivery journey rather than a one-time coding exercise.

