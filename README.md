# LinkedIn Automation – Advanced Stealth POC (Go + Rod)

## 📌 Overview
This repository contains a **comprehensive technical proof-of-concept (POC)** for LinkedIn automation built using **Go** and the **Rod** browser automation library.

The project demonstrates:
- Advanced browser automation architecture
- Human-like behavior simulation
- Anti-bot / anti-detection (stealth) techniques
- Pagination, deduplication, messaging, and persistence with resume support

⚠️ This is **NOT** a production tool.


## ⚠️ Critical Disclaimer

### Educational Purpose Only
This project is created **strictly for technical evaluation and educational purposes**. It demonstrates automation and stealth engineering concepts in a controlled environment.

### Terms of Service Warning
Automating LinkedIn violates LinkedIn’s Terms of Service. **Do NOT use this tool on real LinkedIn accounts.**

### No Production Use
This tool must never be deployed in production or used for real automation.


## 🎯 Project Objectives
- Build a Go-based automation tool using Rod
- Simulate human-like behavior
- Implement multiple anti-detection (stealth) techniques
- Design a clean, modular Go architecture
- Persist state for safe resume after restarts



## 🔐 Authentication (POC)
- Credentials from environment variables
- Graceful handling of missing credentials
- Session restore skeleton
- Security checkpoints logged (2FA / captcha)



## 🔍 Search & Targeting
- Search by title, company, location
- Pagination across result pages
- Duplicate profile detection (URL-based)
- Clean profile collection



## 🤝 Connection Requests
- Programmatic profile handling (POC)
- Personalized notes
- Daily limits + rate limiting
- Persistent tracking to avoid duplicates



## 💬 Messaging System
- Detect accepted connections (POC)
- Follow-up messages
- Templates with `{{name}}`
- Message history tracking
- Resume-safe (no duplicates)



## 🥷 Anti-Bot Detection & Stealth (8 Techniques)
**Mandatory**
- Human-like mouse movement (Bezier – POC)
- Randomized timing
- Browser fingerprint masking

**Additional**
- Random scrolling
- Mouse hover & idle movement
- Rate limiting & throttling
- Scheduling-ready design
- Behavioral randomness abstraction

_All implemented as safe simulations._



## 💾 State Persistence & Resume
- JSON-based persistence (`state.json`)
- Tracks sent connections & messages
- Resume test verified (no duplicate actions)

**Sample logs**
[INFO] State restored from disk
[INFO] Connection already sent to: https://linkedin.com/in/demo

[INFO] Message already sent to: https://linkedin.com/in/demo



How to Run
go mod tidy
go run cmd/bot/main.go