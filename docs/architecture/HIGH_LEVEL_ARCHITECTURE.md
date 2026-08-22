# Marketplace SaaS — High-Level Architecture

**Document Version:** 1.0
**Status:** Draft
**Architecture Style:** Cloud-Native Multi-Tenant SaaS
**Primary Cloud:** AWS
**Initial Development:** Local / Docker
**Target:** Production-grade scalable architecture

---

# 1. Architecture Objective

The Marketplace SaaS platform must provide a common technology platform where multiple independent businesses can operate their own marketplaces.

The architecture must support:

* Multi-tenancy
* Strong tenant data isolation
* Security
* Scalability
* High availability
* Reliability
* Cost optimization
* Observability
* Independent service evolution
* Tenant-specific customization

The architecture should evolve incrementally.

We will not introduce distributed-system complexity unless there is a clear business or technical reason.

---

# 2. Architecture Principles

The following principles guide the architecture.

## 2.1 Security by Design

Security must be considered during design rather than added later.

---

## 2.2 Tenant Isolation by Design

Every tenant-aware operation must validate tenant context and authorization.

No service should assume that a tenant identifier supplied by a client is trustworthy.

---

## 2.3 Least Privilege

Users, services, and AWS resources should receive only the permissions required to perform their responsibilities.

---

## 2.4 Stateless Services

Application services should remain stateless wherever possible so that multiple instances can run simultaneously.

---

## 2.5 Design for Failure

The architecture should assume that:

* Networks can fail.
* Services can fail.
* Databases can become unavailable.
* External APIs can fail.
* Messages can be duplicated.
* Requests can be retried.

---

## 2.6 Asynchronous Processing

Long-running or non-critical operations should be moved to asynchronous processing where appropriate.

Examples:

* Notifications
* Analytics
* Email
* Event processing

---

## 2.7 Observability

The platform should provide sufficient logs, metrics, and traces to understand system behavior.

---

## 2.8 Cost Awareness

Architecture decisions must consider operational cost.

A technically excellent architecture that is unnecessarily expensive is not automatically the best architecture.

---

# 3. Logical Architecture

The platform will be organized into logical layers.

```text
┌─────────────────────────────────────────────────────────────┐
│                         USERS                               │
│                                                             │
│  Customers | Tenant Users | Tenant Admins | Platform Admin │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                     EDGE / DELIVERY                         │
│                                                             │
│              CloudFront / WAF / DNS                         │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                      FRONTEND                              │
│                                                             │
│                  React + TypeScript                         │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                   API / ENTRY LAYER                         │
│                                                             │
│           API Gateway / Load Balancer                       │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                    APPLICATION LAYER                        │
│                                                             │
│  Tenant │ User │ Product │ Inventory │ Cart │ Order         │
│  Payment │ Delivery │ Notification │ Analytics              │
└────────────────────────────┬────────────────────────────────┘
                             │
              ┌──────────────┴──────────────┐
              │                             │
              ▼                             ▼
┌─────────────────────────┐    ┌─────────────────────────────┐
│     DATA LAYER          │    │    EVENT / MESSAGE LAYER    │
│                         │    │                             │
│ PostgreSQL / Redis      │    │ SQS / SNS / EventBridge     │
│ S3                      │    │                             │
└─────────────────────────┘    └──────────────┬──────────────┘
                                               │
                                               ▼
                                  ┌───────────────────────────┐
                                  │ Async Consumers           │
                                  │                           │
                                  │ Notifications             │
                                  │ Analytics                 │
                                  │ Background Jobs            │
                                  └───────────────────────────┘
```

---

# 4. Major Components

---

## 4.1 Frontend

### Responsibility

Provide user interfaces for:

* Customers
* Tenant owners
* Tenant administrators
* Tenant staff
* Platform administrators

### Technology

Initial direction:

```text
React
TypeScript
```

The frontend should communicate with backend APIs rather than directly accessing databases.

---

# 5. Edge Layer

Potential AWS components:

```text
Amazon Route 53
Amazon CloudFront
AWS WAF
```

## Responsibilities

### Route 53

DNS management.

### CloudFront

Content delivery and caching.

### AWS WAF

Protection against common web attacks and unwanted traffic.

Examples include:

* SQL injection protection
* XSS protection
* Rate-based rules
* IP filtering

These services may initially be documented rather than deployed to minimize development cost.

---

