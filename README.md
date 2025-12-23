🤖 LinkedIn Automation Tool
Professional browser automation tool for LinkedIn with advanced anti-detection capabilities and human-like behavior simulation.

Show Image
Show Image
Show Image

⚠️ Disclaimer
This tool is for educational and research purposes only. Using automation tools may violate LinkedIn's Terms of Service. Use at your own risk and ensure compliance with all applicable laws and regulations.

✨ Features
🔐 Session Persistence - Save and restore login sessions
🎭 Human-like Behavior - Realistic typing, mouse movements, and scrolling
🛡️ Anti-Detection - Advanced stealth techniques to avoid bot detection
⏱️ Smart Rate Limiting - Configurable delays and daily limits
🔍 Profile Search - Filter by keywords, location, and more
📤 Automated Requests - Send personalized connection requests
💾 Data Persistence - Track profiles and connection history
📊 Progress Tracking - Real-time logging and statistics
🚀 Quick Start
Prerequisites
Go 1.21 or higher
Git
Installation
bash
# 1. Clone the repository
git clone https://github.com/yourusername/linkedin-automation.git
cd linkedin-automation

# 2. Initialize Go module
go mod init github.com/yourusername/linkedin-automation

# 3. Install dependencies
make install

# 4. Setup configuration
make setup

# 5. Edit .env with your LinkedIn credentials
nano .env  # or use your preferred editor
Configuration
Edit .env file with your settings:

bash
LINKEDIN_EMAIL=your.email@example.com
LINKEDIN_PASSWORD=your_password_here
DAILY_LIMIT=50
SEARCH_KEYWORDS=software engineer
MESSAGE_TEMPLATE=Hi {name}, I'd love to connect!
Running
bash
# Run the bot
make run

# Or build and run
make build
./bin/linkedin-bot

# Run the API server + simple UI

# Option A: Simple dev JWT login
# - Set ADMIN_USER and ADMIN_PASSWORD to enable JWT login.
# - Optionally set JWT_SECRET to change the signing key.
# Example (PowerShell):
$env:ADMIN_USER='admin'; $env:ADMIN_PASSWORD='pass'; go run ./cmd/server --addr :8080

# Option B: Use ADMIN_TOKEN (legacy dev mode)
# - If you prefer the old static token mode, set ADMIN_TOKEN and the UI/API will accept it.
$env:ADMIN_TOKEN='s3cr3t'; go run ./cmd/server --addr :8080

# Persistent job store
# By default the server will persist jobs to 'data/jobs.db' using BoltDB. To change it, set JOB_DB_PATH:
$env:JOB_DB_PATH='data/jobs.db'
# If the DB cannot be opened the server falls back to an in-memory queue (no persistence).

# Or build and run
go build -o bin/linkedin-server ./cmd/server
# Run with JWT auth
ADMIN_USER='admin' ADMIN_PASSWORD='pass' ./bin/linkedin-server :8080

# Open http://localhost:8080/ to access the web UI

# API endpoints
# GET /api/pending - list pending profiles (auth required when ADMIN_USER set)
# GET /api/contacted - list contacted profiles (auth required when ADMIN_USER set)
# POST /api/connect - enqueue a connect job; body: {"url":"..."} (admin only)
# GET /api/jobs - list queued/running/completed jobs (admin only)
# GET /api/job?id=<jobid> - get job status (admin only)
# GET /api/events - SSE endpoint for real-time job events. When using JWT, connect with /api/events?token=<jwt> or send Authorization header (EventSource cannot set headers, so query param is supported).
📁 Project Structure
linkedin-automation/
├── cmd/
│   └── bot/
│       └── main.go              # Application entry point
├── internal/
│   ├── bot/
│   │   ├── bot.go              # Core bot logic
│   │   ├── auth.go             # Authentication & session management
│   │   ├── search.go           # Profile search functionality
│   │   └── connection.go       # Connection request logic
│   ├── browser/
│   │   ├── stealth.go          # Anti-detection setup
│   │   └── human.go            # Human behavior simulation
│   ├── config/
│   │   └── config.go           # Configuration management
│   └── storage/
│       ├── session.go          # Session persistence
│       └── profiles.go         # Profile data storage
├── data/                        # Runtime data (gitignored)
│   ├── session.json            # Saved login session
│   ├── profiles.json           # Discovered profiles
│   └── requests.json           # Sent connection requests
├── .env                         # Configuration (gitignored)
├── .env.example                 # Configuration template
├── .gitignore
├── go.mod
├── go.sum
├── Makefile
└── README.md
🎯 Usage Examples
Basic Usage
bash
# Run with default settings from .env
make run
Custom Search
Edit .env to customize search parameters:

