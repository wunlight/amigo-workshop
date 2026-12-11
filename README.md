# Amigo POS

A Point of Sale system built for conventional motorcycle repair shops. Records sales transactions for spare parts and services (operatons) without inventory management, enabling fast checkout workflows.

## Overview

Traditional motorcycle repair shops struggle with slow, error-prone manual transaction recording. Amigo POS solves this by providing a streamlined digital cashier experience focused purely on **recording sales** — not managing stock.

**Core approach:**
- **No inventory tracking** — spare parts and operations are catalog items, not stock units
- **Fast checkout** — quick item creation, flexible pricing, idempotent transactions
- **Mobile-first** — works on tablets/phones at the counter
- **Instant receipts** — WhatsApp digital receipts sent directly to customers

## Features

| Feature | Description |
|---------|-------------|
| **Sales Management** | Manage spare parts catalog and service operations (labor items) with categories and pricing |
| **Fast Cashier Workflow** | Create items on-the-fly during checkout; search and add from catalog in seconds |
| **Flexible Pricing** | Override prices per transaction; apply discounts per line item or entire order |
| **Transaction History & Reporting** | Full audit trail with search, filters, and export capabilities |
| **Daily Sales Dashboard** | Real-time revenue, transaction count, top-selling items, payment method breakdown |
| **WhatsApp Digital Receipt** | Auto-generate and send formatted receipts via WhatsApp Web/API |
| **Idempotent Checkout** | Client-generated idempotency keys prevent duplicate transactions on retry/network issues |

## Tech Stack

| Layer | Technology |
|-------|------------|
| **Backend** | Go, standard library `net/http`, `pgx/v5` (PostgreSQL driver) |
| **Auth** | JWT (HS256), Argon2id password hashing |
| **Database** | PostgreSQL |
| **Frontend** | Nuxt 4, Pinia, TailwindCSS |
| **Charts** | Chart.js + vue-chartjs |
| **Package Manager** | pnpm (frontend), Go modules (backend) |
| **Architecture** | Modular monolith — domain-driven folders (`catalog/`, `sale/`, `iam/`) |

## Project Structure

```
amigo-workshop/
├── cmd/api/              # Backend entry point
├── internal/
│   ├── app/              # Bootstrap, routing, health
│   ├── catalog/          # Spare parts & operations catalog
│   ├── iam/              # Identity & access (auth, users, tokens)
│   ├── sale/             # Orders (checkout) & dashboard analytics
│   ├── platform/         # Shared infra: config, DB, HTTP server
│   └── shared/           # Shared helpers: JSON, Postgres
├── migrations/           # SQL migrations (golang-migrate format)
├── web/                  # Nuxt 4 frontend application
├── go.mod / go.sum       # Go dependencies
├── Makefile              # Common dev tasks
```

## Quick Start

### Prerequisites
- Go 1.26+
- Node.js 20+ / pnpm 12+
- PostgreSQL 16+

### Backend
```bash
# Configure environment
cp .env.example .env  # Edit DATABASE_URL, JWT_SECRET, etc.

# Run migrations
make migrate-up

# Start server
make run
# or: go run ./cmd/api
```

### Frontend
```bash
cd web
pnpm install
pnpm dev
```

### Access
- API: `http://localhost:8080/api/v1`
- Frontend: `http://localhost:3000`
- Health: `http://localhost:8080/health`

## Key Design Decisions

| Decision | Rationale |
|----------|-----------|
| **No stock management** | Repair shops buy per job; tracking stock adds friction without value |
| **Idempotent checkout** | Prevents double-charges on flaky connections or double-clicks |
| **WhatsApp receipts** | Customers expect digital receipts; no thermal printer needed |
| **Modular monolith** | Simple deployment, clear domain boundaries, easy to extract later |
| **Server-rendered Nuxt** | Fast initial load, works on low-end shop devices |