# 6. Authentication and Identity

AWS Cognito is the initial candidate for identity management.

Responsibilities:

* User authentication
* Registration
* Login
* Password management
* Token generation
* Token refresh

The backend must still perform authorization.

Authentication answers:

> Who are you?

Authorization answers:

> What are you allowed to do?

---

# 7. API Layer

The API layer provides the entry point for backend operations.

Potential AWS technologies:

* Amazon API Gateway
* Application Load Balancer

The final choice will be documented through an Architecture Decision Record.

Responsibilities include:

* Routing
* Authentication integration
* Rate limiting
* Request validation
* API versioning
* Traffic management

---

# 8. Tenant Service

The Tenant Service manages tenant lifecycle.

Responsibilities:

* Tenant registration
* Tenant onboarding
* Tenant status
* Tenant configuration
* Tenant branding
* Tenant metadata

Example tenant model:

```text
Tenant
├── tenant_id
├── name
├── business_type
├── status
├── configuration
├── branding
└── created_at
```

---

# 9. User Service

The User Service manages application-level user information and tenant relationships.

Responsibilities:

* User profile
* Tenant membership
* Roles
* Permissions
* User status

Authentication identity may be maintained by Cognito while application-specific user information is maintained by the platform.

---

# 10. Product Service

The Product Service manages the product catalog.

Responsibilities:

* Product creation
* Product updates
* Product status
* Categories
* Pricing
* Product metadata

Every product must belong to a tenant.

Example:

```text
Product
├── product_id
├── tenant_id
├── name
├── description
├── price
├── category_id
├── status
└── created_at
```

---

# 11. Inventory Service

The Inventory Service manages stock.

Responsibilities:

* Stock quantity
* Stock adjustments
* Inventory availability
* Inventory history
* Low-stock detection

The service must consider concurrent updates.

---

# 12. Cart Service

The Cart Service manages temporary customer shopping state.

Responsibilities:

* Add item
* Remove item
* Update quantity
* View cart
* Clear cart

Redis may be evaluated for high-performance cart operations.

---

# 13. Order Service

The Order Service manages the order lifecycle.

Responsibilities:

* Create order
* Validate order
* Track order status
* Cancel order
* Maintain order history

The Order Service should eventually publish domain events.

Example:

```text
OrderCreated
OrderConfirmed
OrderCancelled
OrderDelivered
```

---

# 14. Payment Service

The Payment Service isolates payment-related operations.

Responsibilities:

* Payment initiation
* Payment confirmation
* Payment failure
* Refund
* Payment webhook processing

The service must support idempotency.

Payment information must not be unnecessarily stored in the Marketplace SaaS database.

---

# 15. Delivery Service

The Delivery Service manages delivery workflows.

Responsibilities:

* Delivery creation
* Delivery assignment
* Delivery status
* Tracking

The service should eventually support external delivery-provider integrations.

---

# 16. Notification Service

The Notification Service manages customer and tenant notifications.

Potential notification types:

* Email
* SMS
* Push
* In-app

Notifications should generally be triggered asynchronously.

Example:

```text
OrderCreated
      ↓
Event Bus / Queue
      ↓
Notification Service
      ↓
Email / SMS / Push
```

---

# 17. Analytics Service

The Analytics Service provides business insights.

Responsibilities:

* Order analytics
* Revenue analytics
* Product analytics
* Customer analytics
* Inventory analytics

Analytics processing should not unnecessarily slow down core transactional operations.

---

# 18. Data Architecture

The initial primary database technology will be:

```text
PostgreSQL
```

The initial development environment will use PostgreSQL locally.

The AWS production architecture may evaluate:

```text
Amazon RDS for PostgreSQL
```

or an appropriate managed PostgreSQL-compatible service.

---

# 19. Multi-Tenant Database Strategy

The initial implementation will evaluate:

```text
Shared Database
       ↓
Shared Schema
       ↓
tenant_id
```

Example:

```text
products
--------------------------------
product_id
tenant_id
name
price
status
```

The application must never assume that filtering by `tenant_id` in application code alone is sufficient protection.

Database-level controls such as PostgreSQL Row-Level Security should be evaluated.

---

# 20. Tenant Isolation Layers

Tenant isolation should be implemented as defense in depth.

```text
User Identity
      ↓
Tenant Membership
      ↓
Authorization
      ↓
Tenant Context
      ↓
Service Validation
      ↓
Database Isolation
```

