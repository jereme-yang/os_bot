# OsBot (Go Version)

**OsBot** is a Discord bot designed to streamline Office Hours (OH) queue management. This Go implementation automates nickname assignment and removal for students joining or leaving the queue, making the process faster and more efficient for both students and TAs.

## Features

- Automatically updates student nicknames to indicate queue order
- Clears nicknames once a student is helped
- Built with [Go](https://golang.org/) and [DiscordGo](https://github.com/bwmarrin/discordgo)

## Installation

### 1. Install Go

**macOS (Homebrew):**

```
brew install go
```

**Ubuntu/Debian:**

```
sudo apt update
sudo apt install -y golang
```

**Windows:**

- Download the installer from: https://golang.org/dl/

Verify installation:

```
go version
```

### 2. Clone the Repository

```
git clone https://github.com/your-username/osbot.git
cd osbot/go_version
```

### 3. Install Dependencies

```
go mod tidy
```

This will install all required dependencies, including [DiscordGo](https://github.com/bwmarrin/discordgo).

> **Note:** You must set your `DISCORD_TOKEN` in your environment or in a `.env` file, depending on how you manage credentials.

### 4. Launch the Bot

```
go run cmd/bot/main.go
```

This starts the bot.

## Production Hosting

The bot is currently hosted by **Jereme Yang** on a personal **AWS EC2 (Free Tier)** instance.  
⚠️ The Free Tier will expire on **November 13, 2025**. After that, a new hosting solution will be needed.

## TODO

1. Migrate the bot to a reliable, always-on hosting platform (e.g., Railway, Fly.io, VPS)
2. Add analytics to report:
   - Historical peak OH times
   - Average wait times per session
3. Add support for text-based commands and a `#bot-commands` channel
