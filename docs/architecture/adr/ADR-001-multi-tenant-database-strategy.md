# ADR-001: Multi-Tenant Database Strategy

- **Status:** Accepted
- **Date:** 2026-08-22
- **Decision Type:** Architecture
- **Scope:** Tenant Data Isolation

---

## 1. Context

Marketplace SaaS is a multi-tenant platform.

Multiple independent businesses will use the same application platform.

Examples:

- Tenant A — Vegetable Marketplace
- Tenant B — Restaurant
- Tenant C — Jewellery Store

Each tenant must have access only to its own business data.

The platform must prevent one tenant from accessing another tenant's:

- Users
- Products
- Inventory
- Orders
- Customers
- Configuration
- Reports
- Other tenant-owned data

The database strategy must also support:

- Scalability
- Security
- Operational simplicity
- Cost efficiency
- Future migration to more isolated models if required

---

## 2. Decision Drivers

The following factors are important:

1. Strong tenant isolation
2. Security
3. Development simplicity
4. Operational simplicity
5. Cost
6. Scalability
7. Maintainability
8. Future migration capability

---

## 3. Options Considered

### Option 1 — Database per Tenant

Each tenant receives a completely independent database.

Example:

```text
Tenant A → Database A

Tenant B → Database B

Tenant C → Database C