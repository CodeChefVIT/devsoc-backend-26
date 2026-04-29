# <a href="https://www.devsoc.codechefvit.com">DEVSOC'26</a> Backend

[![Go](https://img.shields.io/badge/Go-1.24.1-brightgreen.svg)](https://golang.org/)
[![Echo](https://img.shields.io/badge/Echo-v4.13.4-blue.svg)](https://echo.labstack.com/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Docker](https://img.shields.io/badge/Docker-Ready-blue.svg)](https://www.docker.com/)

<p align="center">
  <a href="https://www.codechefvit.com">
    <img src="https://i.ibb.co/4J9LXxS/cclogo.png" width=160 title="CodeChef-VIT" alt="CodeChef-VIT"/>
  </a>
</p>

## Overview

The official Backend API for **<a href="https://www.devsoc.codechefvit.com">DEVSOC'26</a> Hackathon Portal** by [CodeChef-VIT](https://www.codechefvit.com). A robust, scalable RESTful API powering team formation, idea submissions, scoring, admin panels, and more for the annual developer society hackathon.

### Key Features

- **Authentication**: Google OAuth, JWT tokens, refresh tokens, logout
- **Teams**: Create/join/leave teams, leader controls, join requests, bans
- **Ideas**: Submit/update project ideas with tracks
- **Scoring**: Round-wise scores, leaderboards, admin score management
- **Comments**: Panelist feedback on teams per round/panel
- **Users**: Complete profiles (phone, gender, hostel, GitHub), submissions
- **Admin Dashboard**: User/team management, CSV exports, panels, logs search (Elasticsearch), bans
- **Rate Limiting**: Redis-based request management
- **Monitoring**: Health checks, request logging

Full API spec at `/docs` (Swagger UI in non-prod).

## Tech Stack

| Category | Technologies |
|----------|--------------|
| Language | Go 1.24.1 |
| Framework | [Echo v4](https://echo.labstack.com/) |
| Database | PostgreSQL + [SQLC](https://sqlc.dev/) + pgx/v5 |
| Cache | Redis v9 |
| Search | Elasticsearch v9 |
| Auth | JWT (jwx/v2), Google OAuth |
| Validation | go-playground/validator |
| ORM/Query | Custom SQLC-generated |
| Container | Docker, docker-compose |
| Other | Scalar API docs, UUID, godotenv |

## Quick Start

### Prerequisites

- Go 1.24+
- Docker & docker-compose
- PostgreSQL, Redis (via Docker)
- Google OAuth Client ID/Secret

### 1. Clone & Setup

```bash
git clone https://github.com/CodeChefVIT/devsoc-backend-26.git
cd devsoc-backend-26
cp .env.example .env
```

### 2. Environment Variables

Copy `.env.example` to `.env` and configure:

See [docs/ENV.md](docs/ENV.md) for staging/production details.

### 3. Docker (Recommended)

```bash
# Development with hot reload
docker-compose -f docker-compose.dev.yml up --build

# Production
docker-compose up --build
```

Migrates DB schema, starts API on `:8080`.

### 4. No Docker

```bash
# Install deps
go mod tidy

# DB migrations (manual)
# Run schema/*.sql in order, then generate queries:
make generate

# Run
make run
# or
go run cmd/api/main.go
```

## 🤝 Contributors

<table>
<tr align="center" style="font-weight:bold">

<td>
<p align="center">
<img src="https://github.com/AtharvaSharma17.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">Atharva Sharma</p>
<p align="center">
<a href="https://github.com/AtharvaSharma17">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

<td>
<p align="center">
<img src="https://github.com/BrainNotFoundException.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">BrainNotFoundException</p>
<p align="center">
<a href="https://github.com/BrainNotFoundException">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

<td>
<p align="center">
<img src="https://github.com/Soham-Maha.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">Soham Mahapatra</p>
<p align="center">
<a href="https://github.com/Soham-Maha">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

<td>
<p align="center">
<img src="https://github.com/upayanmazumder.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">Upayan Mazumder</p>
<p align="center">
<a href="https://github.com/upayanmazumder">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

</tr>

<tr align="center" style="font-weight:bold">

<td>
<p align="center">
<img src="https://github.com/abhitrueprogrammer.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">Abhinav Pant</p>
<p align="center">
<a href="https://github.com/abhitrueprogrammer">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

<td>
<p align="center">
<img src="https://github.com/YOGESH-08.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">Yogesh</p>
<p align="center">
<a href="https://github.com/YOGESH-08">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

<td>
<p align="center">
<img src="https://github.com/RewanshChoudhary.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">Rewansh Choudhary</p>
<p align="center">
<a href="https://github.com/RewanshChoudhary">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

<td>
<p align="center">
<img src="https://github.com/Advik-Gupta.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">Advik Gupta</p>
<p align="center">
<a href="https://github.com/Advik-Gupta">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

</tr>

<tr align="center" style="font-weight:bold">

<td>
<p align="center">
<img src="https://github.com/SOMASEKAR17.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">Somasekar</p>
<p align="center">
<a href="https://github.com/SOMASEKAR17">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

<td>
<p align="center">
<img src="https://github.com/yath-rth.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">Yatharth</p>
<p align="center">
<a href="https://github.com/yath-rth">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

<td>
<p align="center">
<img src="https://github.com/NamanGoyalK.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">Naman Goyal</p>
<p align="center">
<a href="https://github.com/NamanGoyalK">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

<td>
<p align="center">
<img src="https://github.com/Dragon-Rage.png" width="170" height="170">
</p>
<p style="font-size:17px; font-weight:600;">Dragon Rage</p>
<p align="center">
<a href="https://github.com/Dragon-Rage">
<img src="http://www.iconninja.com/files/241/825/211/round-collaboration-social-github-code-circle-network-icon.svg" width="36" height="36">
</a>
</p>
</td>

</tr>

</table>

## License
[MIT License](LICENSE) © 2026 [CodeChef-VIT](https://github.com/CodeChefVIT)

<p align="center">
  Made with ❤️ for <a href="https://www.devsoc.codechefvit.com">DEVSOC'26</a> by <a href="https://www.codechefvit.com">CodeChef-VIT</a>
</p>