bash
SEARCH_KEYWORDS=golang developer
SEARCH_LOCATION=San Francisco Bay Area
MAX_SEARCH_PAGES=5
View Progress
bash
# Run in background
make run-background

# View logs
make logs

# Stop bot
make stop
🛠️ Available Commands
bash
make help           # Show all available commands
make setup          # Initial project setup
make install        # Install dependencies
make build          # Build the application
make run            # Run the bot
make clean          # Clean build artifacts
make test           # Run tests
make fmt            # Format code
make check-env      # Verify configuration
🔒 Security Features
Anti-Detection Techniques
Browser Fingerprinting - Spoofed canvas and WebGL fingerprints
User Agent Rotation - Realistic browser identification
JavaScript Override - Disabled automation detection flags
Human Timing - Variable delays and reading pauses
Mouse Movement - Curved trajectories with random jitter
Scroll Behavior - Natural scrolling patterns
Session Security
Secure cookie storage (0600 permissions)
Automatic session validation
Encrypted credential handling
No plaintext password storage in memory
⚙️ Configuration Reference
Variable	Type	Default	Description
LINKEDIN_EMAIL	string	-	Your LinkedIn email (required)
LINKEDIN_PASSWORD	string	-	Your LinkedIn password (required)
DAILY_LIMIT	int	50	Max connection requests per day
MIN_DELAY_SECONDS	int	180	Minimum delay between requests
MAX_DELAY_SECONDS	int	480	Maximum delay between requests
SEARCH_KEYWORDS	string	"software engineer"	Search query
SEARCH_LOCATION	string	""	Location filter (optional)
MAX_SEARCH_PAGES	int	2	Number of pages to process
MESSAGE_TEMPLATE	string	-	Connection message template
HEADLESS	bool	false	Run browser in headless mode
🐛 Troubleshooting
Common Issues
1. Login Failed

bash
# Check credentials in .env
make check-env

# Try deleting saved session
rm data/session.json
2. Element Not Found

LinkedIn UI may have changed
Update selectors in the code
Enable non-headless mode to debug: HEADLESS=false
3. Rate Limited

Reduce DAILY_LIMIT
Increase delays: MIN_DELAY_SECONDS and MAX_DELAY_SECONDS
Wait 24 hours before retrying
4. Security Checkpoint

Complete verification manually
Session will be saved automatically
Bot will resume on next run
Debug Mode
bash
# Run with verbose logging
DEBUG=true make run

# Run with race detector
make run-race
📊 Statistics
View bot statistics:

bash
make stats
Output:

📊 Project Statistics:
Total Go files: 12
Lines of code: 1547
Data directory size: 245K
🧪 Testing
bash
# Run all tests
make test

# Run with coverage
make test-coverage
🤝 Contributing
Contributions are welcome! Please:

Fork the repository
Create a feature branch (git checkout -b feature/amazing-feature)
Commit your changes (git commit -m 'Add amazing feature')
Push to the branch (git push origin feature/amazing-feature)
Open a Pull Request
📝 Best Practices
Start Small - Test with low daily limits (20-30)
Monitor Carefully - Check for LinkedIn warnings
Personalize Messages - Avoid generic templates
Respect Limits - Don't exceed 100 requests/day
Use During Business Hours - Appear more human
Vary Your Pattern - Don't run at the same time daily
Review Profiles - Only connect with relevant people
⚖️ Legal & Ethics
This tool is for educational purposes
Respect LinkedIn's Terms of Service
Obtain proper consent before contacting people
Use responsibly and ethically
The authors assume no liability for misuse
📄 License
This project is licensed under the MIT License - see the LICENSE file for details.

🙏 Acknowledgments
Rod - Browser automation library
Stealth - Anti-detection plugin
Go community for excellent tooling
📧 Support
For issues, questions, or suggestions:

Open an Issue
Start a Discussion
🔄 Changelog
v1.0.0 (2024-12-17)
Initial release
Session persistence
Profile search
Connection requests
Anti-detection features
Human-like behavior
Made with ❤️ for learning browser automation

