# 🍯 Community Honeypots

This is a showcase of honeypots created by the community! Fork this repo, add your honeypot, and submit a PR to share it with everyone.

## How to Add Your Honeypot

1. Fork this repository
2. Add your honeypot entry below following the template
3. Submit a Pull Request
4. We'll review and merge it!

## Template

```markdown
### [Your Honeypot Name](link-to-your-repo)
**Type:** SQL Injection | SSH | Web App | IDAM | API | Database | FTP | Docker | IoT | Other  
**By:** [Your Name/GitHub](link-to-your-profile)  
**Description:** Brief description of your honeypot  
**Features:**
- Feature 1
- Feature 2
- Feature 3
**Tech Stack:** Go, Python, etc.  
**Status:** 🟢 Active | 🟡 In Development | 🔴 Archived
```

### Honeypot Types

We welcome all types of honeypots! Here are some ideas:
- **SQL Injection** - Database query injection attacks
- **SSH/Telnet** - Remote access protocol honeypots
- **Web Application** - HTTP/HTTPS web app vulnerabilities
- **IDAM** - Identity and Access Management / Authentication
- **API** - REST, GraphQL, or other API endpoints
- **Database** - MySQL, PostgreSQL, MongoDB, Redis, etc.
- **FTP/SMTP** - File transfer and email protocols
- **Docker/Container** - Container registry and runtime honeypots
- **IoT** - Internet of Things device emulation
- **Other** - Your creative idea!

---

## Community Honeypots

### [DASM Honeypot](./README.md)
**Type:** SQL Injection  
**By:** [DASM Lab](https://github.com/dasmlab)  
**Description:** Self-mutating SQL injection honeypot that creates an endless hole for attackers  
**Features:**
- Detects top 10 SQL injection patterns
- Self-mutating responses to prevent pattern recognition
- Progressive disclosure to keep attackers engaged
- Comprehensive attack logging
- Enticing database names as bait
**Tech Stack:** Go 1.26, Docker, Gorilla Mux  
**Status:** 🟢 Active

---

### Example: Advanced SQL Injection Honeypot
**Type:** SQL Injection  
**By:** [Your Name](https://github.com/yourusername)  
**Description:** Multi-database SQL injection honeypot supporting MySQL, PostgreSQL, and MSSQL  
**Features:**
- Database-specific error messages
- Time-based blind injection simulation
- UNION-based attack detection
- Fake credential generation
**Tech Stack:** Python, Flask, Docker  
**Status:** 🟡 In Development

---

### Example: SSH Honeypot
**Type:** SSH  
**By:** [Your Name](https://github.com/yourusername)  
**Description:** SSH honeypot that logs brute force attempts and simulates a Linux system  
**Features:**
- Fake filesystem with enticing file names
- Command execution logging
- Credential harvesting
- Session recording
**Tech Stack:** Go, Docker  
**Status:** 🟢 Active

---

### Example: IDAM Authentication Honeypot
**Type:** IDAM  
**By:** [Your Name](https://github.com/yourusername)  
**Description:** Identity and Access Management honeypot that simulates OAuth, SAML, and JWT endpoints  
**Features:**
- Fake OAuth2 authorization server
- SAML SSO endpoint simulation
- JWT token generation (fake)
- Credential stuffing detection
**Tech Stack:** Node.js, Express, Docker  
**Status:** 🟡 In Development

---

*Add your honeypot above this line!*
