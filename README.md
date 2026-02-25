# 🎖️ Tactical Command - Military 3D Authentication

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v2-00ACD7?style=for-the-badge&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-CGO_Free-003B57?style=for-the-badge&logo=sqlite&logoColor=white)
![Tailwind](https://img.shields.io/badge/Tailwind-3.0-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)
![Alpine.js](https://img.shields.io/badge/Alpine.js-3.x-8BC0D0?style=for-the-badge&logo=alpine.js&logoColor=white)
![Render](https://img.shields.io/badge/Deploy%20on-Render-46E3B7?style=for-the-badge&logo=render)

**Military tactical-themed 3D authentication system** celebrating Defender's Day! Features camouflage patterns, radar sweeps, floating dog tags, military stars, scan lines, and tactical HUD elements.

## ✨ Features

- 🎖️ **Military Aesthetic** — Camouflage background with tactical overlays
- 📡 **Animated Radar** — Real-time rotating radar sweep with range rings
- 🏷️ **Floating Dog Tags** — Swinging metal dog tags with 3D shadows
- ⭐ **Pulsing Stars** — Golden military stars with glow effects
- 🔍 **Scan Lines** — CRT-style scan line animations
- 📐 **Corner Brackets** — Tactical targeting brackets on forms
- 🎯 **Crosshair Elements** — Decorative targeting crosshairs
- ✅ **Real-time Validation** — Async field validation with military feedback
- 💪 **Password Strength** — 5-level security meter with tactical names
- 🔒 **Secure Auth** — Bcrypt hashing with GORM + SQLite
- 📱 **Fully Responsive** — Mobile-first tactical design

## 🛠️ Tech Stack

| Layer | Technology |
|-------|------------|
| Backend | Go + Fiber v2 |
| Database | GORM + SQLite (CGO-free) |
| Frontend | Alpine.js + Tailwind CSS |
| Styling | Military fonts + CSS 3D |
| Auth | Bcrypt password hashing |

## 🚀 Quick Start

Clone and run:

```bash
git clone https://github.com/smart-developer1791/go-fiber-auth-tactical
cd go-fiber-auth-tactical
```

Install dependencies and start:

```bash
go mod tidy
go run .
```

Open [http://localhost:3000](http://localhost:3000)

## 🔐 Demo Credentials

| Field | Value |
|-------|-------|
| Email | commander@tactical.mil |
| Password | commander123 |
| Phone | +1 (555) 234-5678 |

## 📁 Project Structure

```text
go-fiber-auth-tactical/
├── main.go              # Fiber server + GORM models
├── templates/
│   ├── login.html       # Tactical login form
│   ├── register.html    # Enlistment form
│   └── dashboard.html   # HQ dashboard
├── render.yaml          # Render deployment config
├── .gitignore
└── README.md
```

## 🎨 Visual Effects

### Camouflage Background
Multi-layer CSS gradient simulating military camo patterns

### Radar System
- Rotating sweep line with green glow
- Concentric range rings
- Absolute positioning for depth

### Dog Tags
- 3D metal gradient effect
- Realistic swing animation
- Embossed text styling

### HUD Elements
- Corner targeting brackets
- Scan line overlays
- Crosshair decorations

## 🔧 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | Redirect to login |
| GET | `/login` | Login terminal |
| GET | `/register` | Enlistment form |
| GET | `/dashboard` | HQ dashboard |
| POST | `/api/login` | Authenticate operative |
| POST | `/api/register` | New enlistment |
| POST | `/api/validate-field` | Real-time validation |

## 🎖️ Defender's Day Theme

This project celebrates **Defender of the Fatherland Day** (February 23) with:
- Military command center aesthetics
- Tactical terminology throughout UI
- Medal and star decorations
- Call sign registration
- Rank system (Recruit → Commander)

## 📱 Responsive Design

- Mobile: Simplified layout, hidden decorations
- Tablet: Partial decorative elements
- Desktop: Full tactical experience with radar, dog tags, stars

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)

---

**🎖️ Built for Defender's Day | Go Fiber + GORM + Alpine.js + Tailwind CSS**