The goal is to prevent a compromised or incorrectly implemented application layer from automatically resulting in cross-tenant data exposure.

---

# 21. Caching

Redis may be introduced for:

* Shopping carts
* Frequently accessed data
* Session-related data where appropriate
* Rate limiting
* Temporary state

Caching must not compromise tenant isolation.

Cache keys must include appropriate tenant context.

Example:

```text
tenant:{tenant_id}:product:{product_id}
```

---

# 22. Object Storage

Amazon S3 may be used for:

* Product images
* Tenant logos
* Marketing images
* Documents
* Other object-based content

Object keys should include tenant context where appropriate.

Example:

```text
tenants/{tenant_id}/products/{product_id}/image.jpg
```

---

# 23. Messaging Architecture

The platform should use asynchronous messaging where appropriate.

Potential AWS services:

```text
Amazon SQS
Amazon SNS
Amazon EventBridge
```

These services are not interchangeable.

They will be evaluated based on the specific communication requirement.

---

# 24. Event-Driven Architecture

The system should gradually adopt domain events.

Example:

```text
Customer
   ↓
Create Order
   ↓
Order Service
   ↓
OrderCreated Event
   │
   ├── Inventory Service
   │
   ├── Notification Service
   │
   └── Analytics Service
```

This allows downstream operations to be decoupled from the core transaction.

---

# 25. Reliability Patterns

The architecture should eventually implement:

## Retry

Transient failures should be retried where appropriate.

## Exponential Backoff

Retries should not continuously overload a failing dependency.

## Idempotency

Repeated requests should not unintentionally create duplicate business operations.

## Dead Letter Queue

Messages that cannot be successfully processed should be isolated for investigation.

## Timeout

Services should not wait indefinitely for dependencies.

## Circuit Breaker

Repeated failures from a dependency should be isolated where appropriate.

---

# 26. Deployment Architecture

The initial development environment will be local.

```text
Developer
    ↓
VS Code
    ↓
Git
    ↓
Docker
    ↓
Docker Compose
    ↓
Local Services
    ↓
PostgreSQL
```

The AWS architecture will be introduced incrementally.

Potential target:

```text
GitHub
   ↓
GitHub Actions
   ↓
Docker Build
   ↓
Amazon ECR
   ↓
AWS Compute
   ↓
Application Services
```

---

# 27. Containerization

Services should be packaged as Docker containers.

Benefits:

* Consistent environments
* Local development parity
* Easy deployment
* Isolation
* Reproducibility

The initial local environment should use Docker Compose.

Kubernetes should not be introduced until there is a clear learning or architectural requirement.

---

# 28. AWS Compute Strategy

The initial AWS compute platform will be evaluated between:

```text
Amazon ECS
Amazon EKS
```

The initial recommendation is to evaluate ECS before EKS because the project goal is to demonstrate application architecture without introducing unnecessary Kubernetes operational complexity.

EKS can later be introduced as an advanced architecture exercise.

The decision must eventually be documented in an ADR.

---

# 29. Infrastructure as Code

Infrastructure should eventually be managed using:

```text
Terraform
```

Infrastructure code should cover, where appropriate:

* Networking
* IAM
* Compute
* Databases
* Storage
* Messaging
* Monitoring

Infrastructure should not be created manually wherever automation is practical.

---

# 30. CI/CD Architecture

The project should implement automated CI/CD.

Potential workflow:

```text
Developer
    ↓
Git Feature Branch
    ↓
Pull Request
    ↓
GitHub Actions
    ↓
Build
    ↓
Unit Tests
    ↓
Security Checks
    ↓
Docker Build
    ↓
Container Registry
    ↓
Deployment
```

Production deployment should eventually require appropriate approval controls.

---

# 31. Observability Architecture

The platform should implement three major observability pillars.

## Logs

Structured logs containing useful operational context.

## Metrics

Metrics for:

* Availability
* Latency
* Error rate
* Throughput
* Resource utilization
* Queue depth

## Traces

Distributed tracing across service boundaries.

Potential technologies:

```text
Amazon CloudWatch
AWS X-Ray
OpenTelemetry
```

---

# 32. Security Architecture

Security controls should include:

* AWS IAM
* Cognito
* RBAC
* Tenant isolation
* Encryption
* Secrets Manager
* WAF
* Secure API design
* Audit logging
* Dependency scanning
* Least privilege

Secrets must never be committed to Git.

---

# 33. Network Architecture

The production architecture should eventually use a VPC.

Potential structure:

```text
                         Internet
                            │
                            ▼
                       CloudFront
                            │
                            ▼
                           WAF
                            │
                            ▼
                    Public Load Balancer
                            │
                    ┌───────┴───────┐
                    │               │
                    ▼               ▼
               Private App      Private App
                  Subnet           Subnet
                    │               │
                    └───────┬───────┘
                            │
                            ▼
                       Database
                       Subnets
```

Application and database resources should not be unnecessarily exposed to the public internet.

---

# 34. High Availability Strategy

The target production architecture should support high availability.

Potential mechanisms:

* Multiple Availability Zones
* Load balancing
* Multiple application instances
* Managed database high availability
* Automatic health checks
* Auto scaling
* Queue-based decoupling

The initial local implementation will not attempt to reproduce the entire AWS HA architecture.

Instead, HA will be demonstrated progressively.

---

# 35. Disaster Recovery

The project should eventually document:

* Backup strategy
* Recovery strategy
* Recovery Point Objective
* Recovery Time Objective
* Data restoration
* Failure scenarios

Initial targets will be defined in a later architecture phase.

---

# 36. Performance and Scalability

The system should scale horizontally where possible.

Potential techniques:

* Stateless services
* Load balancing
* Redis caching
* Database indexing
* Connection pooling
* Async processing
* CDN caching
* Read replicas where appropriate
* Database partitioning in future

Scaling decisions should be driven by measured bottlenecks rather than assumptions.

---

# 37. Cost Optimization

The project should use a cost-conscious development strategy.

Initial approach:

```text
Local Development
        ↓
Docker
        ↓
Local PostgreSQL
        ↓
Local Testing
        ↓
Selective AWS Deployment
```

AWS should primarily be used to demonstrate cloud-specific capabilities.

Potential cost controls:

* AWS Budgets
* CloudWatch cost monitoring
* Resource tagging
* Right-sizing
* Automatic cleanup
* Avoiding unnecessary always-on infrastructure

---

# 38. Architecture Evolution

The architecture will evolve through multiple stages.

## Stage 1

```text
Simple Application
+
PostgreSQL
+
Docker
```

## Stage 2

```text
Modular Application
+
Tenant Isolation
+
Authentication
```

## Stage 3

```text
Selected Microservices
+
Async Messaging
```

## Stage 4

```text
AWS Deployment
+
Managed Services
```

## Stage 5

```text
Scalable
+
Highly Available
+
Observable
+
Secure
```

This evolution is intentional.

The project should demonstrate not only the final architecture but also the reasoning behind how and why the architecture evolved.

---

# 39. Initial Architecture Decisions

The following decisions require Architecture Decision Records.

```text
ADR-001: Monorepo Strategy
ADR-002: Multi-Tenant Database Strategy
ADR-003: Authentication Strategy
ADR-004: ECS vs EKS
ADR-005: REST vs gRPC
ADR-006: SQS vs EventBridge
ADR-007: Redis Usage
ADR-008: Database Scaling Strategy
ADR-009: AWS Networking Strategy
ADR-010: CI/CD Strategy
```

These decisions should be created incrementally.

---

# 40. Architecture Success Criteria

The architecture will be considered successful when it can demonstrate:

* Multiple tenants
* Strong tenant isolation
* Secure authentication
* RBAC
* Independent tenant customization
* Product management
* Order management
* Asynchronous processing
* Containerized services
* AWS deployment
* Automated CI/CD
* Monitoring
* Failure handling
* Horizontal scalability
* High availability strategy
* Cost-conscious architecture

---

# 41. Immediate Architecture Roadmap

The next architecture activities are:

1. Define system context.
2. Identify actors and external systems.
3. Define major components.
4. Define service boundaries.
5. Define data ownership.
6. Define tenant isolation strategy.
7. Define API boundaries.
8. Define communication patterns.
9. Create architecture diagrams.
10. Create initial ADRs.
11. Define local development architecture.
12. Define AWS target architecture.

---

# 42. Guiding Architecture Statement

> The Marketplace SaaS architecture should remain simple enough to understand, strong enough to scale, secure enough to protect tenant data, resilient enough to tolerate failures, observable enough to operate, and cost-effective enough to be practical.

Architecture complexity must always have a reason.
